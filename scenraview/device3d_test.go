package scenraview

import (
	"context"
	"image"
	"image/color"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
)

type fakeDeviceShellModels struct {
	mu          sync.Mutex
	seen        []DeviceShell
	camEffects  int
	lastCam     flowfile.Camera
	renderCalls int
	renderShell DeviceShell
	renderCam   flowfile.Camera
	onCamera    func(flowfile.Camera)
}

func (f *fakeDeviceShellModels) View(*core.Scope, Model, ModelLook) core.Node { return core.View{} }

func (f *fakeDeviceShellModels) Render(context.Context, Model, int, int) (*image.RGBA, error) {
	return image.NewRGBA(image.Rect(0, 0, 16, 16)), nil
}

func (f *fakeDeviceShellModels) ViewDeviceShell(cx *core.Scope, shell func() DeviceShell, look DeviceShellLook) core.Node {
	f.mu.Lock()
	f.onCamera = look.OnCamera
	f.mu.Unlock()
	cx.Effect(func() {
		sh := shell()
		f.mu.Lock()
		f.seen = append(f.seen, sh)
		f.mu.Unlock()
		if look.OnShown != nil {
			look.OnShown(true)
		}
	})
	cx.Effect(func() {
		cam := look.Camera()
		if look.Reset != nil {
			_ = look.Reset()
		}
		f.mu.Lock()
		f.camEffects++
		f.lastCam = cam
		f.mu.Unlock()
	})
	return core.View{TestID: "fake-device3d-viewport", Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)}}
}

func (f *fakeDeviceShellModels) RenderDeviceShell(_ context.Context, shell DeviceShell, camera flowfile.Camera, w, h int) (*image.RGBA, error) {
	f.mu.Lock()
	f.renderCalls++
	f.renderShell = shell
	f.renderCam = camera
	f.mu.Unlock()
	img := image.NewRGBA(image.Rect(0, 0, max(1, w), max(1, h)))
	img.SetRGBA(0, 0, color.RGBA{R: 10, G: 20, B: 30, A: 255})
	return img, nil
}

func (f *fakeDeviceShellModels) latest() DeviceShell {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.seen) == 0 {
		return DeviceShell{}
	}
	return f.seen[len(f.seen)-1]
}

func TestDevice3DHiddenWithoutRenderer(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"home.scenra": "design device=phone\nbox class=\"p-4\"\n  text \"Hello\"\nend\n",
	})
	var e *Editor
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		e = New(cx, Options{})
		return Window{Editor: e}
	}, nsgotest.Size(1280, 800))
	openPath(t, app, e, filepath.Join(dir, "home.scenra"))

	if e.CanShowDevice3D() {
		t.Fatal("CanShowDevice3D should be false without a DeviceShellRenderer")
	}
	if app.Exists("id:design-device-3d") {
		t.Fatal("design-device-3d button should not show without a DeviceShellRenderer")
	}
}

func TestDevice3DSingleScreenAndExport(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"home.scenra": "design name=\"Home\" device=phone\nbox class=\"p-4\"\n  text \"Welcome\"\nend\n",
	})
	models := &fakeDeviceShellModels{}
	var e *Editor
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		e = New(cx, Options{Models: models})
		return Window{Editor: e}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS}), nsgotest.Size(1280, 800))
	wantPNG := testPNG(t, 120, 240)
	e.captureFn = func(_ *core.Scope, _ *core.Ref, _ core.Size, done func([]byte, error)) {
		done(wantPNG, nil)
	}
	openPath(t, app, e, filepath.Join(dir, "home.scenra"))

	if !e.CanShowDevice3D() {
		t.Fatal("CanShowDevice3D should be true for a non-empty design")
	}
	app.WaitFor("id:design-device-3d", 2*time.Second)
	app.Press("id:design-device-3d")

	app.WaitUntil(3*time.Second, func() bool {
		return e.Device3D() && models.latest().Screen != nil
	})
	got := models.latest()
	if got.Kind != DeviceShellPhone || got.Finish != ShellFinishSilver {
		t.Fatalf("initial shell = (%q, %q), want (phone, silver)", got.Kind, got.Finish)
	}
	if !app.Exists("id:device3d-pane") || !app.Exists("id:fake-device3d-viewport") {
		t.Fatal("expected device3d-pane and fake-device3d-viewport to mount")
	}

	// Switch finish and form factor in place.
	app.Post(func() {
		e.SetDevice3DFinish(ShellFinishBlack)
		e.SetDevice3DKind(DeviceShellTablet)
	})
	app.WaitUntil(2*time.Second, func() bool {
		sh := models.latest()
		return sh.Finish == ShellFinishBlack && sh.Kind == DeviceShellTablet
	})

	// Simulate user orbiting the 3D device, then export PNG at that exact angle.
	customCam := flowfile.Camera{Azimuth: -42, Elevation: 18}
	models.mu.Lock()
	onCam := models.onCamera
	models.mu.Unlock()
	if onCam == nil {
		t.Fatal("ViewDeviceShell did not receive OnCamera callback")
	}
	app.Post(func() {
		onCam(customCam)
		e.Export()
	})
	app.WaitUntil(3*time.Second, func() bool {
		models.mu.Lock()
		defer models.mu.Unlock()
		return models.renderCalls > 0
	})
	models.mu.Lock()
	rcam := models.renderCam
	rshell := models.renderShell
	models.mu.Unlock()
	if rcam != customCam {
		t.Fatalf("Export rendered camera %v, want %v", rcam, customCam)
	}
	if rshell.Kind != DeviceShellTablet || rshell.Finish != ShellFinishBlack || rshell.Screen == nil {
		t.Fatalf("Export rendered shell (%q, %q, screen=%v)", rshell.Kind, rshell.Finish, rshell.Screen != nil)
	}

	// Dismiss the export dialog before exiting 3D mode.
	app.WaitFor("id:export-cancel", 2*time.Second)
	app.Press("id:export-cancel")
	app.WaitUntil(2*time.Second, func() bool { return !core.Untracked(e.cx, e.export.open.Get) })

	// Exit 3D mode via toolbar button.
	app.WaitFor("id:device3d-exit", 2*time.Second)
	app.Press("id:device3d-exit")
	app.WaitUntil(2*time.Second, func() bool { return !e.Device3D() })
}

func TestDevice3DMultiScreenSelectionAndExitOnFileSwitch(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"screens.scenra": "design mobile name=\"Mobile\" device=phone\n" +
			"box class=\"p-4\"\n  text \"Phone UI\"\nend\n" +
			"design web name=\"Web\" device=desktop\n" +
			"box class=\"p-6\"\n  text \"Desktop UI\"\nend\n",
		"flows/auth.scenra": "flow\nnode a \"Start\"\nnode b \"Done\"\na -> b\n",
	})
	models := &fakeDeviceShellModels{}
	var e *Editor
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		e = New(cx, Options{Models: models})
		return Window{Editor: e}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS}), nsgotest.Size(1280, 800))
	e.captureFn = func(_ *core.Scope, _ *core.Ref, _ core.Size, done func([]byte, error)) {
		done(testPNG(t, 120, 120), nil)
	}
	openPath(t, app, e, filepath.Join(dir, "screens.scenra"))

	// Select an element on screen 1 (Web / desktop) and toggle 3D mode:
	// ToggleDevice3D should automatically pick screen 1.
	var selErr error
	app.Post(func() {
		selErr = e.SelectElement("web", "0")
		if selErr == nil {
			e.ToggleDevice3D()
		}
	})
	app.Settle()
	if selErr != nil {
		t.Fatalf("SelectElement: %v", selErr)
	}
	app.WaitUntil(3*time.Second, func() bool {
		sh := models.latest()
		return e.Device3D() && e.Device3DScreen() == 1 && sh.Kind == DeviceShellLaptop && sh.Screen != nil
	})

	// Multi-screen files show the in-3D canvas switcher menu.
	if !app.Exists("id:device3d-screen") {
		t.Fatal("expected device3d-screen switcher in multi-screen 3D mode")
	}

	// Switch to screen 0 (Mobile / phone) directly inside 3D mode.
	app.Post(func() { e.SelectDevice3DScreen(0) })
	app.WaitUntil(3*time.Second, func() bool {
		sh := models.latest()
		return e.Device3DScreen() == 0 && sh.Kind == DeviceShellPhone
	})

	// Switching to a flow file automatically exits 3D mode.
	var openErr error
	app.Post(func() { openErr = e.OpenPath(filepath.Join(dir, "flows", "auth.scenra")) })
	app.Settle()
	if openErr != nil {
		t.Fatalf("OpenPath flow: %v", openErr)
	}
	app.WaitUntil(2*time.Second, func() bool { return !e.Device3D() && !e.CanShowDevice3D() })
}

func TestDevice3DPersistsFinishAndDesktopKind(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"desk.scenra": "design device=desktop\nbox class=\"p-4\"\n  text \"Desk\"\nend\n",
	})
	models := &fakeDeviceShellModels{}
	var e *Editor
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		e = New(cx, Options{Models: models, Remember: "device3d-test"})
		return Window{Editor: e}
	}, nsgotest.Size(1280, 800))
	openPath(t, app, e, filepath.Join(dir, "desk.scenra"))

	app.Post(func() {
		e.SetDevice3DFinish(ShellFinishBlue)
		e.SetDevice3DKind(DeviceShellMonitor)
	})
	app.Settle()

	kept := map[string]string{}
	for _, key := range []string{"device3d-test.device3DFinish", "device3d-test.device3DDesktop"} {
		kept[key], _ = app.Storage().GetItem(key)
	}

	// Re-create editor with the same stored preferences and verify they restore.
	var e2 *Editor
	app2 := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		e2 = New(cx, Options{Models: models, Remember: "device3d-test"})
		return Window{Editor: e2}
	}, nsgotest.Size(1280, 800), nsgotest.Storage(kept))
	openPath(t, app2, e2, filepath.Join(dir, "desk.scenra"))

	if e2.Device3DFinish() != ShellFinishBlue {
		t.Fatalf("restored finish = %q, want %q (kept=%v)", e2.Device3DFinish(), ShellFinishBlue, kept)
	}
	if e2.Device3DKind() != DeviceShellMonitor {
		t.Fatalf("restored desktop kind = %q, want %q (kept=%v)", e2.Device3DKind(), DeviceShellMonitor, kept)
	}
}

func TestDevice3DNoThrowawayBuildOrCameraChurn(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"home.scenra": "design name=\"Home\" device=phone\nbox class=\"p-4\"\n  text \"Welcome\"\nend\n",
	})
	models := &fakeDeviceShellModels{}
	var e *Editor
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		e = New(cx, Options{Models: models})
		return Window{Editor: e}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS}), nsgotest.Size(1280, 800))
	wantPNG := testPNG(t, 120, 240)
	e.captureFn = func(_ *core.Scope, _ *core.Ref, _ core.Size, done func([]byte, error)) {
		done(wantPNG, nil)
	}
	openPath(t, app, e, filepath.Join(dir, "home.scenra"))

	app.Post(func() { e.ShowDevice3D(0) })
	app.WaitUntil(3*time.Second, func() bool {
		return e.Device3D() && models.latest().Screen != nil
	})
	app.Settle()

	models.mu.Lock()
	seen := append([]DeviceShell(nil), models.seen...)
	camRunsBefore := models.camEffects
	onCam := models.onCamera
	models.mu.Unlock()

	if len(seen) != 1 || seen[0].Screen == nil {
		t.Fatalf("expected exactly 1 initial shell build with non-nil screen, got %d (nil=%v)", len(seen), len(seen) > 0 && seen[0].Screen == nil)
	}

	// Orbiting via OnCamera must not re-fire reactive camera effects.
	app.Post(func() {
		for i := 0; i < 10; i++ {
			onCam(flowfile.Camera{Azimuth: float64(i * 5), Elevation: 12})
		}
	})
	app.Settle()

	models.mu.Lock()
	camRunsAfter := models.camEffects
	models.mu.Unlock()
	if camRunsAfter != camRunsBefore {
		t.Fatalf("OnCamera caused %d reactive camera effect re-runs, want 0", camRunsAfter-camRunsBefore)
	}
}
