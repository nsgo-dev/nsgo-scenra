// Package models draws the 3D models of Scenra's designs with Kiln, for the app. scenraview only asks for drawings through its Models, so apps embedding it and the macOS QuickLook extensions link no 3D engine.
package models

import (
	"context"
	"image"
	"math"
	"path/filepath"
	"time"

	"github.com/nsgo-dev/kiln-app/apps/kiln/pkg/kiln"
	"github.com/nsgo-dev/kiln-app/apps/kiln/pkg/modelview"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-me/nsgo-scenra/flowfile"
	"github.com/oneo-me/nsgo-scenra/scenraview"
)

// settle is how long a drawing rests before its picture is kept, and swap how long the kept one covers a new drawing once its model is built, which is then rendered.
const (
	settle = 400 * time.Millisecond
	swap   = 250 * time.Millisecond
)

// renders bounds how many pictures render at once, each on a GPU session or a CPU's worth of threads of its own.
const renders = 2

//go:generate go run ../../../tools/kilnspecgen

// Kiln is scenraview.Models drawing with Kiln, also implementing scenraview.ModelChecker, scenraview.ModelRenderer and scenraview.ModelDraftRenderer.
type Kiln struct {
	// dir keeps what Kiln builds, "" keeping nothing.
	dir       string
	turn      chan struct{}
	draftTurn chan struct{}
	kept      *pictures
	checks    *checkCache
	builds    *buildCache
	// renderWait overrides defaultRenderWait and buildFull overrides kiln.Build in tests.
	renderWait time.Duration
	buildFull  func(context.Context, string) (*kiln.BuildResult, error)
}

// New draws models with Kiln, keeping what it builds in the app's cache folder cache, "" for none.
func New(cache string) *Kiln {
	k := &Kiln{
		turn:      make(chan struct{}, renders),
		draftTurn: make(chan struct{}, renders),
		kept:      newPictures(),
		checks:    newCheckCache(),
		builds:    newBuildCache(),
	}
	if cache != "" {
		k.dir = filepath.Join(cache, "models")
	}
	return k
}

// RenderDraft implements scenraview.ModelDraftRenderer, returning a fast draft picture for sculpts and assemblies and (nil, nil) for formats without a separate draft stage.
func (k *Kiln) RenderDraft(ctx context.Context, m scenraview.Model, width, height int) (*image.RGBA, error) {
	kind, ok := kiln.DetectAssetKind(m.File)
	if !ok || (kind != kiln.AssetSculpt && kind != kiln.AssetAssembly) {
		return nil, nil
	}
	select {
	case k.draftTurn <- struct{}{}:
		defer func() { <-k.draftTurn }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	angle := angleOf(m.Camera)
	res, err := modelview.RenderStill(ctx, modelview.StillOptions{Source: m.File, FS: m.Files, Width: width, Height: height, Angle: &angle, Quality: kiln.QualityDraft, CacheDir: k.dir})
	if err != nil {
		return nil, err
	}
	return res.Image, nil
}

// Render implements scenraview.Models.
func (k *Kiln) Render(ctx context.Context, m scenraview.Model, width, height int) (*image.RGBA, error) {
	select {
	case k.turn <- struct{}{}:
		defer func() { <-k.turn }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	angle := angleOf(m.Camera)
	res, err := modelview.RenderStill(ctx, modelview.StillOptions{Source: m.File, FS: m.Files, Width: width, Height: height, Angle: &angle, CacheDir: k.dir})
	if err != nil {
		return nil, err
	}
	return res.Image, nil
}

func angleOf(c flowfile.Camera) modelview.Angle {
	return modelview.Angle{Azimuth: float32(c.Azimuth), Elevation: float32(c.Elevation)}
}

// View implements scenraview.Models. A design drawn again mounts its models afresh, which takes as long as loading what Kiln built, and one whose source no longer builds would have nothing to show, so the picture kept of the model as it last was covers the new drawing until it is ready.
func (k *Kiln) View(cx *core.Scope, m scenraview.Model, look scenraview.ModelLook) core.Node {
	// Stopping a spin starts over at the camera, which Kiln's component leaves where the spin got to.
	spin := core.NewMemo(cx, look.Spin)
	return core.Dynamic(func(cx *core.Scope) core.Node { return k.mount(cx, m, look, spin.Get()) })
}

func (k *Kiln) mount(cx *core.Scope, m scenraview.Model, look scenraview.ModelLook, spin float64) core.Node {
	held, at := k.kept.of(m, core.Untracked(cx, look.Camera))
	// built counts the models built here whole, ready says the last one is drawn, and failed that none could be.
	built, ready, failed := core.NewSignal(cx, 0), core.NewSignal(cx, false), core.NewSignal(cx, false)
	// covering says the kept picture shows: as the new drawing is not ready, where it is seen from the same place, or in place of none.
	covering := func() bool {
		if held == nil || ready.Get() {
			return false
		}
		return failed.Get() || !look.Turning() && look.Camera() == at
	}
	if held != nil && at == core.Untracked(cx, look.Camera) {
		look.OnShown(true)
	}
	reloads := core.NewSignal(cx, uint64(0))
	files := newWatch(cx, m, func() { reloads.Update(func(n uint64) uint64 { return n + 1 }) })
	size := core.NewSignal(cx, core.Size{})
	k.keep(cx, m, look, built, size)

	view := modelview.Props{
		Source: m.File, FS: m.Files, CacheDir: k.dir,
		AngleFunc:  func() modelview.Angle { return angleOf(look.Camera()) },
		Spin:       spin > 0,
		SpinSpeed:  float32(spin),
		ReloadFunc: reloads.Get,
		// Kiln renders again once the zoom settles.
		DisplayScaleFunc: func() float32 { return float32(look.Zoom()) },
		OnBuild: func(ev modelview.BuildEvent) {
			files.built(ev.Dependencies)
			failed.Set(false)
			look.OnShown(true)
			if ev.Quality == kiln.QualityDraft {
				return
			}
			built.Update(func(n int) int { return n + 1 })
			time.AfterFunc(swap, func() {
				cx.Post(func() {
					if !cx.Disposed() {
						ready.Set(true)
					}
				})
			})
		},
		OnError: func(ev modelview.ErrorEvent) {
			files.built(ev.Dependencies)
			if built.GetUntracked() > 0 {
				return
			}
			failed.Set(true)
			look.OnShown(held != nil)
		},
		Class: "absolute inset-0",
		StyleFunc: func() core.Style {
			if covering() {
				return core.Style{Opacity: core.Alpha(0)}
			}
			return core.Style{}
		},
		OnLayout: func(b core.Bounds) { size.Set(b.Size) },
	}
	return core.Group{
		core.Show{When: covering, Then: func(*core.Scope) core.Node {
			return core.Image{Source: core.ImageSource{Pixels: held}, ResizeMode: core.Contain, Class: "absolute inset-0"}
		}},
		view,
	}
}

// keep keeps the picture of the model as it is at rest once it is built whole, and again as it is built, seen from elsewhere or sized anew.
func (k *Kiln) keep(cx *core.Scope, m scenraview.Model, look scenraview.ModelLook, built *core.Signal[int], size *core.Signal[core.Size]) {
	cx.Effect(func() {
		n, s, turning := built.Get(), size.Get(), look.Turning()
		m.Camera = look.Camera()
		if n == 0 || turning || s.Width <= 0 || s.Height <= 0 {
			return
		}
		m := m
		ratio := float64(cx.Env().PixelRatio())
		fit := min(1, keptSide/max(float64(s.Width)*ratio, float64(s.Height)*ratio))
		w, h := max(1, int(math.Round(float64(s.Width)*ratio*fit))), max(1, int(math.Round(float64(s.Height)*ratio*fit)))
		ctx, cancel := context.WithCancel(cx.Context())
		timer := time.AfterFunc(settle, func() {
			if img, err := k.Render(ctx, m, w, h); err == nil && ctx.Err() == nil {
				k.kept.keep(m, img)
			}
		})
		cx.Cleanup(func() {
			timer.Stop()
			cancel()
		})
	})
}
