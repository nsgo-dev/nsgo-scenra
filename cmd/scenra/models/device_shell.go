package models

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"sync/atomic"
	"testing/fstest"

	"github.com/nsgo-dev/headless-kiln/apps/kiln/pkg/kiln"
	"github.com/nsgo-dev/headless-kiln/apps/kiln/pkg/modelview"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
	"github.com/nsgo-dev/nsgo-scenra/scenraview"
)

var (
	//go:embed devices/phone.glb
	phoneGLB []byte
	//go:embed devices/tablet.glb
	tabletGLB []byte
	//go:embed devices/laptop.glb
	laptopGLB []byte
	//go:embed devices/monitor.glb
	monitorGLB []byte
	//go:embed devices/studio.hdr
	studioHDR []byte
)

// placeholderScreenPNG is a 1x1 PNG used during kiln.LoadSceneFS so Kiln sets up
// the emissive material and sampler without encoding/decoding the full UI screen.
// The real *image.RGBA is swapped onto the built EmissiveTexture right after load.
var placeholderScreenPNG = func() []byte {
	var buf bytes.Buffer
	_ = png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 1, 1)))
	return buf.Bytes()
}()

const (
	// aspectFitTolerance lets near-matching screens (e.g. 390x800 on 0.46 phone,
	// 1200x760 on 1.545 laptop) fill edge-to-edge without hairline letterbox bars.
	aspectFitTolerance = 0.08
	maxScreenTexDim    = 2048
)

type deviceSpec struct {
	glb           []byte
	glbName       string
	nodes         []string
	screenAspect  float64 // native width/height in portrait (phone/tablet) or landscape (laptop/monitor)
	screenPosZ    float64 // subtle +Z offset when needed to prevent bezel/screen Z-fighting
	canLandscape  bool
	portraitHalfW float64 // half X extent in portrait, used to ground at Y=0 when rotated -90°
	portraitMidY  float64 // half Y extent in portrait, used to center X=0 when rotated -90°
}

var deviceSpecs = map[string]deviceSpec{
	scenraview.DeviceShellPhone: {
		glb:           phoneGLB,
		glbName:       "phone.glb",
		nodes:         []string{"frame", "back", "accent", "bezel", "lens", "lens_core", "flash", "dark", "screen"},
		screenAspect:  0.4600,
		canLandscape:  true,
		portraitHalfW: 0.3761,
		portraitMidY:  0.775,
	},
	scenraview.DeviceShellTablet: {
		glb:           tabletGLB,
		glbName:       "tablet.glb",
		nodes:         []string{"frame", "back", "accent", "bezel", "lens", "lens_core", "flash", "dark", "screen"},
		screenAspect:  0.6893,
		screenPosZ:    0.0012,
		canLandscape:  true,
		portraitHalfW: 0.587,
		portraitMidY:  0.825,
	},
	scenraview.DeviceShellLaptop: {
		glb:          laptopGLB,
		glbName:      "laptop.glb",
		nodes:        []string{"frame", "accent", "bezel", "keys", "legends", "trackpad", "lens", "dark", "screen"},
		screenAspect: 1.5451,
	},
	scenraview.DeviceShellMonitor: {
		glb:          monitorGLB,
		glbName:      "monitor.glb",
		nodes:        []string{"frame", "accent", "bezel", "dark", "screen"},
		screenAspect: 1.7801,
	},
}

func specForKind(kind string) deviceSpec {
	if sp, ok := deviceSpecs[kind]; ok {
		return sp
	}
	return deviceSpecs[scenraview.DeviceShellPhone]
}

type shellPalette struct {
	frameColor    string
	frameMetal    float64
	frameRough    float64
	backColor     string
	backMetal     float64
	backRough     float64
	accentColor   string
	trackpadColor string
}

func paletteForFinish(finish string) shellPalette {
	switch finish {
	case scenraview.ShellFinishBlack:
		return shellPalette{
			frameColor:    "#262930",
			frameMetal:    0.88,
			frameRough:    0.25,
			backColor:     "#1b1e24",
			backMetal:     0.18,
			backRough:     0.42,
			accentColor:   "#353942",
			trackpadColor: "#22252b",
		}
	case scenraview.ShellFinishGold:
		return shellPalette{
			frameColor:    "#d8c3a5",
			frameMetal:    0.90,
			frameRough:    0.22,
			backColor:     "#e5d7c1",
			backMetal:     0.14,
			backRough:     0.40,
			accentColor:   "#c7ae8b",
			trackpadColor: "#d1bc9d",
		}
	case scenraview.ShellFinishBlue:
		return shellPalette{
			frameColor:    "#3c4f68",
			frameMetal:    0.88,
			frameRough:    0.24,
			backColor:     "#2d3c50",
			backMetal:     0.16,
			backRough:     0.42,
			accentColor:   "#4c6280",
			trackpadColor: "#35465d",
		}
	default: // silver
		return shellPalette{
			frameColor:    "#d6d8dd",
			frameMetal:    0.90,
			frameRough:    0.22,
			backColor:     "#e4e6eb",
			backMetal:     0.14,
			backRough:     0.40,
			accentColor:   "#c0c4cc",
			trackpadColor: "#d0d3d9",
		}
	}
}

func isLandscapeShell(spec deviceSpec, sh scenraview.DeviceShell) bool {
	if !spec.canLandscape {
		return false
	}
	w, h := sh.ScreenWidth, sh.ScreenHeight
	if (w <= 0 || h <= 0) && sh.Screen != nil {
		b := sh.Screen.Bounds()
		w, h = float64(b.Dx()), float64(b.Dy())
	}
	return w > h && h > 0
}

// buildDeviceShellScene constructs a complete in-memory Kiln 3D scene for shell
// from the bundled real hardware GLB and studio HDRI assets.
func buildDeviceShellScene(shell scenraview.DeviceShell) (*kiln.Scene, error) {
	spec := specForKind(shell.Kind)
	pal := paletteForFinish(shell.Finish)
	landscape := isLandscapeShell(spec, shell)

	targetAspect := spec.screenAspect
	if landscape {
		targetAspect = 1.0 / spec.screenAspect
	}

	var screenImg *image.RGBA
	if shell.Screen != nil && shell.Screen.Bounds().Dx() > 0 && shell.Screen.Bounds().Dy() > 0 {
		screenImg = fitScreenImage(shell.Screen, targetAspect, landscape)
	}
	hasScreenTex := screenImg != nil

	fsys := fstest.MapFS{
		spec.glbName: &fstest.MapFile{Data: spec.glb},
		"studio.hdr": &fstest.MapFile{Data: studioHDR},
	}

	if hasScreenTex {
		fsys["screen.png"] = &fstest.MapFile{Data: placeholderScreenPNG}
	}

	// Material definitions for all hardware roles.
	fsys["frame.material.yaml"] = &fstest.MapFile{Data: []byte(fmt.Sprintf(`type: material
version: 1
name: Frame
baseColor: '%s'
metallic: %.2f
roughness: %.2f
clearcoat: 0.12
clearcoatRoughness: 0.24
`, pal.frameColor, pal.frameMetal, pal.frameRough))}

	fsys["back.material.yaml"] = &fstest.MapFile{Data: []byte(fmt.Sprintf(`type: material
version: 1
name: Back
baseColor: '%s'
metallic: %.2f
roughness: %.2f
clearcoat: 0.25
clearcoatRoughness: 0.30
`, pal.backColor, pal.backMetal, pal.backRough))}

	fsys["accent.material.yaml"] = &fstest.MapFile{Data: []byte(fmt.Sprintf(`type: material
version: 1
name: Accent
baseColor: '%s'
metallic: 0.90
roughness: 0.20
`, pal.accentColor))}

	fsys["bezel.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: Bezel
baseColor: '#07080b'
metallic: 0.04
roughness: 0.06
clearcoat: 0.95
clearcoatRoughness: 0.03
`)}

	fsys["lens.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: Lens
baseColor: '#040508'
metallic: 0.0
roughness: 0.06
clearcoat: 0.75
clearcoatRoughness: 0.04
`)}

	fsys["lens_core.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: LensCore
baseColor: '#0b1838'
metallic: 0.18
roughness: 0.04
clearcoat: 0.95
clearcoatRoughness: 0.02
`)}

	fsys["flash.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: Flash
baseColor: '#f5eedc'
metallic: 0.05
roughness: 0.18
clearcoat: 0.85
clearcoatRoughness: 0.08
`)}

	fsys["dark.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: Dark
baseColor: '#14161b'
metallic: 0.25
roughness: 0.48
`)}

	fsys["keys.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: Keys
baseColor: '#16181d'
metallic: 0.04
roughness: 0.56
`)}

	fsys["legends.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: Legends
baseColor: '#cfd4dc'
metallic: 0.0
roughness: 0.55
`)}

	fsys["trackpad.material.yaml"] = &fstest.MapFile{Data: []byte(fmt.Sprintf(`type: material
version: 1
name: Trackpad
baseColor: '%s'
metallic: 0.55
roughness: 0.24
clearcoat: 0.35
clearcoatRoughness: 0.16
`, pal.trackpadColor))}

	if hasScreenTex {
		fsys["screen.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: Screen
baseColor: '#040507'
metallic: 0.0
roughness: 0.08
clearcoat: 0.35
clearcoatRoughness: 0.05
repeat: false
emissive: '#ffffff'
emissiveMap:
  texture: screen.png
  strength: 1.25
`)}
	} else {
		fsys["screen.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: ScreenOff
baseColor: '#0e1015'
metallic: 0.02
roughness: 0.08
clearcoat: 0.90
clearcoatRoughness: 0.04
`)}
	}

	var objectsYAML bytes.Buffer
	writeNode := func(indent, node string) {
		fmt.Fprintf(&objectsYAML, "%s- id: %s\n%s  model: %s\n%s  modelNode: %s\n%s  material: %s.material.yaml\n",
			indent, node, indent, spec.glbName, indent, node, indent, node)
		if node == "screen" && spec.screenPosZ != 0 {
			fmt.Fprintf(&objectsYAML, "%s  posZ: %.6f\n", indent, spec.screenPosZ)
		}
	}
	if landscape {
		fmt.Fprintf(&objectsYAML, "      - id: device\n        x: %.4f\n        y: %.4f\n        rotZ: %.10f\n        children:\n",
			-spec.portraitMidY, spec.portraitHalfW, -math.Pi/2)
		for _, node := range spec.nodes {
			writeNode("          ", node)
		}
	} else {
		for _, node := range spec.nodes {
			writeNode("      ", node)
		}
	}

	sceneYAML := fmt.Sprintf(`version: 4
name: DeviceShell
environment:
  ambientColor: '#ffffff'
  ambientIntensity: 0.18
  iblIntensity: 1.15
  tonemapping: neutral
  exposure: 1.0
  sky:
    kind: hdr
    hdr: studio.hdr
    radianceSize: 256
layers:
  - name: default
    objects:
      - id: key_light
        rotX: -0.55
        rotY: 0.60
        light:
          kind: directional
          color: '#fffcf8'
          intensity: 1.55
      - id: rim_light
        rotX: -0.35
        rotY: 2.65
        light:
          kind: directional
          color: '#e8f0ff'
          intensity: 1.20
%s`, objectsYAML.String())

	fsys["device.scene.yaml"] = &fstest.MapFile{Data: []byte(sceneYAML)}

	sc, _, err := kiln.LoadSceneFS(fsys, "device.scene.yaml", kiln.SceneOptions{})
	if err != nil {
		return nil, err
	}
	if sc == nil || sc.Built() == nil {
		return nil, kiln.ErrNotBuilt
	}

	// Swap the real screen image directly onto the screen material's emissive texture
	// to avoid a redundant PNG encode + decode round-trip.
	if hasScreenTex {
		for _, d := range sc.Built().Drawables {
			if d.Object != "screen" {
				continue
			}
			for i := range d.Parts {
				if tex := d.Parts[i].Material.EmissiveTexture; tex != nil {
					tex.Image = screenImg
				}
			}
		}
	}

	return sc, nil
}

// fitScreenImage fits src cleanly into targetAspect without distorting UI
// proportions, and optionally rotates it 90° CCW so a landscape UI reads
// right-side-up when mapped onto a phone/tablet rotated by rotZ = -pi/2.
func fitScreenImage(src *image.RGBA, targetAspect float64, rotateCCW bool) *image.RGBA {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw <= 0 || sh <= 0 {
		return nil
	}
	if targetAspect <= 0 {
		targetAspect = float64(sw) / float64(sh)
	}

	fitted := src
	srcAspect := float64(sw) / float64(sh)
	ratio := srcAspect / targetAspect
	needsFit := ratio < 1.0/(1.0+aspectFitTolerance) || ratio > 1.0+aspectFitTolerance

	if needsFit {
		var canvasW, canvasH int
		if srcAspect > targetAspect {
			canvasW = sw
			canvasH = max(sh, int(math.Round(float64(sw)/targetAspect)))
		} else {
			canvasH = sh
			canvasW = max(sw, int(math.Round(float64(sh)*targetAspect)))
		}
		if canvasW > maxScreenTexDim || canvasH > maxScreenTexDim {
			scale := math.Min(float64(maxScreenTexDim)/float64(canvasW), float64(maxScreenTexDim)/float64(canvasH))
			canvasW = max(1, int(math.Round(float64(canvasW)*scale)))
			canvasH = max(1, int(math.Round(float64(canvasH)*scale)))
			dw := max(1, int(math.Round(float64(sw)*scale)))
			dh := max(1, int(math.Round(float64(sh)*scale)))
			canvas := image.NewRGBA(image.Rect(0, 0, canvasW, canvasH))
			fillRGBA(canvas, letterboxColor(src))
			offX := (canvasW - dw) / 2
			offY := (canvasH - dh) / 2
			blitScaledRGBA(canvas, image.Rect(offX, offY, offX+dw, offY+dh), src)
			fitted = canvas
		} else {
			canvas := image.NewRGBA(image.Rect(0, 0, canvasW, canvasH))
			fillRGBA(canvas, letterboxColor(src))
			offX := (canvasW - sw) / 2
			offY := (canvasH - sh) / 2
			draw.Draw(canvas, image.Rect(offX, offY, offX+sw, offY+sh), src, b.Min, draw.Src)
			fitted = canvas
		}
	} else if sw > maxScreenTexDim || sh > maxScreenTexDim {
		scale := math.Min(float64(maxScreenTexDim)/float64(sw), float64(maxScreenTexDim)/float64(sh))
		dw := max(1, int(math.Round(float64(sw)*scale)))
		dh := max(1, int(math.Round(float64(sh)*scale)))
		scaled := image.NewRGBA(image.Rect(0, 0, dw, dh))
		blitScaledRGBA(scaled, scaled.Bounds(), src)
		fitted = scaled
	}

	if rotateCCW {
		return rotateRGBA90CCW(fitted)
	}
	return fitted
}

// letterboxColor returns a subtle dark OLED backdrop faintly tinted toward
// the screen's edge color so letterboxing blends cleanly into the black glass bezel.
func letterboxColor(src *image.RGBA) color.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return color.RGBA{R: 8, G: 10, B: 14, A: 255}
	}
	var sumR, sumG, sumB, n uint64
	sample := func(x, y int) {
		c := src.RGBAAt(b.Min.X+x, b.Min.Y+y)
		if c.A < 128 {
			return
		}
		sumR += uint64(c.R)
		sumG += uint64(c.G)
		sumB += uint64(c.B)
		n++
	}
	stepX := max(1, w/16)
	for x := 0; x < w; x += stepX {
		sample(x, 0)
		sample(x, h-1)
	}
	stepY := max(1, h/16)
	for y := 0; y < h; y += stepY {
		sample(0, y)
		sample(w-1, y)
	}
	if n == 0 {
		return color.RGBA{R: 8, G: 10, B: 14, A: 255}
	}
	// Blend 92% OLED black (#080a0e) with 8% sampled edge color.
	avgR := float64(sumR) / float64(n)
	avgG := float64(sumG) / float64(n)
	avgB := float64(sumB) / float64(n)
	return color.RGBA{
		R: uint8(math.Round(8*0.92 + avgR*0.08)),
		G: uint8(math.Round(10*0.92 + avgG*0.08)),
		B: uint8(math.Round(14*0.92 + avgB*0.08)),
		A: 255,
	}
}

func fillRGBA(dst *image.RGBA, c color.RGBA) {
	b := dst.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return
	}
	row := dst.Pix[:w*4]
	for x := 0; x < w; x++ {
		i := x * 4
		row[i] = c.R
		row[i+1] = c.G
		row[i+2] = c.B
		row[i+3] = c.A
	}
	for y := 1; y < h; y++ {
		copy(dst.Pix[y*dst.Stride:y*dst.Stride+w*4], row)
	}
}

func blitScaledRGBA(dst *image.RGBA, dr image.Rectangle, src *image.RGBA) {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dw, dh := dr.Dx(), dr.Dy()
	if sw <= 0 || sh <= 0 || dw <= 0 || dh <= 0 {
		return
	}
	for dy := 0; dy < dh; dy++ {
		syF := (float64(dy)+0.5)*float64(sh)/float64(dh) - 0.5
		sy0 := int(math.Floor(syF))
		fy := syF - float64(sy0)
		sy1 := min(sh-1, max(0, sy0+1))
		sy0 = min(sh-1, max(0, sy0))
		row0 := src.Pix[sy0*src.Stride:]
		row1 := src.Pix[sy1*src.Stride:]
		dstRow := dst.Pix[(dr.Min.Y+dy)*dst.Stride:]
		for dx := 0; dx < dw; dx++ {
			sxF := (float64(dx)+0.5)*float64(sw)/float64(dw) - 0.5
			sx0 := int(math.Floor(sxF))
			fx := sxF - float64(sx0)
			sx1 := min(sw-1, max(0, sx0+1))
			sx0 = min(sw-1, max(0, sx0))
			i00, i10 := sx0*4, sx1*4
			di := (dr.Min.X + dx) * 4
			for c := 0; c < 4; c++ {
				top := float64(row0[i00+c])*(1-fx) + float64(row0[i10+c])*fx
				bot := float64(row1[i00+c])*(1-fx) + float64(row1[i10+c])*fx
				dstRow[di+c] = uint8(math.Round(top*(1-fy) + bot*fy))
			}
		}
	}
}

// rotateRGBA90CCW rotates src 90° counter-clockwise so landscape coordinates map
// upright onto a portrait screen mesh rotated by rotZ = -pi/2.
func rotateRGBA90CCW(src *image.RGBA) *image.RGBA {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, sh, sw))
	for py := 0; py < sw; py++ {
		sx := sw - 1 - py
		dstRow := dst.Pix[py*dst.Stride:]
		for px := 0; px < sh; px++ {
			si := px*src.Stride + sx*4
			di := px * 4
			dstRow[di] = src.Pix[si]
			dstRow[di+1] = src.Pix[si+1]
			dstRow[di+2] = src.Pix[si+2]
			dstRow[di+3] = src.Pix[si+3]
		}
	}
	return dst
}

// RenderDeviceShell implements scenraview.DeviceShellRenderer, rendering a high-quality
// transparent PNG-ready image of shell seen from camera.
func (k *Kiln) RenderDeviceShell(ctx context.Context, shell scenraview.DeviceShell, camera flowfile.Camera, width, height int) (*image.RGBA, error) {
	select {
	case k.turn <- struct{}{}:
		defer func() { <-k.turn }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	sc, err := buildDeviceShellScene(shell)
	if err != nil {
		return nil, err
	}
	angle := angleOf(camera)
	img, _, err := modelview.RenderSceneStill(sc, modelview.StillOptions{
		Width:    width,
		Height:   height,
		Angle:    &angle,
		Lighting: modelview.LightingScene,
		Shading:  modelview.ShadingLit,
	})
	if err != nil {
		return nil, err
	}
	return img, nil
}

// ViewDeviceShell implements scenraview.DeviceShellRenderer, presenting shell in an
// interactive orbit/zoom Kiln viewport that stays live on the GPU while open and
// updates its scene in place when the screen texture, finish or form factor changes.
func (k *Kiln) ViewDeviceShell(cx *core.Scope, shell func() scenraview.DeviceShell, look scenraview.DeviceShellLook) core.Node {
	ctrl := modelview.NewController()
	ctrl.SetShading(modelview.ShadingLit)
	ctrl.SetShowSky(false)

	// Keep the GPU surface live while 3D device presentation is open so orbit,
	// pan, wheel/pinch zoom, presets, and spin stay at native GPU frame rate
	// without mount/unmount pipeline recompiles or ReadSurface readback stalls.
	// Idle frames skip rendering in modelview when rev and viewport size are unchanged.
	if cx.Env().SupportsGPU() {
		ctrl.SetLive(true)
		cx.Cleanup(func() {
			ctrl.SetLive(false)
		})
	}

	var (
		hasScene      bool
		lastKind      string
		lastLandscape bool
		activeBounds  kiln.AABB
		hasBounds     bool
		buildGen      atomic.Uint64
	)

	// Rebuild the 3D shell off the UI thread whenever the shell spec
	// (screen image, finish, form factor or orientation) changes.
	cx.Effect(func() {
		sh := shell()
		spec := specForKind(sh.Kind)
		landscape := isLandscapeShell(spec, sh)
		gen := buildGen.Add(1)
		go func() {
			sc, err := buildDeviceShellScene(sh)
			if err != nil {
				cx.Post(func() {
					if cx.Disposed() || buildGen.Load() != gen {
						return
					}
					if look.OnShown != nil {
						look.OnShown(false)
					}
				})
				return
			}
			bounds, okB, _ := sc.Bounds("")
			cx.Post(func() {
				if cx.Disposed() || buildGen.Load() != gen {
					return
				}
				activeBounds = bounds
				hasBounds = okB
				firstScene := !hasScene
				reframe := firstScene || lastKind != sh.Kind || lastLandscape != landscape
				hasScene = true
				lastKind = sh.Kind
				lastLandscape = landscape
				ctrl.SetScene(sc, false)
				if reframe {
					var a modelview.Angle
					if firstScene {
						a = angleOf(core.Untracked(cx, look.Camera))
					} else {
						a = ctrl.Camera().Angle()
					}
					if hasBounds {
						ctrl.SetCamera(modelview.FrameBounds(activeBounds, a))
					} else {
						oc := modelview.DefaultCamera()
						oc.Azimuth, oc.Elevation = a.Azimuth, a.Elevation
						ctrl.SetCamera(oc)
					}
				}
				if look.OnShown != nil {
					look.OnShown(true)
				}
			})
		}()
	})

	// Follow explicit camera preset changes and reset requests from the toolbar.
	cx.Effect(func() {
		cam := look.Camera()
		if look.Reset != nil {
			_ = look.Reset()
		}
		if !hasScene {
			return
		}
		a := angleOf(cam)
		if hasBounds {
			ctrl.SetCamera(modelview.FrameBounds(activeBounds, a))
		} else {
			oc := ctrl.Camera()
			oc.Azimuth, oc.Elevation = a.Azimuth, a.Elevation
			ctrl.SetCamera(oc)
		}
	})

	spinFunc := func() bool {
		return look.Spin != nil && look.Spin() > 0 && cx.Env().SupportsGPU() && !cx.Env().ReduceMotion()
	}

	// Report the stopped orbit angle when turntable spinning pauses so PNG export
	// captures the exact angle on screen.
	var wasSpinning bool
	cx.Effect(func() {
		spinning := spinFunc()
		if wasSpinning && !spinning && hasScene && look.OnCamera != nil {
			a := ctrl.Camera().Angle()
			look.OnCamera(flowfile.Camera{
				Azimuth:   float64(a.Azimuth),
				Elevation: float64(a.Elevation),
			})
		}
		wasSpinning = spinning
	})

	return modelview.Props{
		Controller:   ctrl,
		Interactive:  true,
		AllowPanZoom: true,
		Lighting:     modelview.LightingScene,
		Shading:      modelview.ShadingLit,
		SpinFunc:     spinFunc,
		SpinSpeed:    24,
		OnDragEnd: func(a modelview.Angle) {
			if look.OnCamera == nil {
				return
			}
			look.OnCamera(flowfile.Camera{
				Azimuth:   float64(a.Azimuth),
				Elevation: float64(a.Elevation),
			})
		},
		Class: "absolute inset-0",
	}
}
