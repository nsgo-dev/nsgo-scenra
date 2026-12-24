package scenraview

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"slices"
	"strconv"
	"sync/atomic"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
	"github.com/nsgo-dev/nsgo-scenra/flowproject"
	"github.com/nsgo-dev/nsgo-scenra/scenraview/locales"
)

// Device shell form factors for 3D device presentation.
const (
	DeviceShellPhone   = "phone"
	DeviceShellTablet  = "tablet"
	DeviceShellLaptop  = "laptop"
	DeviceShellMonitor = "monitor"
)

// Device shell hardware finishes.
const (
	ShellFinishSilver = "silver"
	ShellFinishBlack  = "black"
	ShellFinishGold   = "gold"
	ShellFinishBlue   = "blue"
)

// DefaultDeviceShellCamera is the hero 3/4 orbit angle used when opening 3D device presentation.
var DefaultDeviceShellCamera = flowfile.Camera{Azimuth: 28, Elevation: 14}

// Device shell export dimensions in pixels (square transparent PNG).
const device3DExportPixels = 1600

// device3DSpinSpeed is the turntable spin speed in degrees per second.
const device3DSpinSpeed = 24

// DeviceShell describes a 3D hardware enclosure displaying a rendered design screen.
type DeviceShell struct {
	// Kind is one of DeviceShellPhone, DeviceShellTablet, DeviceShellLaptop or DeviceShellMonitor.
	Kind string
	// Finish is one of ShellFinishSilver, ShellFinishBlack, ShellFinishGold or ShellFinishBlue.
	Finish string
	// ScreenWidth and ScreenHeight are the design's logical size in points,
	// used to match the device screen's exact aspect ratio.
	ScreenWidth  float64
	ScreenHeight float64
	// ScreenRadius is the display corner radius in points (0 uses the device's default).
	ScreenRadius float64
	// Screen is the rendered design image mapped onto the device display; nil shows a dark screen.
	Screen *image.RGBA
}

// DeviceShellLook drives an interactive 3D device shell viewport.
type DeviceShellLook struct {
	// Camera is the target orbit viewing angle in degrees.
	Camera func() flowfile.Camera
	// OnCamera hears orbit angle updates as the user drags or orbits the 3D device.
	OnCamera func(flowfile.Camera)
	// Reset counts user requests to re-frame the camera to Camera() at default distance.
	Reset func() int
	// Spin is the turntable rotation speed in degrees per second (0 when paused).
	Spin func() float64
	// OnShown hears whether the 3D shell rendered successfully.
	OnShown func(bool)
}

// DeviceShellRenderer is an optional interface a host's Models may implement to
// present and export a design inside an interactive 3D device shell.
type DeviceShellRenderer interface {
	ViewDeviceShell(cx *core.Scope, shell func() DeviceShell, look DeviceShellLook) core.Node
	RenderDeviceShell(ctx context.Context, shell DeviceShell, camera flowfile.Camera, width, height int) (*image.RGBA, error)
}

func normalizeShellFinish(v string) string {
	switch v {
	case ShellFinishBlack, ShellFinishGold, ShellFinishBlue:
		return v
	default:
		return ShellFinishSilver
	}
}

func normalizeDesktopShellKind(v string) string {
	if v == DeviceShellMonitor {
		return DeviceShellMonitor
	}
	return DeviceShellLaptop
}

func normalizeShellKind(v string) string {
	switch v {
	case DeviceShellPhone, DeviceShellTablet, DeviceShellLaptop, DeviceShellMonitor:
		return v
	default:
		return ""
	}
}

func defaultShellKindForDevice(device, desktopPref string) string {
	switch device {
	case "tablet":
		return DeviceShellTablet
	case "desktop":
		return normalizeDesktopShellKind(desktopPref)
	default:
		return DeviceShellPhone
	}
}

func defaultScreenRadius(device string) float64 {
	switch device {
	case "tablet":
		return 28
	case "desktop":
		return 12
	default:
		return 44
	}
}

func deviceIconFor(device string) func() *core.SVG {
	switch device {
	case DeviceShellTablet:
		return lucide.Tablet
	case "desktop", DeviceShellLaptop:
		return lucide.Laptop
	case DeviceShellMonitor:
		return lucide.Monitor
	default:
		return lucide.Smartphone
	}
}

func screenDisplayName(f flowfile.File, i int, pics flowproject.Assets, lang string) string {
	if i < 0 || i >= len(f.Screens) {
		return ""
	}
	s := f.Screens[i]
	if name := named(pics, lang, s.Key, s.Name); name != "" {
		return name
	}
	if s.ID != "" {
		return s.ID
	}
	return strconv.Itoa(i + 1)
}

func (e *Editor) deviceShellRenderer() DeviceShellRenderer {
	r, _ := e.opts.Models.(DeviceShellRenderer)
	return r
}

// CanShowDevice3D reports whether the open document can be presented inside a 3D device shell.
func (e *Editor) CanShowDevice3D() bool {
	if e.deviceShellRenderer() == nil || e.empty() || e.page.Get() != "" || e.cur().unread() {
		return false
	}
	f := e.cur().doc.Get()
	if f.Kind != flowfile.Design || len(f.Screens) == 0 {
		return false
	}
	return slices.ContainsFunc(f.Screens, func(s flowfile.Screen) bool { return len(s.UI) > 0 })
}

// Device3D reports whether the design canvas is currently presenting a design inside a 3D device shell.
func (e *Editor) Device3D() bool { return e.device3D.Get() }

// Device3DScreen returns the 0-based index of the design screen currently shown in 3D device mode.
func (e *Editor) Device3DScreen() int { return e.device3DScreen.Get() }

// Device3DFinish returns the active 3D device hardware finish.
func (e *Editor) Device3DFinish() string { return e.device3DFinish.Get() }

// SetDevice3DFinish sets the 3D device hardware finish (silver, black, gold, or blue).
func (e *Editor) SetDevice3DFinish(finish string) {
	e.device3DFinish.Set(normalizeShellFinish(finish))
}

// Device3DKind returns the resolved 3D shell form factor for the active screen.
func (e *Editor) Device3DKind() string {
	if override := e.device3DKind.Get(); override != "" {
		return override
	}
	f := e.cur().doc.Get()
	idx := e.device3DScreen.Get()
	device := ""
	if idx >= 0 && idx < len(f.Screens) {
		device = f.Screens[idx].Device
	}
	return defaultShellKindForDevice(device, e.device3DDesktop.Get())
}

// SetDevice3DKind overrides the active 3D shell form factor (phone, tablet, laptop, or monitor).
func (e *Editor) SetDevice3DKind(kind string) {
	k := normalizeShellKind(kind)
	if k == "" {
		return
	}
	if k == DeviceShellLaptop || k == DeviceShellMonitor {
		e.device3DDesktop.Set(k)
	}
	e.device3DKind.Set(k)
}

// preferredDevice3DScreen picks the screen index to show when entering 3D mode without an explicit screen:
// the screen of the selected element, else the screen selected in the Layers tree, else 0.
func (e *Editor) preferredDevice3DScreen() int {
	d := e.shown()
	f := d.doc.GetUntracked()
	if sel := d.element.GetUntracked(); sel != "" {
		if s, _, ok := splitKey(sel); ok && s >= 0 && s < len(f.Screens) {
			return s
		}
	}
	if e.selectedScreen >= 0 && e.selectedScreen < len(f.Screens) {
		return e.selectedScreen
	}
	return 0
}

// ShowDevice3D presents screenIndex of the open design file inside an interactive 3D device shell.
func (e *Editor) ShowDevice3D(screenIndex int) {
	if !core.Untracked(e.cx, e.CanShowDevice3D) {
		return
	}
	f := e.shown().doc.GetUntracked()
	if screenIndex < 0 || screenIndex >= len(f.Screens) {
		screenIndex = 0
	}
	e.cx.Batch(func() {
		e.device3DScreen.Set(screenIndex)
		e.device3DKind.Set("")
		e.device3DOrbit = DefaultDeviceShellCamera
		e.device3DCamera.Set(DefaultDeviceShellCamera)
		e.device3DSpin.Set(false)
		e.device3DReset.Update(func(n int) int { return n + 1 })
		e.device3D.Set(true)
	})
}

// SelectDevice3DScreen switches which screen of the open design file is shown in 3D mode.
func (e *Editor) SelectDevice3DScreen(screenIndex int) {
	f := e.shown().doc.GetUntracked()
	if f.Kind != flowfile.Design || screenIndex < 0 || screenIndex >= len(f.Screens) {
		return
	}
	prev := e.device3DScreen.GetUntracked()
	e.cx.Batch(func() {
		if prev >= 0 && prev < len(f.Screens) && f.Screens[prev].Device != f.Screens[screenIndex].Device {
			e.device3DKind.Set("")
		}
		e.device3DScreen.Set(screenIndex)
		if !e.device3D.GetUntracked() {
			e.device3DOrbit = DefaultDeviceShellCamera
			e.device3DCamera.Set(DefaultDeviceShellCamera)
			e.device3DSpin.Set(false)
			e.device3DReset.Update(func(n int) int { return n + 1 })
			e.device3D.Set(true)
		}
	})
}

// ExitDevice3D returns from 3D device shell presentation to the 2D design canvas.
func (e *Editor) ExitDevice3D() {
	e.cx.Batch(func() {
		e.device3DSpin.Set(false)
		e.device3D.Set(false)
	})
}

// ToggleDevice3D switches 3D device shell presentation on for the selected canvas, or off when active.
func (e *Editor) ToggleDevice3D() {
	if e.device3D.GetUntracked() {
		e.ExitDevice3D()
		return
	}
	e.ShowDevice3D(e.preferredDevice3DScreen())
}

// SetDevice3D enables or disables 3D device shell presentation (selecting screenIndex when >= 0).
func (e *Editor) SetDevice3D(on bool, screenIndex int) {
	if !on {
		e.ExitDevice3D()
		return
	}
	if screenIndex < 0 {
		screenIndex = e.preferredDevice3DScreen()
	}
	e.ShowDevice3D(screenIndex)
}

// SetDevice3DCamera shows the 3D device from cam, such as
// DefaultDeviceShellCamera to reset the view, and stops its spinning.
func (e *Editor) SetDevice3DCamera(cam flowfile.Camera) {
	e.cx.Batch(func() {
		e.device3DSpin.Set(false)
		e.device3DOrbit = cam
		e.device3DCamera.Set(cam)
		e.device3DReset.Update(func(n int) int { return n + 1 })
	})
}

// Device3DSpin says the 3D device turns on its own, which SetDevice3DSpin
// starts and stops; it never starts without a GPU or while the user
// reduces motion.
func (e *Editor) Device3DSpin() bool { return e.device3DSpin.Get() }
func (e *Editor) SetDevice3DSpin(on bool) {
	e.device3DSpin.Set(on && core.Untracked(e.cx, e.canSpinDevice3D))
}

func (e *Editor) canSpinDevice3D() bool {
	return e.cx.Env().SupportsGPU() && !e.cx.Env().ReduceMotion()
}

// ExportDevice3D renders the active 3D device shell at its current orbit angle
// and opens the export dialog.
func (e *Editor) ExportDevice3D() {
	r := e.deviceShellRenderer()
	if r == nil || !core.Untracked(e.cx, e.CanShowDevice3D) {
		return
	}
	d := e.shown()
	f := d.doc.GetUntracked()
	idx := e.device3DScreen.GetUntracked()
	if idx < 0 || idx >= len(f.Screens) {
		idx = 0
	}
	stem := exportFileStem(d.path, f, idx, "") + "-3d"
	cam := e.device3DOrbit
	sid := e.export.beginSession(stem, e.exportMatte())

	renderShell := func(sh DeviceShell) {
		go func() {
			img, err := r.RenderDeviceShell(e.cx.Context(), sh, cam, device3DExportPixels, device3DExportPixels)
			if err != nil {
				e.cx.Post(func() { e.export.finishCapture(sid, nil, err) })
				return
			}
			var buf bytes.Buffer
			if err := png.Encode(&buf, img); err != nil {
				e.cx.Post(func() { e.export.finishCapture(sid, nil, err) })
				return
			}
			data := buf.Bytes()
			e.cx.Post(func() { e.export.finishCapture(sid, data, nil) })
		}()
	}

	latest := e.device3DLatest.GetUntracked()
	if latest.Screen != nil && latest.Kind != "" {
		renderShell(latest)
		return
	}

	// Capture screen on demand if the interactive preview has not produced one yet.
	target, ok := e.currentTarget(d, idx)
	if !ok {
		e.export.finishCapture(sid, nil, errors.New("no design to export"))
		return
	}
	kind := core.Untracked(e.cx, e.Device3DKind)
	finish := e.device3DFinish.GetUntracked()
	radius := defaultScreenRadius(f.Screens[idx].Device)
	e.renderTargetPNGWith(target, "", true, func(data []byte, size core.Size, err error) {
		if err != nil {
			e.export.finishCapture(sid, nil, err)
			return
		}
		go func() {
			rgba, derr := decodeRGBA(data)
			if derr != nil {
				e.cx.Post(func() { e.export.finishCapture(sid, nil, derr) })
				return
			}
			renderShell(DeviceShell{
				Kind:         kind,
				Finish:       finish,
				ScreenWidth:  float64(size.Width),
				ScreenHeight: float64(size.Height),
				ScreenRadius: radius,
				Screen:       rgba,
			})
		}()
	})
}

func decodeRGBA(data []byte) (*image.RGBA, error) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba, nil
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	return out, nil
}

// designDevice3DTool is the 2D design canvas toolbar control to enter 3D device
// presentation. Single-screen files toggle directly; multi-screen files open a
// menu to choose which canvas to present in 3D.
func designDevice3DTool(cx *core.Scope, e *Editor) core.Node {
	tr := locales.For(cx)
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if !e.CanShowDevice3D() {
			return core.Group{}
		}
		f := e.cur().doc.Get()
		if len(f.Screens) <= 1 {
			return ui.IconButton{
				Icon:    lucide.Rotate3d,
				Label:   tr.Device3D(),
				Tooltip: keyed(cx, tr.Device3D(), e.opts.Keys.Device3D),
				OnPress: func() { e.ShowDevice3D(0) },
				TestID:  "design-device-3d",
			}
		}
		open := core.NewSignal(cx, false)
		names := e.DesignNames()
		items := make([]core.Node, 0, len(f.Screens))
		for i, sc := range f.Screens {
			i := i
			items = append(items, ui.MenuItem{
				Text:     names[i],
				Icon:     deviceIconFor(sc.Device),
				OnSelect: func() { e.ShowDevice3D(i) },
				TestID:   "design-device-3d-screen-" + strconv.Itoa(i),
			})
		}
		return ui.Menu{
			Open:         open.Get,
			OnOpenChange: func(o bool, _ base.Reason) { open.Set(o) },
			Face:         toolbarMenuFace(cx, lucide.Rotate3d, tr.ShowIn3DDevice(), nil),
			Label:        tr.ShowIn3DDevice(),
			Placement:    core.PlaceBottom,
			Align:        core.AlignCenter,
			MaxHeight:    320,
			Children:     items,
			TestID:       "design-device-3d",
		}
	})
}

// device3DPane presents one chosen canvas of the open design file inside an
// interactive, rotatable 3D hardware shell with floating presentation controls
// unless noToolbar.
func device3DPane(cx *core.Scope, e *Editor, look *core.Memo[lookOf], noToolbar bool) core.Node {
	r := e.deviceShellRenderer()
	if r == nil {
		return core.Group{}
	}
	colors := ui.ColorsOf(cx)

	// Escape exits 3D presentation back to the 2D canvas.
	cx.OnKey("escape", func() {
		if e.Device3D() {
			e.ExitDevice3D()
		}
	})

	captured := core.NewSignal[*image.RGBA](cx, nil)
	capturedSize := core.NewSignal(cx, core.Size{})
	capturedScreen := core.NewSignal(cx, -1)
	captureReady := core.NewSignal(cx, false)
	shown := core.NewSignal(cx, false)
	var capGen atomic.Uint64

	cx.Cleanup(func() {
		capGen.Add(1)
		e.device3DLatest.Set(DeviceShell{})
	})

	// Capture the selected design screen whenever the document, assets, theme,
	// language, wireframe mode or chosen screen changes. Wait for the first
	// capture before mounting the 3D viewport so we never build and upload a
	// throwaway nil-screen 3D scene while the initial capture is in flight.
	cx.Effect(func() {
		_ = look.Get()
		_ = e.Wireframe()
		_ = e.DesignTheme()
		_ = e.DesignLocale()
		idx := e.device3DScreen.Get()
		d := core.Untracked(cx, e.cur)
		f := d.doc.GetUntracked()
		if f.Kind != flowfile.Design || len(f.Screens) == 0 {
			cx.Post(e.ExitDevice3D)
			return
		}
		if idx < 0 || idx >= len(f.Screens) {
			idx = 0
			cx.Post(func() { e.device3DScreen.Set(0) })
		}
		target, ok := e.currentTarget(d, idx)
		if !ok {
			cx.Batch(func() {
				capturedScreen.Set(idx)
				captured.Set(nil)
				captureReady.Set(true)
			})
			return
		}
		gen := capGen.Add(1)
		failCapture := func() {
			if cx.Disposed() || capGen.Load() != gen {
				return
			}
			cx.Batch(func() {
				capturedScreen.Set(idx)
				captured.Set(nil)
				captureReady.Set(true)
			})
		}
		e.renderTargetPNGWith(target, "", true, func(data []byte, size core.Size, err error) {
			if err != nil {
				failCapture()
				return
			}
			if cx.Disposed() || capGen.Load() != gen {
				return
			}
			go func() {
				rgba, derr := decodeRGBA(data)
				if derr != nil {
					cx.Post(failCapture)
					return
				}
				if capGen.Load() != gen {
					return
				}
				cx.Post(func() {
					if cx.Disposed() || capGen.Load() != gen {
						return
					}
					cx.Batch(func() {
						capturedSize.Set(size)
						captured.Set(rgba)
						capturedScreen.Set(idx)
						captureReady.Set(true)
					})
				})
			}()
		})
	})

	shellMemo := core.NewMemo(cx, func() DeviceShell {
		f := e.cur().doc.Get()
		idx := capturedScreen.Get()
		if idx < 0 || idx >= len(f.Screens) {
			idx = e.device3DScreen.GetUntracked()
		}
		if idx < 0 || idx >= len(f.Screens) {
			idx = 0
		}
		var device string
		var w, h float64
		if idx < len(f.Screens) {
			device = f.Screens[idx].Device
			fw, fh := f.Size(idx)
			w, h = float64(fw), float64(fh)
		}
		if sz := capturedSize.Get(); sz.Width > 0 && sz.Height > 0 {
			w, h = float64(sz.Width), float64(sz.Height)
		}
		kind := e.device3DKind.Get()
		if kind == "" {
			kind = defaultShellKindForDevice(device, e.device3DDesktop.Get())
		}
		return DeviceShell{
			Kind:         kind,
			Finish:       e.Device3DFinish(),
			ScreenWidth:  w,
			ScreenHeight: h,
			ScreenRadius: defaultScreenRadius(device),
			Screen:       captured.Get(),
		}
	})

	cx.Effect(func() {
		sh := shellMemo.Get()
		core.Untracked(cx, func() bool {
			e.device3DLatest.Set(sh)
			return true
		})
	})

	var toolbar core.Node = core.Group{}
	if !noToolbar {
		toolbar = device3DToolbar(cx, e)
	}

	viewport := core.Show{
		When: captureReady.Get,
		Then: func(cx *core.Scope) core.Node {
			return r.ViewDeviceShell(cx, shellMemo.Get, DeviceShellLook{
				Camera: e.device3DCamera.Get,
				OnCamera: func(c flowfile.Camera) {
					e.device3DOrbit = c
				},
				Reset: e.device3DReset.Get,
				Spin: func() float64 {
					if e.device3DSpin.Get() {
						return device3DSpinSpeed
					}
					return 0
				},
				OnShown: func(ok bool) {
					shown.Set(ok)
				},
			})
		},
	}

	stage := core.View{
		TestID: "device3d-stage",
		StyleFunc: func() core.Style {
			in := e.insets.Get()
			top := in.Top
			if !noToolbar {
				top = max(top, floatGap+40)
			}
			return core.Style{
				Position: core.Absolute,
				Left:     core.Pt(in.Left),
				Right:    core.Pt(in.Right),
				Top:      core.Pt(top),
				Bottom:   core.Pt(e.covered.Get()),
			}
		},
		Children: []core.Node{
			viewport,
			core.Show{When: func() bool { return !shown.Get() }, Then: func(*core.Scope) core.Node {
				return core.View{
					PointerEvents: core.PointerEventsNone,
					Style: core.Style{
						Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0),
						AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
					},
					Children: []core.Node{ui.Spinner{Size: 22, LineWidth: 2, Tint: colors.Muted}},
				}
			}},
		},
	}

	return core.View{
		TestID:  "device3d-pane",
		NoFocus: true,
		Style:   core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)},
		Children: []core.Node{
			backdrop(e, colors.Inset),
			stage,
			toolbar,
		},
	}
}

// device3DToolbar is the tools floating over the 3D device: leaving it, the
// design it shows, its look, the angle it shows from and exporting it.
func device3DToolbar(cx *core.Scope, e *Editor) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)

	// Screen switcher for multi-screen files.
	screenPicker := core.Dynamic(func(cx *core.Scope) core.Node {
		f := e.cur().doc.Get()
		if len(f.Screens) <= 1 {
			return core.Group{}
		}
		open := core.NewSignal(cx, false)
		names := e.DesignNames()
		curIdx := e.device3DScreen.Get()
		if curIdx < 0 || curIdx >= len(f.Screens) {
			curIdx = 0
		}
		curName := names[curIdx]
		curIcon := deviceIconFor(f.Screens[curIdx].Device)

		face := core.View{
			Style: core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6,
				Height: core.Pt(28), Padding: core.Symmetric(0, 8),
				CornerRadius: 8,
			},
			StyleFunc: func() core.Style {
				return core.Style{
					Hover:  &core.Style{Background: ui.Alpha(colors.Text(), 0.08)},
					Active: &core.Style{Background: ui.Alpha(colors.Text(), 0.14)},
				}
			},
			Children: []core.Node{
				core.Icon{SVG: curIcon(), Style: core.Style{Width: core.Pt(15), Height: core.Pt(15), Color: core.ColorText}},
				core.Text{Content: curName, MaxLines: 1, Style: ui.TypeBody.Merge(core.Style{MaxWidth: core.Pt(150), Color: core.ColorText})},
				core.Icon{SVG: lucide.ChevronDown(), Style: core.Style{Width: core.Pt(13), Height: core.Pt(13), Color: core.ColorTextMuted}},
			},
		}

		items := make([]core.Node, 0, len(f.Screens))
		for i, sc := range f.Screens {
			i := i
			items = append(items, ui.MenuItem{
				Text:     names[i],
				Icon:     deviceIconFor(sc.Device),
				Checked:  func() bool { return e.device3DScreen.Get() == i },
				OnSelect: func() { e.SelectDevice3DScreen(i) },
				TestID:   "device3d-screen-" + strconv.Itoa(i),
			})
		}
		return ui.Menu{
			Open:         open.Get,
			OnOpenChange: func(o bool, _ base.Reason) { open.Set(o) },
			Face:         ui.Tooltip{Text: tr.SelectCanvas3D(), Placement: core.PlaceBottom, Trigger: face},
			Label:        tr.SelectCanvas3D(),
			Placement:    core.PlaceBottom,
			Align:        core.AlignCenter,
			MaxHeight:    320,
			Children:     items,
			TestID:       "device3d-screen",
		}
	})

	// Device form factor & finish picker.
	styleOpen := core.NewSignal(cx, false)
	styleMenu := ui.Menu{
		Open:         styleOpen.Get,
		OnOpenChange: func(o bool, _ base.Reason) { styleOpen.Set(o) },
		Face:         toolbarMenuFace(cx, lucide.Palette, tr.DeviceFinish(), nil),
		Label:        tr.DeviceFinish(),
		Placement:    core.PlaceBottom,
		Align:        core.AlignCenter,
		Children: []core.Node{
			ui.MenuItem{Text: tr.ShellPhone(), Icon: lucide.Smartphone, Checked: func() bool { return e.Device3DKind() == DeviceShellPhone }, OnSelect: func() { e.SetDevice3DKind(DeviceShellPhone) }, TestID: "device3d-kind-phone"},
			ui.MenuItem{Text: tr.ShellTablet(), Icon: lucide.Tablet, Checked: func() bool { return e.Device3DKind() == DeviceShellTablet }, OnSelect: func() { e.SetDevice3DKind(DeviceShellTablet) }, TestID: "device3d-kind-tablet"},
			ui.MenuItem{Text: tr.ShellLaptop(), Icon: lucide.Laptop, Checked: func() bool { return e.Device3DKind() == DeviceShellLaptop }, OnSelect: func() { e.SetDevice3DKind(DeviceShellLaptop) }, TestID: "device3d-kind-laptop"},
			ui.MenuItem{Text: tr.ShellMonitor(), Icon: lucide.Monitor, Checked: func() bool { return e.Device3DKind() == DeviceShellMonitor }, OnSelect: func() { e.SetDevice3DKind(DeviceShellMonitor) }, TestID: "device3d-kind-monitor"},
			ui.MenuSeparator{},
			ui.MenuItem{Text: tr.FinishSilver(), Checked: func() bool { return e.Device3DFinish() == ShellFinishSilver }, OnSelect: func() { e.SetDevice3DFinish(ShellFinishSilver) }, TestID: "device3d-finish-silver"},
			ui.MenuItem{Text: tr.FinishBlack(), Checked: func() bool { return e.Device3DFinish() == ShellFinishBlack }, OnSelect: func() { e.SetDevice3DFinish(ShellFinishBlack) }, TestID: "device3d-finish-black"},
			ui.MenuItem{Text: tr.FinishGold(), Checked: func() bool { return e.Device3DFinish() == ShellFinishGold }, OnSelect: func() { e.SetDevice3DFinish(ShellFinishGold) }, TestID: "device3d-finish-gold"},
			ui.MenuItem{Text: tr.FinishBlue(), Checked: func() bool { return e.Device3DFinish() == ShellFinishBlue }, OnSelect: func() { e.SetDevice3DFinish(ShellFinishBlue) }, TestID: "device3d-finish-blue"},
		},
		TestID: "device3d-style",
	}

	// Viewpoint presets menu.
	angleOpen := core.NewSignal(cx, false)
	angleMenu := ui.Menu{
		Open:         angleOpen.Get,
		OnOpenChange: func(o bool, _ base.Reason) { angleOpen.Set(o) },
		Face:         toolbarMenuFace(cx, lucide.Compass, tr.CameraPreset(), nil),
		Label:        tr.CameraPreset(),
		Placement:    core.PlaceBottom,
		Align:        core.AlignCenter,
		Children: []core.Node{
			ui.MenuItem{Text: tr.AngleHero(), OnSelect: func() { e.SetDevice3DCamera(DefaultDeviceShellCamera) }, TestID: "device3d-angle-hero"},
			ui.MenuItem{Text: tr.AngleFront(), OnSelect: func() { e.SetDevice3DCamera(flowfile.Camera{Azimuth: 0, Elevation: 0}) }, TestID: "device3d-angle-front"},
			ui.MenuItem{Text: tr.AngleLeft(), OnSelect: func() { e.SetDevice3DCamera(flowfile.Camera{Azimuth: -28, Elevation: 14}) }, TestID: "device3d-angle-left"},
			ui.MenuItem{Text: tr.AngleBack(), OnSelect: func() { e.SetDevice3DCamera(flowfile.Camera{Azimuth: 180, Elevation: 10}) }, TestID: "device3d-angle-back"},
		},
		TestID: "device3d-angle",
	}

	return canvasToolbar(cx, nil,
		ui.IconButton{Icon: lucide.ArrowLeft, Label: tr.Exit3DDevice(), Tooltip: keyed(cx, tr.Exit3DDevice(), "escape"), OnPress: e.ExitDevice3D, TestID: "device3d-exit"},
		screenPicker,
		styleMenu,
		angleMenu,
		ui.IconButton{
			Icon:     lucide.RotateCw,
			Label:    tr.Spin3D(),
			Selected: e.Device3DSpin,
			Disabled: func() bool { return !e.canSpinDevice3D() },
			OnPress:  func() { e.SetDevice3DSpin(!e.device3DSpin.GetUntracked()) },
			TestID:   "device3d-spin",
		},
		ui.IconButton{
			Icon:    lucide.RotateCcw,
			Label:   tr.ResetView3D(),
			OnPress: func() { e.SetDevice3DCamera(DefaultDeviceShellCamera) },
			TestID:  "device3d-reset",
		},
		designLocaleTool(cx, e, "device3d"),
		designThemeTool(cx, e, "device3d"),
		ui.IconButton{
			Icon:    lucide.ImageDown,
			Label:   tr.ExportImage(),
			OnPress: e.ExportDevice3D,
			TestID:  "device3d-export",
		},
	)
}
