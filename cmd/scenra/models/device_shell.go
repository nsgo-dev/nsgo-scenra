package models

import (
	"bytes"
	"context"
	"fmt"
	"image"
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

type shellPalette struct {
	frameColor string
	frameMetal float64
	frameRough float64
	backColor  string
	backMetal  float64
	backRough  float64
	ringColor  string
	islandCol  string
}

func paletteForFinish(finish string) shellPalette {
	switch finish {
	case scenraview.ShellFinishBlack:
		return shellPalette{
			frameColor: "#24272c",
			frameMetal: 0.88,
			frameRough: 0.24,
			backColor:  "#1a1d22",
			backMetal:  0.18,
			backRough:  0.42,
			ringColor:  "#343840",
			islandCol:  "#202329",
		}
	case scenraview.ShellFinishGold:
		return shellPalette{
			frameColor: "#d6c5ad",
			frameMetal: 0.88,
			frameRough: 0.22,
			backColor:  "#e5dac8",
			backMetal:  0.12,
			backRough:  0.40,
			ringColor:  "#cab79c",
			islandCol:  "#dfd3bf",
		}
	case scenraview.ShellFinishBlue:
		return shellPalette{
			frameColor: "#394a61",
			frameMetal: 0.86,
			frameRough: 0.24,
			backColor:  "#2b384b",
			backMetal:  0.16,
			backRough:  0.42,
			ringColor:  "#485b75",
			islandCol:  "#324157",
		}
	default: // silver / natural titanium
		return shellPalette{
			frameColor: "#d4d7dc",
			frameMetal: 0.88,
			frameRough: 0.22,
			backColor:  "#e5e7ec",
			backMetal:  0.12,
			backRough:  0.40,
			ringColor:  "#c2c6ce",
			islandCol:  "#dcdde2",
		}
	}
}

type shellPart struct {
	id       string
	mesh     *meshBuilder
	material string
}

// buildDeviceShellScene constructs a complete in-memory Kiln 3D scene for shell.
func buildDeviceShellScene(shell scenraview.DeviceShell) (*kiln.Scene, error) {
	kind := shell.Kind
	if kind == "" {
		kind = scenraview.DeviceShellPhone
	}
	w, h := shell.ScreenWidth, shell.ScreenHeight
	if w <= 0 || h <= 0 {
		switch kind {
		case scenraview.DeviceShellTablet:
			w, h = 820, 1080
		case scenraview.DeviceShellLaptop, scenraview.DeviceShellMonitor:
			w, h = 1200, 760
		default:
			w, h = 390, 800
		}
	}
	// Clamp extreme aspect ratios so geometry stays physically sensible.
	aspect := math.Min(math.Max(w/h, 0.28), 3.6)

	pal := paletteForFinish(shell.Finish)
	var parts []shellPart
	switch kind {
	case scenraview.DeviceShellTablet:
		parts = buildTabletParts(aspect, shell.ScreenRadius, w, h)
	case scenraview.DeviceShellLaptop:
		parts = buildLaptopParts(aspect)
	case scenraview.DeviceShellMonitor:
		parts = buildMonitorParts(aspect)
	default:
		parts = buildPhoneParts(aspect, shell.ScreenRadius, w, h)
	}

	// Ground the assembled device cleanly at Y=0.
	minY := math.Inf(1)
	for _, p := range parts {
		if p.mesh != nil && len(p.mesh.pos) > 0 {
			if y := p.mesh.minY(); y < minY {
				minY = y
			}
		}
	}
	if !math.IsInf(minY, 1) && minY != 0 {
		for _, p := range parts {
			if p.mesh != nil {
				p.mesh.translate(0, -minY, 0)
			}
		}
	}

	fsys := fstest.MapFS{}
	var objectsYAML bytes.Buffer
	for _, p := range parts {
		if p.mesh == nil || len(p.mesh.idx) == 0 {
			continue
		}
		glbName := p.id + ".glb"
		fsys[glbName] = &fstest.MapFile{Data: p.mesh.encodeGLB()}
		fmt.Fprintf(&objectsYAML, "      - id: %s\n        model: %s\n        material: %s\n", p.id, glbName, p.material)
	}

	// Encode screen texture if present.
	hasScreenTex := false
	if shell.Screen != nil && shell.Screen.Bounds().Dx() > 0 && shell.Screen.Bounds().Dy() > 0 {
		var pngBuf bytes.Buffer
		enc := png.Encoder{CompressionLevel: png.BestSpeed}
		if err := enc.Encode(&pngBuf, shell.Screen); err == nil {
			fsys["screen.png"] = &fstest.MapFile{Data: pngBuf.Bytes()}
			hasScreenTex = true
		}
	}

	// Materials
	fsys["frame.material.yaml"] = &fstest.MapFile{Data: []byte(fmt.Sprintf(`type: material
version: 1
name: Frame
baseColor: '%s'
metallic: %.2f
roughness: %.2f
clearcoat: 0.15
clearcoatRoughness: 0.25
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

	fsys["island.material.yaml"] = &fstest.MapFile{Data: []byte(fmt.Sprintf(`type: material
version: 1
name: CameraIsland
baseColor: '%s'
metallic: 0.10
roughness: 0.10
clearcoat: 0.90
clearcoatRoughness: 0.06
`, pal.islandCol))}

	fsys["ring.material.yaml"] = &fstest.MapFile{Data: []byte(fmt.Sprintf(`type: material
version: 1
name: CameraRing
baseColor: '%s'
metallic: 0.92
roughness: 0.18
`, pal.ringColor))}

	fsys["bezel.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: Bezel
baseColor: '#0c0d10'
metallic: 0.05
roughness: 0.08
clearcoat: 0.95
clearcoatRoughness: 0.04
`)}

	fsys["lens.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: Lens
baseColor: '#0a0f1c'
metallic: 0.20
roughness: 0.04
clearcoat: 1.0
clearcoatRoughness: 0.02
`)}

	fsys["dark_accent.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: DarkAccent
baseColor: '#16181d'
metallic: 0.35
roughness: 0.45
`)}

	fsys["keycap.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: Keycap
baseColor: '#191b20'
metallic: 0.05
roughness: 0.58
`)}

	fsys["trackpad.material.yaml"] = &fstest.MapFile{Data: []byte(fmt.Sprintf(`type: material
version: 1
name: Trackpad
baseColor: '%s'
metallic: 0.55
roughness: 0.28
clearcoat: 0.35
clearcoatRoughness: 0.18
`, pal.backColor))}

	fsys["flash.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: Flash
baseColor: '#f3ebd8'
metallic: 0.10
roughness: 0.15
clearcoat: 0.85
clearcoatRoughness: 0.08
`)}

	if hasScreenTex {
		// Self-luminous OLED display with subtle glossy cover glass clearcoat so
		// UI colors stay crisp and faithful at any viewing angle while still catching
		// delicate studio highlights when tilted.
		fsys["screen.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: Screen
baseColor: '#050608'
metallic: 0.0
roughness: 0.08
clearcoat: 0.45
clearcoatRoughness: 0.06
repeat: false
emissive: '#ffffff'
emissiveMap:
  texture: screen.png
  strength: 1.0
`)}
	} else {
		fsys["screen.material.yaml"] = &fstest.MapFile{Data: []byte(`type: material
version: 1
name: ScreenOff
baseColor: '#111318'
metallic: 0.02
roughness: 0.08
clearcoat: 0.90
clearcoatRoughness: 0.04
`)}
	}

	sceneYAML := fmt.Sprintf(`version: 4
name: DeviceShell
environment:
  ambientColor: '#ffffff'
  ambientIntensity: 0.35
  iblIntensity: 1.0
  tonemapping: neutral
  exposure: 1.0
  sky:
    kind: gradient
    zenith: '#eef2f8'
    horizon: '#ffffff'
    ground: '#c8d0dc'
layers:
  - name: default
    objects:
      - id: key_light
        rotX: -0.55
        rotY: 0.55
        light:
          kind: directional
          color: '#fffbf5'
          intensity: 2.1
      - id: fill_light
        rotX: -0.25
        rotY: -0.85
        light:
          kind: directional
          color: '#dce8ff'
          intensity: 0.85
      - id: rim_light
        rotX: -0.35
        rotY: 2.75
        light:
          kind: directional
          color: '#ffffff'
          intensity: 1.45
%s`, objectsYAML.String())

	fsys["device.scene.yaml"] = &fstest.MapFile{Data: []byte(sceneYAML)}

	sc, _, err := kiln.LoadSceneFS(fsys, "device.scene.yaml", kiln.SceneOptions{})
	if err != nil {
		return nil, err
	}
	if sc == nil || sc.Built() == nil {
		return nil, kiln.ErrNotBuilt
	}
	return sc, nil
}

func screenCornerRadius(sw, sh, ptRadius, ptW, ptH, defaultRatio float64) float64 {
	shortSide := math.Min(sw, sh)
	if ptRadius > 0 && ptW > 0 && ptH > 0 {
		scale := sw / ptW
		r := ptRadius * scale
		return math.Min(r, shortSide*0.24)
	}
	return shortSide * defaultRatio
}

func buildPhoneParts(aspect, ptRadius, ptW, ptH float64) []shellPart {
	var sw, sh float64
	if aspect <= 1 {
		sh = 1.50
		sw = sh * aspect
	} else {
		sw = 1.50
		sh = sw / aspect
	}
	short := math.Min(sw, sh)
	bezel := short * 0.044
	frameLip := short * 0.015
	bw := sw + 2*bezel
	bh := sh + 2*bezel
	bd := short * 0.112
	bevel := bd * 0.28

	screenR := screenCornerRadius(sw, sh, ptRadius, ptW, ptH, 0.112)
	bezelR := screenR + bezel - frameLip
	bodyR := screenR + bezel

	frame := &meshBuilder{}
	frame.addRoundedBox(0, 0, 0, bw, bh, bd, bodyR, bevel, 12, 5)

	// Side buttons (portrait: right=power, left=action+vol; landscape: top/bottom).
	btnDepth := bd * 0.26
	btnProtrude := short * 0.014
	if bh >= bw {
		// Power button on +X right side
		frame.addRoundedBox(bw/2+btnProtrude*0.3, bh*0.10, 0, btnProtrude*1.4, bh*0.125, btnDepth, btnProtrude*0.4, btnDepth*0.25, 4, 2)
		// Action button on -X left side
		frame.addRoundedBox(-bw/2-btnProtrude*0.3, bh*0.255, 0, btnProtrude*1.4, bh*0.044, btnDepth, btnProtrude*0.4, btnDepth*0.25, 4, 2)
		// Volume Up & Down on -X left side
		frame.addRoundedBox(-bw/2-btnProtrude*0.3, bh*0.155, 0, btnProtrude*1.4, bh*0.088, btnDepth, btnProtrude*0.4, btnDepth*0.25, 4, 2)
		frame.addRoundedBox(-bw/2-btnProtrude*0.3, bh*0.045, 0, btnProtrude*1.4, bh*0.088, btnDepth, btnProtrude*0.4, btnDepth*0.25, 4, 2)
	} else {
		// Landscape buttons along top (+Y) edge
		frame.addRoundedBox(bw*0.22, bh/2+btnProtrude*0.3, 0, bw*0.085, btnProtrude*1.4, btnDepth, btnProtrude*0.4, btnDepth*0.25, 4, 2)
		frame.addRoundedBox(bw*0.11, bh/2+btnProtrude*0.3, 0, bw*0.085, btnProtrude*1.4, btnDepth, btnProtrude*0.4, btnDepth*0.25, 4, 2)
	}

	// Front glossy black bezel inset within outer titanium frame rim.
	bezelMesh := &meshBuilder{}
	bezelW := bw - 2*frameLip
	bezelH := bh - 2*frameLip
	bezelThick := bd * 0.08
	bezelMesh.addRoundedBox(0, 0, bd/2-bezelThick*0.42, bezelW, bezelH, bezelThick, bezelR, bezelThick*0.25, 12, 2)

	// Emissive display screen sitting cleanly flush over the front bezel.
	screen := &meshBuilder{}
	screenZ := bd/2 + bezelThick*0.08 + 0.005
	screen.addRoundedScreen(0, 0, screenZ, sw, sh, screenR, 12)

	// Frosted matte back glass inset inside the back frame rim.
	back := &meshBuilder{}
	backThick := bd * 0.07
	back.addRoundedBox(0, 0, -bd/2+backThick*0.44, bezelW, bezelH, backThick, bezelR, backThick*0.25, 12, 2)

	// Rear camera plateau (upper-left when looking at the back, i.e., +X, +Y in world).
	islandSize := short * 0.44
	islandR := islandSize * 0.25
	islandDepth := bd * 0.22
	islandZ := -bd/2 - islandDepth*0.45
	ix := bw/2 - short*0.075 - islandSize/2
	iy := bh/2 - short*0.075 - islandSize/2

	island := &meshBuilder{}
	island.addRoundedBox(ix, iy, islandZ, islandSize, islandSize, islandDepth, islandR, islandDepth*0.28, 10, 3)

	// Three flagship camera lenses arranged in the classic triangle inside the plateau.
	lensOuterR := islandSize * 0.185
	lensInnerR := lensOuterR * 0.70
	ringDepth := bd * 0.16
	ringZ := -bd/2 - islandDepth - ringDepth*0.35
	lensZ := ringZ + ringDepth*0.18
	lenses := [3][2]float64{
		{ix + islandSize*0.24, iy + islandSize*0.24},
		{ix + islandSize*0.24, iy - islandSize*0.24},
		{ix - islandSize*0.22, iy},
	}
	rings := &meshBuilder{}
	lensGlass := &meshBuilder{}
	for _, lp := range lenses {
		rings.addRingZ(lp[0], lp[1], ringZ, lensInnerR, lensOuterR, ringDepth, 24)
		lensGlass.addCylinderZ(lp[0], lp[1], lensZ, lensInnerR*1.02, ringDepth*0.65, 24)
	}

	// Flash & LiDAR circles cleanly clear of the third lens.
	flash := &meshBuilder{}
	flash.addCylinderZ(ix-islandSize*0.22, iy+islandSize*0.31, -bd/2-islandDepth-0.001, islandSize*0.062, 0.004, 18)

	accent := &meshBuilder{}
	// LiDAR sensor
	accent.addCylinderZ(ix-islandSize*0.22, iy-islandSize*0.31, -bd/2-islandDepth-0.001, islandSize*0.062, 0.004, 18)
	// Subtle earpiece slit in the top bezel (completely clear of screen pixels).
	if bh >= bw {
		accent.addRoundedBox(0, sh/2+bezel*0.48, screenZ+0.0005, short*0.18, bezel*0.22, 0.003, bezel*0.10, 0.001, 4, 1)
		// USB-C port recess at bottom edge
		accent.addRoundedBox(0, -bh/2-0.0005, 0, short*0.13, 0.004, bd*0.34, bd*0.14, 0.001, 6, 1)
	}

	return []shellPart{
		{id: "frame", mesh: frame, material: "frame.material.yaml"},
		{id: "bezel", mesh: bezelMesh, material: "bezel.material.yaml"},
		{id: "screen", mesh: screen, material: "screen.material.yaml"},
		{id: "back", mesh: back, material: "back.material.yaml"},
		{id: "island", mesh: island, material: "island.material.yaml"},
		{id: "rings", mesh: rings, material: "ring.material.yaml"},
		{id: "lenses", mesh: lensGlass, material: "lens.material.yaml"},
		{id: "flash", mesh: flash, material: "flash.material.yaml"},
		{id: "accent", mesh: accent, material: "dark_accent.material.yaml"},
	}
}

func buildTabletParts(aspect, ptRadius, ptW, ptH float64) []shellPart {
	var sw, sh float64
	if aspect <= 1 {
		sh = 1.60
		sw = sh * aspect
	} else {
		sw = 1.60
		sh = sw / aspect
	}
	short := math.Min(sw, sh)
	bezel := short * 0.050
	frameLip := short * 0.008
	bw := sw + 2*bezel
	bh := sh + 2*bezel
	bd := short * 0.036
	bevel := bd * 0.24

	screenR := screenCornerRadius(sw, sh, ptRadius, ptW, ptH, 0.034)
	bezelR := screenR + bezel - frameLip
	bodyR := screenR + bezel

	frame := &meshBuilder{}
	frame.addRoundedBox(0, 0, 0, bw, bh, bd, bodyR, bevel, 12, 4)

	// Top power button + right volume buttons
	btnProtrude := short * 0.006
	btnDepth := bd * 0.34
	frame.addRoundedBox(bw/2-bodyR-short*0.05, bh/2+btnProtrude*0.25, 0, short*0.055, btnProtrude*1.2, btnDepth, btnProtrude*0.3, btnDepth*0.2, 4, 2)
	frame.addRoundedBox(bw/2+btnProtrude*0.25, bh/2-bodyR-short*0.07, 0, btnProtrude*1.2, short*0.048, btnDepth, btnProtrude*0.3, btnDepth*0.2, 4, 2)
	frame.addRoundedBox(bw/2+btnProtrude*0.25, bh/2-bodyR-short*0.135, 0, btnProtrude*1.2, short*0.048, btnDepth, btnProtrude*0.3, btnDepth*0.2, 4, 2)

	bezelMesh := &meshBuilder{}
	bezelW := bw - 2*frameLip
	bezelH := bh - 2*frameLip
	bezelThick := bd * 0.14
	bezelMesh.addRoundedBox(0, 0, bd/2-bezelThick*0.42, bezelW, bezelH, bezelThick, bezelR, bezelThick*0.25, 12, 2)

	screen := &meshBuilder{}
	screenZ := bd/2 + bezelThick*0.08 + 0.005
	screen.addRoundedScreen(0, 0, screenZ, sw, sh, screenR, 12)

	back := &meshBuilder{}
	backThick := bd * 0.12
	back.addRoundedBox(0, 0, -bd/2+backThick*0.44, bezelW, bezelH, backThick, bezelR, backThick*0.25, 12, 2)

	// Sleek tablet camera module on upper corner of back.
	islandSize := short * 0.14
	islandDepth := bd * 0.32
	islandZ := -bd/2 - islandDepth*0.45
	ix := bw/2 - short*0.055 - islandSize/2
	iy := bh/2 - short*0.055 - islandSize/2

	island := &meshBuilder{}
	island.addRoundedBox(ix, iy, islandZ, islandSize, islandSize, islandDepth, islandSize*0.24, islandDepth*0.28, 8, 3)

	lensOuterR := islandSize * 0.21
	lensInnerR := lensOuterR * 0.72
	ringDepth := bd * 0.22
	ringZ := -bd/2 - islandDepth - ringDepth*0.35
	rings := &meshBuilder{}
	lensGlass := &meshBuilder{}
	for _, lp := range [2][2]float64{
		{ix + islandSize*0.22, iy + islandSize*0.22},
		{ix + islandSize*0.22, iy - islandSize*0.22},
	} {
		rings.addRingZ(lp[0], lp[1], ringZ, lensInnerR, lensOuterR, ringDepth, 20)
		lensGlass.addCylinderZ(lp[0], lp[1], ringZ+ringDepth*0.18, lensInnerR*1.02, ringDepth*0.65, 20)
	}
	// Subtle front webcam dot centered in top bezel.
	lensGlass.addCylinderZ(0, sh/2+bezel*0.50, screenZ+0.0004, bezel*0.16, 0.002, 16)

	flash := &meshBuilder{}
	flash.addCylinderZ(ix-islandSize*0.22, iy+islandSize*0.22, -bd/2-islandDepth-0.001, islandSize*0.09, 0.004, 16)

	return []shellPart{
		{id: "frame", mesh: frame, material: "frame.material.yaml"},
		{id: "bezel", mesh: bezelMesh, material: "bezel.material.yaml"},
		{id: "screen", mesh: screen, material: "screen.material.yaml"},
		{id: "back", mesh: back, material: "back.material.yaml"},
		{id: "island", mesh: island, material: "island.material.yaml"},
		{id: "rings", mesh: rings, material: "ring.material.yaml"},
		{id: "lenses", mesh: lensGlass, material: "lens.material.yaml"},
		{id: "flash", mesh: flash, material: "flash.material.yaml"},
	}
}

func buildLaptopParts(aspect float64) []shellPart {
	sw := 1.60
	sh := sw / aspect
	if sh > 1.35 {
		sh = 1.35
		sw = sh * aspect
	}
	bezelSide := sw * 0.024
	bezelTop := sw * 0.032
	bezelBot := sw * 0.044

	lidW := sw + 2*bezelSide
	lidH := sh + bezelTop + bezelBot
	lidD := sw * 0.017
	lidR := sw * 0.028
	frameLip := sw * 0.005

	baseH := sw * 0.034
	baseDepth := math.Max(lidH*0.92, sw*0.64)
	hingeY := baseH + lidD*0.35
	hingeZ := -baseDepth/2 + lidD*1.15
	lidTiltRad := -14.0 * math.Pi / 180.0 // lean back 104° from horizontal base

	// Build display lid vertically above the hinge, then tilt it back smoothly.
	lidFrame := &meshBuilder{}
	lidCenterY := hingeY + lidH/2
	lidFrame.addRoundedBox(0, lidCenterY, hingeZ, lidW, lidH, lidD, lidR, lidD*0.32, 10, 4)

	lidBezel := &meshBuilder{}
	bezelThick := lidD * 0.20
	lidBezel.addRoundedBox(0, lidCenterY, hingeZ+lidD/2-bezelThick*0.42, lidW-2*frameLip, lidH-2*frameLip, bezelThick, lidR-frameLip, bezelThick*0.25, 10, 2)

	screenY := hingeY + bezelBot + sh/2
	screenZ := hingeZ + lidD/2 + bezelThick*0.08 + 0.0055
	screen := &meshBuilder{}
	screen.addRoundedScreen(0, screenY, screenZ, sw, sh, sw*0.012, 8)

	webcam := &meshBuilder{}
	webcam.addCylinderZ(0, hingeY+bezelBot+sh+bezelTop*0.50, screenZ+0.0004, bezelTop*0.18, 0.002, 16)

	for _, mb := range []*meshBuilder{lidFrame, lidBezel, screen, webcam} {
		mb.rotateX(hingeY, hingeZ, lidTiltRad)
	}

	// Unibody aluminum base deck (laid flat along XZ; we build in XY then rotateX(-90°)).
	baseDeck := &meshBuilder{}
	baseDeck.addRoundedBox(0, 0, 0, lidW, baseDepth, baseH, lidR, baseH*0.26, 10, 4)
	baseDeck.rotateX(0, 0, -math.Pi/2)
	baseDeck.translate(0, baseH/2, 0)

	// Merge lid and base aluminum frame into one mesh.
	frame := &meshBuilder{}
	appendMesh(frame, lidFrame)
	appendMesh(frame, baseDeck)

	// Dark clutch hinge barrel + subtle front thumb notch + recessed keyboard well + rubber feet.
	accent := &meshBuilder{}
	accent.addCylinderX(0, hingeY-lidD*0.15, hingeZ+lidD*0.12, lidD*0.62, lidW*0.72, 16)

	// Keyboard well (recessed plate flush with top of base deck)
	kbW := lidW * 0.78
	kbD := baseDepth * 0.42
	kbZ := -baseDepth * 0.14
	accent.addBox(0, baseH-0.001, kbZ, kbW, 0.004, kbD)

	// Front center thumb notch accent (subtle machined metal recess)
	notch := &meshBuilder{}
	notch.addBox(0, baseH-baseH*0.20, baseDepth/2-0.001, lidW*0.12, baseH*0.22, 0.005)

	// Four low-profile dark rubber feet under the base
	footR := sw * 0.022
	footH := sw * 0.007
	fx := lidW/2 - lidW*0.09
	fz := baseDepth/2 - baseDepth*0.11
	for _, sx := range []float64{-1, 1} {
		for _, sz := range []float64{-1, 1} {
			accent.addCylinderY(sx*fx, -footH/2+0.001, sz*fz, footR, footH, 16)
		}
	}

	// Individual matte-black sculpted keycaps in 6 realistic rows.
	keys := &meshBuilder{}
	rows := []struct {
		cols  int
		hFrac float64
		space bool
	}{
		{14, 0.65, false}, // function row
		{14, 1.0, false},
		{14, 1.0, false},
		{13, 1.0, false},
		{12, 1.0, false},
		{10, 1.05, true}, // bottom row with wide spacebar
	}
	var totalHFrac float64
	for _, r := range rows {
		totalHFrac += r.hFrac
	}
	padX, padZ := kbW*0.018, kbD*0.032
	gapX, gapZ := kbW*0.0075, kbD*0.022
	availW := kbW - 2*padX
	availD := kbD - 2*padZ - gapZ*float64(len(rows)-1)
	curZ := kbZ - kbD/2 + padZ
	keyH := sw * 0.0045
	keyY := baseH + keyH*0.45
	for _, r := range rows {
		rowD := availD * (r.hFrac / totalHFrac)
		zc := curZ + rowD/2
		if r.space {
			// Left modifiers (3), Spacebar (wide), Right modifiers + arrows (4)
			weights := []float64{1.0, 1.0, 1.25, 5.2, 1.25, 1.0, 1.0, 1.0}
			var sumW float64
			for _, wt := range weights {
				sumW += wt
			}
			innerW := availW - gapX*float64(len(weights)-1)
			curX := -kbW/2 + padX
			for _, wt := range weights {
				kw := innerW * (wt / sumW)
				keys.addBox(curX+kw/2, keyY, zc, kw, keyH, rowD)
				curX += kw + gapX
			}
		} else {
			kw := (availW - gapX*float64(r.cols-1)) / float64(r.cols)
			curX := -kbW/2 + padX
			for c := 0; c < r.cols; c++ {
				keys.addBox(curX+kw/2, keyY, zc, kw, keyH, rowD)
				curX += kw + gapX
			}
		}
		curZ += rowD + gapZ
	}

	// Precision Force Touch glass trackpad centered below keyboard.
	trackpad := &meshBuilder{}
	tpW := lidW * 0.36
	tpD := baseDepth * 0.31
	tpZ := baseDepth * 0.27
	trackpad.addBox(0, baseH+0.0005, tpZ, tpW, 0.002, tpD)

	return []shellPart{
		{id: "frame", mesh: frame, material: "frame.material.yaml"},
		{id: "bezel", mesh: lidBezel, material: "bezel.material.yaml"},
		{id: "screen", mesh: screen, material: "screen.material.yaml"},
		{id: "webcam", mesh: webcam, material: "lens.material.yaml"},
		{id: "accent", mesh: accent, material: "dark_accent.material.yaml"},
		{id: "notch", mesh: notch, material: "ring.material.yaml"},
		{id: "keys", mesh: keys, material: "keycap.material.yaml"},
		{id: "trackpad", mesh: trackpad, material: "trackpad.material.yaml"},
	}
}

func buildMonitorParts(aspect float64) []shellPart {
	sw := 1.60
	sh := sw / aspect
	if sh > 1.35 {
		sh = 1.35
		sw = sh * aspect
	}
	bezel := sw * 0.026
	frameLip := sw * 0.006
	bw := sw + 2*bezel
	bh := sh + 2*bezel
	bd := sw * 0.042
	bodyR := sw * 0.018

	standHeight := sh * 0.32
	baseThick := sw * 0.014
	baseW := sw * 0.32
	baseD := sw * 0.24
	screenCenterY := standHeight + bh/2

	// Aluminum display enclosure + precision stand neck & base plate.
	frame := &meshBuilder{}
	frame.addRoundedBox(0, screenCenterY, 0, bw, bh, bd, bodyR, bd*0.18, 8, 3)

	// Neck arm angled slightly back from rear center down to the base plate.
	neckW := sw * 0.145
	neckD := sw * 0.016
	neckH := standHeight + bh*0.26
	neck := &meshBuilder{}
	neck.addRoundedBox(0, neckH/2, 0, neckW, neckH, neckD, sw*0.006, neckD*0.22, 4, 2)
	neck.rotateX(0, 0, -10.0*math.Pi/180.0)
	neck.translate(0, baseThick*0.7, -bd/2-sw*0.06)
	appendMesh(frame, neck)

	// Rear hinge arm joining display back to neck
	frame.addRoundedBox(0, screenCenterY-bh*0.04, -bd/2-sw*0.032, neckW*0.92, sw*0.055, sw*0.075, sw*0.008, sw*0.006, 4, 2)

	// Flat anodized aluminum base plate
	basePlate := &meshBuilder{}
	basePlate.addRoundedBox(0, 0, 0, baseW, baseD, baseThick, sw*0.014, baseThick*0.25, 8, 3)
	basePlate.rotateX(0, 0, -math.Pi/2)
	basePlate.translate(0, baseThick/2, -bd/2-sw*0.02)
	appendMesh(frame, basePlate)

	bezelMesh := &meshBuilder{}
	bezelThick := bd * 0.16
	bezelMesh.addRoundedBox(0, screenCenterY, bd/2-bezelThick*0.42, bw-2*frameLip, bh-2*frameLip, bezelThick, bodyR-frameLip, bezelThick*0.25, 8, 2)

	screen := &meshBuilder{}
	screenZ := bd/2 + bezelThick*0.08 + 0.0055
	screen.addRoundedScreen(0, screenCenterY, screenZ, sw, sh, sw*0.006, 6)

	webcam := &meshBuilder{}
	webcam.addCylinderZ(0, screenCenterY+sh/2+bezel*0.50, screenZ+0.0004, bezel*0.16, 0.002, 16)

	return []shellPart{
		{id: "frame", mesh: frame, material: "frame.material.yaml"},
		{id: "bezel", mesh: bezelMesh, material: "bezel.material.yaml"},
		{id: "screen", mesh: screen, material: "screen.material.yaml"},
		{id: "webcam", mesh: webcam, material: "lens.material.yaml"},
	}
}

func appendMesh(dst, src *meshBuilder) {
	if src == nil || len(src.idx) == 0 {
		return
	}
	base := dst.vertexCount()
	dst.pos = append(dst.pos, src.pos...)
	dst.nrm = append(dst.nrm, src.nrm...)
	dst.uv = append(dst.uv, src.uv...)
	for _, idx := range src.idx {
		dst.idx = append(dst.idx, idx+base)
	}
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
// interactive orbit/zoom Kiln viewport that updates its scene in place when the
// screen texture, finish or form factor changes without remounting the GPU view.
func (k *Kiln) ViewDeviceShell(cx *core.Scope, shell func() scenraview.DeviceShell, look scenraview.DeviceShellLook) core.Node {
	ctrl := modelview.NewController()
	ctrl.SetShading(modelview.ShadingLit)
	ctrl.SetShowSky(false)

	var (
		hasScene      bool
		lastKind      string
		activeBounds  kiln.AABB
		hasBounds     bool
		buildGen      atomic.Uint64
		suppressAngle bool
	)

	// Rebuild the procedural 3D shell off the UI thread whenever the shell spec
	// (screen image, finish, form factor or dimensions) changes.
	cx.Effect(func() {
		sh := shell()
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
				reframe := !hasScene || lastKind != sh.Kind
				hasScene = true
				lastKind = sh.Kind
				ctrl.SetScene(sc, false)
				if reframe {
					a := angleOf(core.Untracked(cx, look.Camera))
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

	// Follow camera preset changes and reset requests from the toolbar.
	cx.Effect(func() {
		cam := look.Camera()
		reset := 0
		if look.Reset != nil {
			reset = look.Reset()
		}
		_ = reset
		if suppressAngle {
			suppressAngle = false
			return
		}
		if !hasScene {
			return
		}
		a := angleOf(cam)
		if hasBounds {
			oc := modelview.FrameBounds(activeBounds, a)
			ctrl.SetCamera(oc)
		} else {
			oc := ctrl.Camera()
			oc.Azimuth, oc.Elevation = a.Azimuth, a.Elevation
			ctrl.SetCamera(oc)
		}
	})

	spinFunc := func() bool {
		return look.Spin != nil && look.Spin() > 0 && cx.Env().SupportsGPU() && !cx.Env().ReduceMotion()
	}

	return modelview.Props{
		Controller:   ctrl,
		Interactive:  true,
		AllowPanZoom: true,
		Lighting:     modelview.LightingScene,
		Shading:      modelview.ShadingLit,
		SpinFunc:     spinFunc,
		SpinSpeed:    24,
		OnCameraChange: func(oc modelview.OrbitCamera) {
			if look.OnCamera == nil {
				return
			}
			suppressAngle = true
			look.OnCamera(flowfile.Camera{
				Azimuth:   float64(oc.Azimuth),
				Elevation: float64(oc.Elevation),
			})
		},
		Class: "absolute inset-0",
	}
}
