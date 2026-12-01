package flowfile

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Color is a color a variable holds: sRGB channels and alpha from 0 to 1,
// the channels past that range while a color is worked out, as a color
// outside sRGB's gamut is until it draws.
type Color struct{ R, G, B, A float64 }

// RGBA is c as 0xRRGGBBAA, its channels clamped to sRGB's gamut, as NSGo
// takes colors.
func (c Color) RGBA() uint32 {
	ch := func(v float64) uint32 { return uint32(math.Round(clamp01(v) * 255)) }
	return ch(c.R)<<24 | ch(c.G)<<16 | ch(c.B)<<8 | ch(c.A)
}

// String is c as a CSS hex color, with its alpha when not opaque.
func (c Color) String() string {
	v := c.RGBA()
	if v&0xff == 0xff {
		return fmt.Sprintf("#%06x", v>>8)
	}
	return fmt.Sprintf("#%08x", v)
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

// colorOf is the color 0xRRGGBBAA.
func colorOf(v uint32) Color {
	return Color{float64(v>>24) / 255, float64(v>>16&0xff) / 255, float64(v>>8&0xff) / 255, float64(v&0xff) / 255}
}

// hexColor reads a CSS hex color of 3, 4, 6 or 8 digits after its #.
func hexColor(s string) (Color, bool) {
	switch len(s) {
	case 3, 4:
		var b strings.Builder
		for _, r := range s {
			b.WriteRune(r)
			b.WriteRune(r)
		}
		s = b.String()
	case 6, 8:
	default:
		return Color{}, false
	}
	if len(s) == 6 {
		s += "ff"
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return Color{}, false
	}
	return colorOf(uint32(v)), true
}

// TailwindShades are the shades of each color of Tailwind's palette, and
// of a variable shades() makes, in order.
var TailwindShades = []string{"50", "100", "200", "300", "400", "500", "600", "700", "800", "900", "950"}

// namedColor is a color a value names by a word: Tailwind's, such as
// amber-500, or white, black or transparent.
func namedColor(name string) (Color, bool) {
	switch name {
	case "white":
		return Color{1, 1, 1, 1}, true
	case "black":
		return Color{0, 0, 0, 1}, true
	case "transparent":
		return Color{}, true
	}
	hue, shade, ok := strings.Cut(name, "-")
	if !ok {
		return Color{}, false
	}
	row, ok := tailwindPalette[hue]
	if !ok {
		return Color{}, false
	}
	for i, s := range TailwindShades {
		if s == shade {
			return colorOf(row[i]), true
		}
	}
	return Color{}, false
}

func toLinear(c float64) float64 {
	if a := math.Abs(c); a <= 0.04045 {
		return c / 12.92
	}
	return math.Copysign(math.Pow((math.Abs(c)+0.055)/1.055, 2.4), c)
}

func fromLinear(c float64) float64 {
	if a := math.Abs(c); a <= 0.0031308 {
		return c * 12.92
	}
	return math.Copysign(1.055*math.Pow(math.Abs(c), 1/2.4)-0.055, c)
}

// oklab is c in Oklab: lightness from 0 to 1 and the a and b axes.
func (c Color) oklab() (l, a, b float64) {
	r, g, bl := toLinear(c.R), toLinear(c.G), toLinear(c.B)
	lm := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*bl)
	mm := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*bl)
	sm := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*bl)
	return 0.2104542553*lm + 0.7936177850*mm - 0.0040720468*sm,
		1.9779984951*lm - 2.4285922050*mm + 0.4505937099*sm,
		0.0259040371*lm + 0.7827717662*mm - 0.8086757660*sm
}

// fromOklab is the color of Oklab l, a, b with alpha.
func fromOklab(l, a, b, alpha float64) Color {
	lm := l + 0.3963377774*a + 0.2158037573*b
	mm := l - 0.1055613458*a - 0.0638541728*b
	sm := l - 0.0894841775*a - 1.2914855480*b
	lm, mm, sm = lm*lm*lm, mm*mm*mm, sm*sm*sm
	return Color{
		fromLinear(4.0767416621*lm - 3.3077115913*mm + 0.2309699292*sm),
		fromLinear(-1.2684380046*lm + 2.6097574011*mm - 0.3413193965*sm),
		fromLinear(-0.0041960863*lm - 0.7034186147*mm + 1.7076147010*sm),
		alpha,
	}
}

// oklch is c in OKLCH: lightness, chroma and hue in degrees.
func (c Color) oklch() (l, ch, h float64) {
	l, a, b := c.oklab()
	ch = math.Hypot(a, b)
	if ch < 1e-6 {
		return l, 0, 0
	}
	h = math.Atan2(b, a) * 180 / math.Pi
	if h < 0 {
		h += 360
	}
	return l, ch, h
}

func fromOklch(l, ch, h, alpha float64) Color {
	rad := h * math.Pi / 180
	return fromOklab(l, ch*math.Cos(rad), ch*math.Sin(rad), alpha)
}

// hsl is c's hue in degrees, saturation and lightness from 0 to 1.
func (c Color) hsl() (h, s, l float64) {
	hi, lo := math.Max(c.R, math.Max(c.G, c.B)), math.Min(c.R, math.Min(c.G, c.B))
	l = (hi + lo) / 2
	d := hi - lo
	if d == 0 {
		return 0, 0, l
	}
	s = d / (1 - math.Abs(2*l-1))
	switch hi {
	case c.R:
		h = math.Mod((c.G-c.B)/d, 6)
	case c.G:
		h = (c.B-c.R)/d + 2
	default:
		h = (c.R-c.G)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h, s, l
}

func fromHSL(h, s, l, alpha float64) Color {
	h = math.Mod(math.Mod(h, 360)+360, 360)
	f := func(n float64) float64 {
		k := math.Mod(n+h/30, 12)
		return l - s*math.Min(l, 1-l)*math.Max(-1, math.Min(k-3, math.Min(9-k, 1)))
	}
	return Color{f(0), f(8), f(4), alpha}
}

// mixColors mixes a and b, the share of b being t, in space, as CSS's
// color-mix does with premultiplied alpha.
func mixColors(space string, a, b Color, t float64) Color {
	lerp := func(x, y float64) float64 { return x + (y-x)*t }
	alpha := lerp(a.A, b.A)
	pre := func(x, y float64) float64 {
		if alpha == 0 {
			return lerp(x, y)
		}
		return lerp(x*a.A, y*b.A) / alpha
	}
	switch space {
	case "srgb-linear":
		return Color{fromLinear(pre(toLinear(a.R), toLinear(b.R))), fromLinear(pre(toLinear(a.G), toLinear(b.G))),
			fromLinear(pre(toLinear(a.B), toLinear(b.B))), alpha}
	case "oklab":
		l1, a1, b1 := a.oklab()
		l2, a2, b2 := b.oklab()
		return fromOklab(pre(l1, l2), pre(a1, a2), pre(b1, b2), alpha)
	case "oklch":
		l1, c1, h1 := a.oklch()
		l2, c2, h2 := b.oklch()
		// An achromatic color takes the other's hue, and hues go the
		// shorter way round.
		if c1 == 0 {
			h1 = h2
		}
		if c2 == 0 {
			h2 = h1
		}
		if h2-h1 > 180 {
			h1 += 360
		} else if h1-h2 > 180 {
			h2 += 360
		}
		return fromOklch(pre(l1, l2), pre(c1, c2), lerp(h1, h2), alpha)
	}
	return Color{pre(a.R, b.R), pre(a.G, b.G), pre(a.B, b.B), alpha}
}

// shadeSteps are the lightness of each of Tailwind's shades in OKLCH,
// and the chroma of each beside its 500's, as its palette's colors have
// them on average, which shades() gives the colors it makes.
var shadeSteps = [11]struct{ l, c float64 }{
	{0.971, 0.06}, {0.936, 0.14}, {0.885, 0.27}, {0.808, 0.48}, {0.707, 0.78}, {0.637, 1},
	{0.577, 1.08}, {0.505, 1.02}, {0.444, 0.84}, {0.396, 0.66}, {0.27, 0.41},
}

// shade is c's shade at index i of TailwindShades, keeping its hue and
// taking its chroma as the 500's.
func shade(c Color, i int) Color {
	_, ch, h := c.oklch()
	return fromOklch(shadeSteps[i].l, ch*shadeSteps[i].c, h, c.A)
}
