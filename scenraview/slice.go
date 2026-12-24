package scenraview

import (
	_ "image/jpeg"
	_ "image/png"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

// imageSize returns the cached pixel dimensions of pic, loading from disk on
// first use for lazy image assets.
func imageSize(pic flowproject.Asset) (int, int) {
	return pic.Dimensions()
}

// sliceRegion is one DrawImageFrom call in a 9-slice draw: source
// rectangle (in image pixels) and destination rectangle (in points).
type sliceRegion struct {
	sx, sy, sw, sh float32
	dx, dy, dw, dh float32
}

// nineSliceRegions computes up to 9 source/destination rectangle pairs
// for drawing a srcW×srcH image into a dstW×dstH box with insets sl and
// border scale multiplier scale. Source insets exceeding the source
// image and scaled destination insets exceeding the destination box are
// clamped proportionally so corners never overlap.
func nineSliceRegions(srcW, srcH int, sl flowfile.ImageSlice, scale float64, dstW, dstH float64) []sliceRegion {
	if srcW <= 0 || srcH <= 0 || dstW <= 0 || dstH <= 0 {
		return nil
	}
	if scale <= 0 {
		scale = 1
	}
	sw, sh := float64(srcW), float64(srcH)

	sLeft, sRight := max(0.0, sl.Left), max(0.0, sl.Right)
	sTop, sBottom := max(0.0, sl.Top), max(0.0, sl.Bottom)
	if sum := sLeft + sRight; sum > sw {
		k := sw / sum
		sLeft *= k
		sRight *= k
	}
	if sum := sTop + sBottom; sum > sh {
		k := sh / sum
		sTop *= k
		sBottom *= k
	}

	dLeft, dRight := sLeft*scale, sRight*scale
	dTop, dBottom := sTop*scale, sBottom*scale
	if sum := dLeft + dRight; sum > dstW {
		k := dstW / sum
		dLeft *= k
		dRight *= k
	}
	if sum := dTop + dBottom; sum > dstH {
		k := dstH / sum
		dTop *= k
		dBottom *= k
	}

	sx := [4]float32{0, float32(sLeft), float32(sw - sRight), float32(sw)}
	sy := [4]float32{0, float32(sTop), float32(sh - sBottom), float32(sh)}
	dx := [4]float32{0, float32(dLeft), float32(dstW - dRight), float32(dstW)}
	dy := [4]float32{0, float32(dTop), float32(dstH - dBottom), float32(dstH)}

	regions := make([]sliceRegion, 0, 9)
	for row := 0; row < 3; row++ {
		rsh := sy[row+1] - sy[row]
		rdh := dy[row+1] - dy[row]
		if rsh <= 0 || rdh <= 0 {
			continue
		}
		for col := 0; col < 3; col++ {
			rsw := sx[col+1] - sx[col]
			rdw := dx[col+1] - dx[col]
			if rsw <= 0 || rdw <= 0 {
				continue
			}
			regions = append(regions, sliceRegion{
				sx: sx[col], sy: sy[row], sw: rsw, sh: rsh,
				dx: dx[col], dy: dy[row], dw: rdw, dh: rdh,
			})
		}
	}
	return regions
}

// drawNineSlice records the 9-slice DrawImageFrom operations on d.
func drawNineSlice(d *core.Drawing, source core.ImageSource, srcW, srcH int, sl flowfile.ImageSlice, scale float64, size core.Size) {
	for _, r := range nineSliceRegions(srcW, srcH, sl, scale, float64(size.Width), float64(size.Height)) {
		d.DrawImageFrom(source, r.sx, r.sy, r.sw, r.sh, r.dx, r.dy, r.dw, r.dh)
	}
}
