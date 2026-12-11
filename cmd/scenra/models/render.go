package models

import (
	"context"
	"errors"
	"fmt"
	"image"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/kiln-app/apps/kiln/pkg/kiln"
	"github.com/nsgo-dev/kiln-app/apps/kiln/pkg/modelview"

	"github.com/oneo-me/nsgo-scenra/scenraview"
)

const (
	// defaultRenderWait is how long RenderModel waits for an in-flight full build before telling the caller it is still building in the background, keeping MCP calls well under typical 30-second client timeouts.
	defaultRenderWait = 25 * time.Second
	// maxBuildDuration bounds a detached full-quality background build so it cannot run forever.
	maxBuildDuration = 5 * time.Minute
	// maxCachedBuilds bounds how many built full-quality scenes stay resident in memory for quick follow-up angle renders.
	maxCachedBuilds = 8

	defaultSingleSize = 768
	defaultSheetTile  = 384
	minRenderSize     = 128
	maxSingleSize     = 1024
	maxSheetTile      = 768
)

type buildCache struct {
	mu   sync.Mutex
	jobs map[string]*buildJob
}

type buildJob struct {
	path       string
	startStamp stamp
	started    time.Time
	done       chan struct{}
	used       time.Time

	renderMu sync.Mutex
	res      *kiln.BuildResult
	deps     map[string]stamp
	err      error
}

func newBuildCache() *buildCache {
	return &buildCache{jobs: map[string]*buildJob{}}
}

func (j *buildJob) finished() bool {
	select {
	case <-j.done:
		return true
	default:
		return false
	}
}

func (j *buildJob) depsMatch() bool {
	if len(j.deps) == 0 {
		return false
	}
	for dep, was := range j.deps {
		if stampOf(dep) != was {
			return false
		}
	}
	return true
}

func (c *buildCache) acquire(path string, run func(context.Context, string) (*kiln.BuildResult, error)) *buildJob {
	nowStamp := stampOf(path)
	c.mu.Lock()
	if job, ok := c.jobs[path]; ok {
		if !job.finished() && job.startStamp == nowStamp {
			job.used = time.Now()
			c.mu.Unlock()
			return job
		}
		if job.finished() && job.err == nil && job.depsMatch() {
			job.used = time.Now()
			c.mu.Unlock()
			return job
		}
	}
	if len(c.jobs) >= maxCachedBuilds {
		var oldestKey string
		var oldest time.Time
		for k, v := range c.jobs {
			if !v.finished() {
				continue
			}
			if oldestKey == "" || v.used.Before(oldest) {
				oldestKey, oldest = k, v.used
			}
		}
		if oldestKey != "" {
			delete(c.jobs, oldestKey)
		}
	}
	job := &buildJob{
		path:       path,
		startStamp: nowStamp,
		started:    time.Now(),
		done:       make(chan struct{}),
		used:       time.Now(),
	}
	c.jobs[path] = job
	c.mu.Unlock()

	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), maxBuildDuration)
		defer cancel()
		res, err := run(bgCtx, path)
		job.res, job.err = res, err
		if res != nil && err == nil {
			deps := stampsOfDeps(path, res.Dependencies)
			if stampsFresh(path, job.startStamp, job.started, deps) {
				job.deps = deps
			}
		}
		close(job.done)
	}()
	return job
}

// RenderModel implements scenraview.ModelRenderer. It always builds at full quality (never draft), reuses in-flight and up-to-date builds across calls, and returns Pending=true rather than timing out when a heavy build exceeds the wait window.
func (k *Kiln) RenderModel(ctx context.Context, path string, views []scenraview.ModelView, size int) (scenraview.ModelRenderResult, error) {
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	if len(views) == 0 {
		for _, v := range kiln.DefaultViews() {
			views = append(views, scenraview.ModelView{Name: v})
		}
	}
	for _, v := range views {
		if v.Name != "" && !kiln.ValidView(v.Name) {
			return scenraview.ModelRenderResult{}, fmt.Errorf("unknown view %q (want %s)", v.Name, strings.Join(kiln.AllViews(), ", "))
		}
	}

	buildFn := k.buildFull
	if buildFn == nil {
		buildFn = func(bctx context.Context, p string) (*kiln.BuildResult, error) {
			return kiln.Build(bctx, p, kiln.BuildOptions{Quality: kiln.QualityFull, CacheDir: k.dir})
		}
	}
	job := k.builds.acquire(path, buildFn)

	wait := k.renderWait
	if wait <= 0 {
		wait = defaultRenderWait
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()

	select {
	case <-job.done:
	case <-timer.C:
		return scenraview.ModelRenderResult{Pending: true}, nil
	case <-ctx.Done():
		return scenraview.ModelRenderResult{}, ctx.Err()
	}

	var diags []scenraview.ModelProblem
	if job.res != nil {
		diags = convertDiagnostics(path, job.res.Diagnostics)
	}
	if job.err != nil || job.res == nil || job.res.Scene == nil || job.res.Scene.Built() == nil || kiln.HasErrors(job.res.Diagnostics) {
		if job.err != nil && !hasErrorProblem(diags) {
			msg, _ := SanitizeDiagnostic(job.err.Error(), "")
			diags = append(diags, scenraview.ModelProblem{Severity: "error", File: path, Message: msg})
		}
		if len(diags) == 0 {
			diags = append(diags, scenraview.ModelProblem{Severity: "error", File: path, Message: "model could not be built"})
		}
		return scenraview.ModelRenderResult{Diagnostics: diags}, nil
	}

	select {
	case k.turn <- struct{}{}:
		defer func() { <-k.turn }()
	case <-ctx.Done():
		return scenraview.ModelRenderResult{}, ctx.Err()
	}

	img, err := renderViews(job, views, size)
	if err != nil {
		return scenraview.ModelRenderResult{Diagnostics: diags}, err
	}
	return scenraview.ModelRenderResult{Image: img, Diagnostics: diags}, nil
}

func renderViews(job *buildJob, views []scenraview.ModelView, size int) (*image.RGBA, error) {
	job.renderMu.Lock()
	defer job.renderMu.Unlock()

	sc := job.res.Scene
	if job.res.Kind != kiln.AssetScene || !sc.Built().HasSceneLighting() {
		restore := sc.ApplyStudioLighting()
		defer restore()
	}

	tileSize := size
	if len(views) == 1 {
		if tileSize <= 0 {
			tileSize = defaultSingleSize
		}
		tileSize = min(max(tileSize, minRenderSize), maxSingleSize)
	} else {
		if tileSize <= 0 {
			tileSize = defaultSheetTile
		}
		tileSize = min(max(tileSize, minRenderSize), maxSheetTile)
	}

	bounds, hasBounds, _ := sc.Bounds("")
	if !hasBounds {
		bounds = kiln.AABB{Min: kiln.Vec3{X: -0.5, Y: -0.5, Z: -0.5}, Max: kiln.Vec3{X: 0.5, Y: 0.5, Z: 0.5}}
	}

	sess, err := openRenderSession(sc, tileSize, tileSize)
	if err != nil {
		return nil, err
	}
	defer sess.Close()

	tiles := make([]*image.RGBA, 0, len(views))
	labels := make([]string, 0, len(views))
	for _, v := range views {
		var cam *kiln.Camera
		var label string
		if v.Name != "" {
			cam, err = kiln.ViewCamera(bounds, v.Name, 1)
			if err != nil {
				return nil, err
			}
			label = strings.ToUpper(v.Name)
		} else {
			oc := modelview.FrameBounds(bounds, angleOf(v.Camera))
			cam = oc.SceneCamera(float32(tileSize), float32(tileSize))
			label = fmt.Sprintf("%s", v.Camera.String())
		}
		frame, _, ferr := sess.Render(cam)
		if ferr != nil && !errors.Is(ferr, kiln.ErrEmptyRender) {
			return nil, fmt.Errorf("render view %s: %w", label, ferr)
		}
		cp := image.NewRGBA(image.Rect(0, 0, tileSize, tileSize))
		if frame != nil {
			copy(cp.Pix, frame.Pix)
		}
		tiles = append(tiles, cp)
		labels = append(labels, label)
	}
	if len(tiles) == 1 {
		return tiles[0], nil
	}
	cols := 3
	switch len(tiles) {
	case 2, 4:
		cols = 2
	}
	return labeledSheet(tiles, labels, cols), nil
}

func openRenderSession(sc *kiln.Scene, w, h int) (*kiln.Session, error) {
	open := func(dev string, msaa int) (*kiln.Session, error) {
		return kiln.NewSession(sc, kiln.SessionOptions{
			Width:   w,
			Height:  h,
			MSAA:    msaa,
			FXAA:    kiln.FXAAOff,
			Shading: kiln.ShadingLit,
			Device:  dev,
		})
	}
	if sess, err := open(kiln.DeviceGPU, 4); err == nil {
		if sess.Device().Device == kiln.DeviceGPU {
			return sess, nil
		}
		_ = sess.Close()
	}
	return open(kiln.DeviceAuto, 1)
}
