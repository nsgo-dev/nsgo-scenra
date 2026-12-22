package scenraview

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
)

// startHostTools shows a Workspace without its toolbar under a bar of the
// host's own, a text telling what its tools would, as they follow it.
func startHostTools(t *testing.T, opts Options) (*nsgotest.App, *Editor) {
	t.Helper()
	var e *Editor
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		e = New(cx, opts)
		return core.View{Style: ui.FillRest, Children: []core.Node{
			core.Text{TestID: "host-tools", ContentFunc: func() string {
				return fmt.Sprintf("zoom=%.0f in=%v out=%v taps=%v", e.Zoom()*100, e.CanZoomIn(), e.CanZoomOut(), e.HasTaps())
			}},
			Workspace{Editor: e, NoToolbar: true},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS}), nsgotest.Size(1000, 700))
	return app, e
}

func TestAHostDrawsTheToolsOfEveryPage(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"variables.yaml":           "variables:\n  brand: \"#d97706\"\n",
		"home.scenra":              "design height=2000\ntext \"Tall\"\n",
		"cart.scenra":              "design\ntext \"Pay\" tap=\"open home\"\n",
		"memo.scenra":              "design\ntext \"Total\" note=\"Rounded\"\n",
		"flows/pay.scenra":         "flow\nnode a \"Charge\"\na -> b\n",
		"flows/none.scenra":        "flow\n",
		"broken.scenra":            "box\n",
		"components/button.scenra": "component\ntext \"Button\"\n",
	})
	app, e := startHostTools(t, Options{})
	told := func(want string) {
		t.Helper()
		app.Settle()
		if got := app.Find("id:host-tools").Text; got != want {
			t.Fatalf("the host's tools tell %q, want %q", got, want)
		}
		for _, id := range []string{"design-zoom-in", "design-theme", "design-export-png", "design-show-taps", "zoom-in", "direction", "showcase-zoom-in", "showcase-theme"} {
			if app.Exists("id:" + id) {
				t.Fatalf("%s shows", id)
			}
		}
	}
	const nothing = "zoom=0 in=false out=false taps=false"
	told(nothing)

	openPath(t, app, e, filepath.Join(dir, "home.scenra"))
	app.WaitFor("design >> text:Tall", 5*time.Second)
	app.Settle()
	// The design fits the pane whole, with the same margin over it as under
	// it.
	_, y, zoom := e.designCanvas.state.Camera()
	pane := app.Find("id:design-camera-pointer").Bounds()
	if bottom := float64(pane.Size.Height) - y - 2000*zoom; y < designFitMargin-1 || y > designFitMargin+1 || bottom < designFitMargin-1 || bottom > designFitMargin+1 {
		t.Fatalf("the design fits %v from the top and %v from the bottom, not %v", y, bottom, designFitMargin)
	}
	told(fmt.Sprintf("zoom=%.0f in=true out=true taps=false", zoom*100))
	app.Post(e.ActualSize)
	told("zoom=100 in=true out=true taps=false")
	for range 20 {
		app.Post(e.ZoomIn)
	}
	told("zoom=400 in=false out=true taps=false")
	for range 40 {
		app.Post(e.ZoomOut)
	}
	told("zoom=10 in=true out=false taps=false")

	// The pages cover the design, whose zoom is told again after them.
	app.Post(e.ShowVariables)
	app.WaitFor("id:variables", 5*time.Second)
	told(nothing)
	app.Post(e.ShowComponents)
	app.WaitFor("id:showcase >> text:Button", 5*time.Second)
	app.Post(e.ActualSize)
	told("zoom=100 in=true out=true taps=false")
	app.Post(func() { e.open(filepath.Join(dir, "home.scenra")) })
	told("zoom=10 in=true out=false taps=false")

	openPath(t, app, e, filepath.Join(dir, "flows", "pay.scenra"))
	app.WaitFor("flow >> label:Charge", 5*time.Second)
	app.Post(e.ActualSize)
	told("zoom=100 in=true out=true taps=false")
	openPath(t, app, e, filepath.Join(dir, "flows", "none.scenra"))
	told(nothing)
	openPath(t, app, e, filepath.Join(dir, "broken.scenra"))
	told(nothing)

	// A tap or a note is something to show.
	for name, text := range map[string]string{"cart": "Pay", "memo": "Total"} {
		openPath(t, app, e, filepath.Join(dir, name+".scenra"))
		app.WaitFor("design >> text:"+text, 5*time.Second)
		app.Post(e.ActualSize)
		told("zoom=100 in=true out=true taps=true")
	}
	app.Post(e.ShowComponents)
	app.WaitFor("id:showcase >> text:Button", 5*time.Second)
	app.Post(e.ActualSize)
	told("zoom=100 in=true out=true taps=false")
}

func TestAHostShowsTheTaps(t *testing.T) {
	app, e := startHostTools(t, Options{})
	openPath(t, app, e, writeFlow(t, "home.scenra", "design\ntext \"Pay\" tap=\"open home\"\n"))
	app.WaitFor("design >> text:Pay", 5*time.Second)
	glow := func() float32 { return app.Animated("id:design-taps").Opacity }
	app.Advance(3 * time.Second)
	if got := glow(); got != 0 {
		t.Fatalf("the taps still glow at %v", got)
	}
	app.Post(e.ShowTaps)
	app.Advance(400 * time.Millisecond)
	if got := glow(); got != 1 {
		t.Fatalf("the taps shown glow at %v", got)
	}
	app.Advance(3 * time.Second)
	if got := glow(); got != 0 {
		t.Fatalf("the taps shown keep glowing at %v", got)
	}
}

func TestAHostListsTheDesignsAndTheirLocales(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"home.scenra":          "design a key=home\ntext key=hi\n\ndesign b name=\"Detail\"\ntext \"More\"\n\ndesign c\ntext \"Last\"\n",
		"locales/en.yaml":      "home: Home\nhi: Hello\n",
		"locales/zh-Hans.yaml": "home: 首页\nhi: 你好\n",
	})
	app, e := startHostTools(t, Options{})
	openPath(t, app, e, filepath.Join(dir, "home.scenra"))
	app.WaitFor("design >> text:Hello", 5*time.Second)
	read := func(f func() []string) []string { return core.Untracked(e.cx, f) }
	if got := read(e.DesignLocales); !slices.Equal(got, []string{"en", "zh-Hans"}) {
		t.Fatalf("the locales are %q", got)
	}
	if got := read(e.DesignNames); !slices.Equal(got, []string{"Home", "Detail", "c"}) {
		t.Fatalf("the designs are named %q", got)
	}
	app.Post(func() { e.SetDesignLocale("zh-Hans") })
	app.WaitFor("design >> text:你好", 5*time.Second)
	if got := read(e.DesignNames); !slices.Equal(got, []string{"首页", "Detail", "c"}) {
		t.Fatalf("the designs are named %q in Chinese", got)
	}

	if core.Untracked(e.cx, e.ElementSelected) {
		t.Fatal("an element starts selected")
	}
	app.Post(func() {
		if err := e.SelectElement("b", "0"); err != nil {
			t.Error(err)
		}
	})
	app.Settle()
	if !core.Untracked(e.cx, e.ElementSelected) {
		t.Fatal("the element selected is not told of")
	}
}

func TestAHostDrawsTheToolsOfThe3DDevice(t *testing.T) {
	models := &fakeDeviceShellModels{}
	app, e := startHostTools(t, Options{Models: models})
	e.captureFn = func(_ *core.Scope, _ *core.Ref, _ core.Size, done func([]byte, error)) {
		done(testPNG(t, 120, 240), nil)
	}
	openPath(t, app, e, writeFlow(t, "home.scenra", "design device=phone\ntext \"Pay\" tap=\"open home\"\n"))
	app.WaitFor("design >> text:Pay", 5*time.Second)
	app.Post(func() { e.ShowDevice3D(0) })
	app.WaitFor("id:fake-device3d-viewport", 5*time.Second)
	app.Settle()
	if app.Exists("id:device3d-exit") || app.Exists("id:device3d-theme") {
		t.Fatal("the 3D device's tools show")
	}
	// The device takes the room of the tools, and hides the design's zoom
	// and taps.
	if stage, pane := app.Find("id:device3d-stage").Bounds(), app.Find("id:device3d-pane").Bounds(); stage != pane {
		t.Fatalf("the device shows in %v of %v", stage, pane)
	}
	if got := app.Find("id:host-tools").Text; got != "zoom=0 in=false out=false taps=false" {
		t.Fatalf("the host's tools tell %q", got)
	}

	spins := func() bool { return core.Untracked(e.cx, e.Device3DSpin) }
	app.Post(func() { e.SetDevice3DSpin(true) })
	app.Settle()
	if want := core.Untracked(e.cx, e.canSpinDevice3D); spins() != want {
		t.Fatalf("the device spins: %v, want %v", spins(), want)
	}
	back := flowfile.Camera{Azimuth: 180, Elevation: 10}
	app.Post(func() { e.SetDevice3DCamera(back) })
	app.Settle()
	models.mu.Lock()
	cam := models.lastCam
	models.mu.Unlock()
	if cam != back || spins() {
		t.Fatalf("the device shows from %v, spinning: %v", cam, spins())
	}
	app.Post(e.ExitDevice3D)
	app.WaitForGone("id:device3d-pane", time.Second)
	if got := app.Find("id:host-tools").Text; got == "zoom=0 in=false out=false taps=false" {
		t.Fatal("the design's tools stay off after the 3D device")
	}
}
