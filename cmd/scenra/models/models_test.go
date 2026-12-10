package models

import (
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/oneo-me/nsgo-scenra/flowfile"
	"github.com/oneo-me/nsgo-scenra/scenraview"
)

// TestMain gives the platform the main thread under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

// slab is a CAD source of a box as wide as width, and stand an assembly of it.
func slab(width string) string {
	return "version: 1\nname: slab\nunits: m\nparts:\n  - name: slab\n    primitive: box\n    size: [" + width + ", 0.3, 1.0]\n"
}

const stand = "version: 1\nname: stand\nparts:\n  - id: base\n    cad: slab.cad.yaml\n"

func writeModel(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// drawn counts the pixels of img the model covers.
func drawn(img *image.RGBA) int {
	n := 0
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] > 0 {
			n++
		}
	}
	return n
}

func TestRenderDrawsASourceOverNothing(t *testing.T) {
	dir := t.TempDir()
	cache := t.TempDir()
	file := writeModel(t, dir, "slab.cad.yaml", slab("1.0"))
	k := New(cache)
	m := scenraview.Model{File: file, Camera: flowfile.DefaultCamera}
	img, err := k.Render(t.Context(), m, 120, 80)
	if err != nil {
		t.Fatal(err)
	}
	if img.Rect.Dx() != 120 || img.Rect.Dy() != 80 {
		t.Fatalf("drew %v", img.Rect)
	}
	if n := drawn(img); n == 0 || n == 120*80 || img.RGBAAt(0, 0).A != 0 {
		t.Fatalf("the model covers %d of %d pixels", n, 120*80)
	}
	if built, _ := os.ReadDir(filepath.Join(cache, "models")); len(built) == 0 {
		t.Error("nothing built was kept in the cache folder")
	}
	m.Camera = flowfile.Camera{Azimuth: 90}
	if side, err := k.Render(t.Context(), m, 120, 80); err != nil || drawn(side) == drawn(img) {
		t.Errorf("the model looks the same from its side: %v", err)
	}
	m.File, m.Files = "slab.cad.yaml", os.DirFS(dir)
	if given, err := k.Render(t.Context(), m, 120, 80); err != nil || drawn(given) == 0 {
		t.Errorf("a source of files a host gives: %v", err)
	}
	writeModel(t, dir, "slab.cad.yaml", "version: 1\nparts: nonsense\n")
	if _, err := k.Render(t.Context(), scenraview.Model{File: file}, 120, 80); err == nil {
		t.Error("a source that does not build drew")
	}
}

// A design draws again as a part of the assembly it shows changes, and keeps the model that built while the part does not, also when the design itself is drawn afresh.
func TestViewsFollowThePartsOfTheirModels(t *testing.T) {
	dir := t.TempDir()
	writeModel(t, dir, "slab.cad.yaml", slab("1.0"))
	m := scenraview.Model{File: writeModel(t, dir, "stand.assembly.yaml", stand), Camera: flowfile.DefaultCamera}
	k := New(t.TempDir())
	var heard []bool
	var again *core.Signal[int]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		again = core.NewSignal(cx, 0)
		return core.View{Style: core.Style{Width: core.Pt(120), Height: core.Pt(80)}, Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			again.Get()
			return k.View(cx, m, scenraview.ModelLook{
				Camera:  func() flowfile.Camera { return m.Camera },
				Spin:    func() float64 { return 0 },
				Turning: func() bool { return false },
				Zoom:    func() float64 { return 1 },
				OnShown: func(shown bool) { heard = append(heard, shown) },
			})
		})}}
	})
	picture := func() int {
		img, _ := k.kept.of(m, m.Camera)
		if img == nil {
			return 0
		}
		return drawn(img)
	}
	wait := func(what string, cond func() bool) {
		t.Helper()
		deadline := time.Now().Add(20 * time.Second)
		for !cond() {
			if time.Now().After(deadline) {
				t.Fatalf("%s did not happen", what)
			}
			time.Sleep(20 * time.Millisecond)
			app.Settle()
		}
	}
	wait("keeping the first picture", func() bool { return picture() > 0 })
	wide := picture()
	writeModel(t, dir, "slab.cad.yaml", slab("0.2"))
	wait("drawing the changed part", func() bool { return picture() != wide })
	narrow := picture()

	var said int
	app.Post(func() { said = len(heard) })
	app.Settle()
	writeModel(t, dir, "slab.cad.yaml", "version: 1\nparts: nonsense\n")
	time.Sleep(3 * watchEvery)
	app.Post(func() { again.Set(1) })
	wait("drawing afresh", func() bool { return len(heard) > said })
	time.Sleep(3 * watchEvery)
	app.Settle()
	if picture() != narrow || !heard[len(heard)-1] {
		t.Fatalf("a part that does not build left %d pixels for %d, and the design heard %v", picture(), narrow, heard)
	}
	if !slices.ContainsFunc(app.Query("role:image"), func(v *nsgotest.View) bool { return v.Kind == nsgotest.KindImage }) {
		t.Fatalf("the last model that built does not show:\n%s", app.Dump())
	}
	writeModel(t, dir, "slab.cad.yaml", slab("2.5"))
	wait("drawing the part fixed", func() bool { return picture() != narrow })
}

func TestWatchesHearOfFilesMadeAndOfThoseWrittenWhileBuilding(t *testing.T) {
	dir := t.TempDir()
	file := writeModel(t, dir, "stand.assembly.yaml", stand)
	w := &watch{seen: map[string]stamp{file: stampOf(file)}, started: time.Now().Add(-time.Second)}
	part := filepath.Join(dir, "slab.cad.yaml")
	w.built([]string{file, part})
	if w.look() {
		t.Fatal("a watch heard of files that stayed the same")
	}
	writeModel(t, dir, "slab.cad.yaml", slab("1.0"))
	if !w.look() || w.look() {
		t.Fatal("a watch did not hear once of a file made")
	}
	w = &watch{seen: map[string]stamp{}, started: time.Now().Add(-time.Second)}
	w.built([]string{part})
	if !w.look() || w.look() {
		t.Fatal("a watch did not hear once of a file written since its build began")
	}
}

func TestPicturesKeepTheLatestOfEachCamera(t *testing.T) {
	p := newPictures()
	img := func(n int) *image.RGBA { return image.NewRGBA(image.Rect(0, 0, n, 1)) }
	mug := func(azimuth float64) scenraview.Model {
		return scenraview.Model{File: "mug.glb", Camera: flowfile.Camera{Azimuth: azimuth}}
	}
	if got, _ := p.of(mug(0), mug(0).Camera); got != nil {
		t.Fatal("a picture of nothing")
	}
	front, side := img(1), img(2)
	p.keep(mug(0), img(3))
	p.keep(mug(0), front)
	p.keep(mug(90), side)
	p.keep(scenraview.Model{File: "cup.glb"}, img(4))
	if got, at := p.of(mug(0), mug(0).Camera); got != front || at != mug(0).Camera {
		t.Fatalf("the front is %v from %v", got, at)
	}
	if got, at := p.of(mug(0), flowfile.Camera{Azimuth: 45}); got != side || at != mug(90).Camera {
		t.Fatalf("elsewhere shows %v from %v, want the latest", got, at)
	}
	if len(p.all) != 3 {
		t.Fatalf("kept %d pictures", len(p.all))
	}
	big := image.NewRGBA(image.Rect(0, 0, keptSide, keptSide))
	for i := range keptBytes/len(big.Pix) + 1 {
		p.keep(scenraview.Model{File: strings.Repeat("x", i+1)}, big)
	}
	if got, _ := p.of(mug(0), mug(0).Camera); got != nil || p.size > keptBytes {
		t.Fatalf("pictures take %d bytes, of %d", p.size, keptBytes)
	}
}
