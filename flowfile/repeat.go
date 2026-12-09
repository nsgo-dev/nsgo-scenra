package flowfile

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Image repeat modes repeat= takes, controlling how raster images tile
// across their element bounds.
const (
	ImageRepeatBoth = "both"
	ImageRepeatX    = "x"
	ImageRepeatY    = "y"
)

// ImageRepeats are the values repeat= takes on an image element.
var ImageRepeats = []string{ImageRepeatBoth, ImageRepeatX, ImageRepeatY}

// ParseImageRepeat validates a repeat= attribute value.
func ParseImageRepeat(s string) (string, error) {
	if !slices.Contains(ImageRepeats, s) {
		return "", fmt.Errorf("unknown repeat %q; use %s", s, strings.Join(ImageRepeats, ", "))
	}
	return s, nil
}

// ParseImageTileScale reads a tile-scale= attribute: a positive scale
// multiplier applied to tiled images (default 1).
func ParseImageTileScale(s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0, fmt.Errorf("invalid tile-scale %q; use a positive number such as tile-scale=2", s)
	}
	return v, nil
}

// ImageRepeat returns the element's image repeat mode, and false when
// repeat= is unset or invalid.
func (el Element) ImageRepeat() (string, bool) {
	raw, ok := el.Attrs["repeat"]
	if !ok {
		return "", false
	}
	r, err := ParseImageRepeat(raw)
	return r, err == nil
}

// ImageTileScale returns the element's tile scale multiplier, defaulting
// to 1 when tile-scale= is unset.
func (el Element) ImageTileScale() float64 {
	raw, ok := el.Attrs["tile-scale"]
	if !ok {
		return 1
	}
	v, err := ParseImageTileScale(raw)
	if err != nil {
		return 1
	}
	return v
}
