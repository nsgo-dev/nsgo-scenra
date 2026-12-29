package scenraview

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

func encodeTestPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	// Fill with semi-transparent pixels to exercise alpha-bearing PNGs.
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 120, G: 180, B: 240, A: 128})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestNineSliceRegionsAndClamping(t *testing.T) {
	// Standard 9-slice: 32x32 image, slice=8, scale=1, dst=100x60 -> 9 regions.
	regs := nineSliceRegions(32, 32, flowfile.ImageSlice{Top: 8, Right: 8, Bottom: 8, Left: 8}, 1, 100, 60)
	if len(regs) != 9 {
		t.Fatalf("len(regs) = %d, want 9", len(regs))
	}
	// Top-left corner: src (0,0,8,8) -> dst (0,0,8,8).
	if regs[0] != (sliceRegion{0, 0, 8, 8, 0, 0, 8, 8}) {
		t.Fatalf("top-left = %+v", regs[0])
	}
	// Center: src (8,8,16,16) -> dst (8,8,84,44).
	if regs[4] != (sliceRegion{8, 8, 16, 16, 8, 8, 84, 44}) {
		t.Fatalf("center = %+v", regs[4])
	}
	// Bottom-right corner: src (24,24,8,8) -> dst (92,52,8,8).
	if regs[8] != (sliceRegion{24, 24, 8, 8, 92, 52, 8, 8}) {
		t.Fatalf("bottom-right = %+v", regs[8])
	}

	// slice-scale=2 doubles destination border thickness while keeping source insets unchanged.
	scaled := nineSliceRegions(32, 32, flowfile.ImageSlice{Top: 8, Right: 8, Bottom: 8, Left: 8}, 2, 100, 60)
	if len(scaled) != 9 {
		t.Fatalf("len(scaled) = %d, want 9", len(scaled))
	}
	if scaled[0] != (sliceRegion{0, 0, 8, 8, 0, 0, 16, 16}) {
		t.Fatalf("scaled top-left = %+v", scaled[0])
	}
	if scaled[4] != (sliceRegion{8, 8, 16, 16, 16, 16, 68, 28}) {
		t.Fatalf("scaled center = %+v", scaled[4])
	}
	if scaled[8] != (sliceRegion{24, 24, 8, 8, 84, 44, 16, 16}) {
		t.Fatalf("scaled bottom-right = %+v", scaled[8])
	}

	// Destination smaller than combined insets clamps corners proportionally and drops center.
	// dLeft=8, dRight=24 (sum 32) into dstW=16 -> clamped to dLeft=4, dRight=12.
	// dTop=16, dBottom=16 (sum 32) into dstH=16 -> clamped to dTop=8, dBottom=8.
	clamped := nineSliceRegions(32, 32, flowfile.ImageSlice{Top: 8, Right: 12, Bottom: 8, Left: 4}, 2, 16, 16)
	if len(clamped) != 4 {
		t.Fatalf("len(clamped) = %d, want 4", len(clamped))
	}
	if clamped[0] != (sliceRegion{0, 0, 4, 8, 0, 0, 4, 8}) {
		t.Fatalf("clamped top-left = %+v", clamped[0])
	}
	if clamped[1] != (sliceRegion{20, 0, 12, 8, 4, 0, 12, 8}) {
		t.Fatalf("clamped top-right = %+v", clamped[1])
	}
	if clamped[2] != (sliceRegion{0, 24, 4, 8, 0, 8, 4, 8}) {
		t.Fatalf("clamped bottom-left = %+v", clamped[2])
	}
	if clamped[3] != (sliceRegion{20, 24, 12, 8, 4, 8, 12, 8}) {
		t.Fatalf("clamped bottom-right = %+v", clamped[3])
	}

	// Source insets exceeding source dimensions clamp proportionally.
	srcClamped := nineSliceRegions(20, 20, flowfile.ImageSlice{Top: 15, Right: 15, Bottom: 15, Left: 15}, 1, 80, 80)
	if len(srcClamped) != 4 {
		t.Fatalf("len(srcClamped) = %d, want 4", len(srcClamped))
	}
	if srcClamped[0] != (sliceRegion{0, 0, 10, 10, 0, 0, 10, 10}) {
		t.Fatalf("srcClamped top-left = %+v", srcClamped[0])
	}

	// Horizontal-only slicing (slice="0 8") draws 3 regions.
	horiz := nineSliceRegions(32, 16, flowfile.ImageSlice{Top: 0, Right: 8, Bottom: 0, Left: 8}, 1, 100, 16)
	if len(horiz) != 3 {
		t.Fatalf("len(horiz) = %d, want 3", len(horiz))
	}

	// Zero insets (slice="0") draws 1 stretched region.
	zero := nineSliceRegions(32, 16, flowfile.ImageSlice{}, 1, 100, 50)
	if len(zero) != 1 || zero[0] != (sliceRegion{0, 0, 32, 16, 0, 0, 100, 50}) {
		t.Fatalf("zero slice = %+v", zero)
	}

	// Zero destination size draws nothing.
	if got := nineSliceRegions(32, 32, flowfile.ImageSlice{Top: 8, Right: 8, Bottom: 8, Left: 8}, 1, 0, 50); len(got) != 0 {
		t.Fatalf("zero dstW = %+v, want empty", got)
	}
}

func TestNineSliceElementBodyAndCanvasDrawing(t *testing.T) {
	pngData := encodeTestPNG(t, 32, 32)
	sel := selection{
		assets: flowproject.Assets{
			"assets/plate.png": {Data: pngData},
		},
	}

	el := flowfile.Element{
		Kind: "image",
		Text: "Panel",
		Attrs: map[string]string{
			"src":         "assets/plate.png",
			"rendering":   flowfile.ImageRenderingPixelated,
			"slice":       "8",
			"slice-scale": "2",
			"class":       "w-64 h-32",
		},
	}
	node := elementBody(nil, el, []int{0}, sel)
	canvas, ok := node.(core.Canvas)
	if !ok {
		t.Fatalf("elementBody(9-slice) = %T, want core.Canvas", node)
	}
	if canvas.Label != "Panel" {
		t.Fatalf("canvas.Label = %q, want Panel", canvas.Label)
	}
	if canvas.TestID != "element-0" {
		t.Fatalf("canvas.TestID = %q, want element-0", canvas.TestID)
	}
	if !strings.Contains(canvas.Class, "w-64 h-32") {
		t.Fatalf("canvas.Class = %q, want w-64 h-32", canvas.Class)
	}
	if canvas.OnPress == nil || canvas.OnLayout == nil {
		t.Fatal("canvas missing OnPress or OnLayout")
	}

	d := core.NewDrawing(nil)
	canvas.Draw(d, core.Size{Width: 100, Height: 60})
	// Expect 9 DrawImageFrom ops, all with nearest-neighbor sampling.
	if len(d.Ops) != 9 {
		t.Fatalf("len(d.Ops) = %d, want 9", len(d.Ops))
	}
	for i, op := range d.Ops {
		if op.Sampling() != core.ImageSamplingNearest {
			t.Fatalf("op[%d].Sampling = %v, want ImageSamplingNearest", i, op.Sampling())
		}
	}
	// Last DrawImageFrom op is bottom-right corner at (84, 44, 16, 16).
	last := d.Ops[8]
	if last.X1 != 24 || last.Y1 != 24 || last.X2 != 8 || last.Y2 != 8 ||
		last.X != 84 || last.Y != 44 || last.W != 16 || last.H != 16 {
		t.Fatalf("bottom-right DrawImageFrom = %+v", last)
	}

	// Smooth rendering sets ImageSamplingSmooth on all 9 ops.
	smoothEl := flowfile.Element{
		Kind:  "image",
		Text:  "Smooth panel",
		Attrs: map[string]string{"src": "assets/plate.png", "slice": "8"},
	}
	smoothCanvas, ok := elementBody(nil, smoothEl, []int{1}, sel).(core.Canvas)
	if !ok {
		t.Fatal("smooth 9-slice did not return core.Canvas")
	}
	dSmooth := core.NewDrawing(nil)
	smoothCanvas.Draw(dSmooth, core.Size{Width: 80, Height: 40})
	if len(dSmooth.Ops) != 9 || dSmooth.Ops[0].Sampling() != core.ImageSamplingSmooth {
		t.Fatalf("smooth drawing ops = %d, sampling = %v", len(dSmooth.Ops), dSmooth.Ops[0].Sampling())
	}

	// Wireframe mode draws wireImage (no image ops), not the 9-slice bitmap.
	wireSel := sel
	wireSel.wireframe = true
	wireSel.tone = wireComponent
	wireCanvas, ok := elementBody(nil, el, []int{0}, wireSel).(core.Canvas)
	if !ok {
		t.Fatalf("wireframe 9-slice did not return core.Canvas")
	}
	dWire := core.NewDrawing(nil)
	wireCanvas.Draw(dWire, core.Size{Width: 100, Height: 60})
	if len(dWire.Images) != 0 {
		t.Fatalf("wireframe 9-slice drew %d images, want 0", len(dWire.Images))
	}

	// Component use override <name>.slice and <name>.slice-scale reaches core.Canvas.
	part := flowfile.Part{
		UI: []flowfile.Element{
			{Kind: "image", Text: "Frame", Attrs: map[string]string{"name": "bg", "src": "assets/plate.png"}},
		},
	}
	useEl := flowfile.Element{
		Kind: "use",
		Text: "panel",
		Attrs: map[string]string{
			"bg.slice":       "4 8",
			"bg.slice-scale": "2",
		},
	}
	drawn := flowfile.Instance(useEl, part)
	overridden, ok := elementBody(nil, drawn[0], []int{2}, sel).(core.Canvas)
	if !ok {
		t.Fatal("overridden 9-slice did not return core.Canvas")
	}
	dOver := core.NewDrawing(nil)
	overridden.Draw(dOver, core.Size{Width: 100, Height: 60})
	// Top-left corner: src (0,0,8,4) -> dst (0,0,16,8).
	tl := dOver.Ops[0]
	if tl.X1 != 0 || tl.Y1 != 0 || tl.X2 != 8 || tl.Y2 != 4 ||
		tl.X != 0 || tl.Y != 0 || tl.W != 16 || tl.H != 8 {
		t.Fatalf("overridden top-left DrawImageFrom = %+v", tl)
	}
}
