package flowfile

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ImageSlice holds the 9-slice insets of an image element in source
// pixels, in CSS shorthand order (top, right, bottom, left).
type ImageSlice struct {
	Top, Right, Bottom, Left float64
}

// String writes s in its shortest canonical form (1, 2 or 4 insets).
func (s ImageSlice) String() string {
	t := formatSliceNumber(s.Top)
	r := formatSliceNumber(s.Right)
	b := formatSliceNumber(s.Bottom)
	l := formatSliceNumber(s.Left)
	switch {
	case s.Top == s.Right && s.Top == s.Bottom && s.Top == s.Left:
		return t
	case s.Top == s.Bottom && s.Right == s.Left:
		return t + " " + r
	default:
		return t + " " + r + " " + b + " " + l
	}
}

func formatSliceNumber(v float64) string {
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

var errImageSlice = errors.New(`slice= takes 1, 2 or 4 non-negative pixel insets, such as slice="8", slice="8 12" or slice="8 12 8 12"`)

// ParseImageSlice reads a slice= attribute: 1 (all sides), 2 (vertical,
// horizontal) or 4 (top, right, bottom, left) non-negative pixel insets.
func ParseImageSlice(s string) (ImageSlice, error) {
	words := strings.Fields(s)
	if len(words) != 1 && len(words) != 2 && len(words) != 4 {
		return ImageSlice{}, errImageSlice
	}
	vals := make([]float64, len(words))
	for i, w := range words {
		v, err := strconv.ParseFloat(w, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return ImageSlice{}, fmt.Errorf("invalid slice inset %q; use non-negative pixel numbers such as slice=\"8\" or slice=\"8 12\"", w)
		}
		if v == 0 {
			v = 0 // normalize -0
		}
		vals[i] = v
	}
	switch len(vals) {
	case 1:
		return ImageSlice{Top: vals[0], Right: vals[0], Bottom: vals[0], Left: vals[0]}, nil
	case 2:
		return ImageSlice{Top: vals[0], Right: vals[1], Bottom: vals[0], Left: vals[1]}, nil
	default:
		return ImageSlice{Top: vals[0], Right: vals[1], Bottom: vals[2], Left: vals[3]}, nil
	}
}

// ParseImageSliceScale reads a slice-scale= attribute: a positive scale
// multiplier applied to the rendered 9-slice border insets (default 1).
func ParseImageSliceScale(s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0, fmt.Errorf("invalid slice-scale %q; use a positive number such as slice-scale=2", s)
	}
	return v, nil
}

// ImageSlice returns the element's 9-slice insets, and false when
// slice= is unset or invalid.
func (el Element) ImageSlice() (ImageSlice, bool) {
	raw, ok := el.Attrs["slice"]
	if !ok {
		return ImageSlice{}, false
	}
	sl, err := ParseImageSlice(raw)
	return sl, err == nil
}

// ImageSliceScale returns the element's 9-slice border scale multiplier,
// defaulting to 1 when slice-scale= is unset.
func (el Element) ImageSliceScale() float64 {
	raw, ok := el.Attrs["slice-scale"]
	if !ok {
		return 1
	}
	v, err := ParseImageSliceScale(raw)
	if err != nil {
		return 1
	}
	return v
}
