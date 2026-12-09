package flowfile

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Mask kinds mask= takes on box and image elements: none to clear a
// mask, bottom/top/left/right for linear progress clipping by
// percentage, and sweep-cw/sweep-ccw for clockwise or counter-clockwise
// radial clock-sweep overlays by percentage or degrees.
const (
	MaskNone     = "none"
	MaskBottom   = "bottom"
	MaskTop      = "top"
	MaskLeft     = "left"
	MaskRight    = "right"
	MaskSweepCW  = "sweep-cw"
	MaskSweepCCW = "sweep-ccw"
)

// MaskKinds are the mask kinds mask= takes on box and image elements.
var MaskKinds = []string{
	MaskNone,
	MaskBottom,
	MaskTop,
	MaskLeft,
	MaskRight,
	MaskSweepCW,
	MaskSweepCCW,
}

// Mask is an element's progress clip or radial sweep mask.
//
// Kind is one of MaskKinds. For linear masks (MaskBottom, MaskTop,
// MaskLeft, MaskRight), Percent is the visible portion from 0 to 100.
// For radial sweep masks (MaskSweepCW, MaskSweepCCW), Percent is the
// visible fraction of a full turn from 0 to 100; Angle holds the sweep
// angle in degrees (0 to 360), AngleUnit records whether the amount was
// written in degrees, and From is the starting angle in degrees
// clockwise from 12 o'clock (0 to 360, normalized so 360 is 0).
type Mask struct {
	Kind      string
	Percent   float64
	Angle     float64
	AngleUnit bool
	From      float64
}

// String writes m as a canonical mask= attribute value.
func (m Mask) String() string {
	switch m.Kind {
	case MaskNone:
		return MaskNone
	case MaskBottom, MaskTop, MaskLeft, MaskRight:
		return m.Kind + " " + formatMaskNumber(m.Percent) + "%"
	case MaskSweepCW, MaskSweepCCW:
		amount := formatMaskNumber(m.Percent) + "%"
		if m.AngleUnit {
			amount = formatMaskNumber(m.Angle) + "deg"
		}
		if m.From != 0 {
			return m.Kind + " " + amount + " from " + formatMaskNumber(m.From) + "deg"
		}
		return m.Kind + " " + amount
	}
	return ""
}

var errMask = errors.New(`mask= takes none, bottom/top/left/right <0-100>%, or sweep-cw/sweep-ccw <0-100>%|<0-360>deg [from <0-360>deg], such as mask="bottom 65%" or mask="sweep-cw 35%"`)

// ParseMask validates and parses a mask= attribute value.
func ParseMask(s string) (Mask, error) {
	words := strings.Fields(s)
	if len(words) == 0 {
		return Mask{}, errMask
	}
	kind := words[0]
	if !slices.Contains(MaskKinds, kind) {
		return Mask{}, fmt.Errorf("unknown mask %q; use %s", kind, strings.Join(MaskKinds, ", "))
	}
	switch kind {
	case MaskNone:
		if len(words) != 1 {
			return Mask{}, fmt.Errorf("mask=%q takes no arguments after %s", s, MaskNone)
		}
		return Mask{Kind: MaskNone}, nil
	case MaskBottom, MaskTop, MaskLeft, MaskRight:
		if len(words) != 2 {
			return Mask{}, fmt.Errorf("mask=%q needs a percentage from 0%% to 100%%, such as %s 65%%", s, kind)
		}
		pct, err := parseMaskPercent(words[1])
		if err != nil {
			return Mask{}, fmt.Errorf("mask=%q: %w", s, err)
		}
		return Mask{Kind: kind, Percent: pct}, nil
	case MaskSweepCW, MaskSweepCCW:
		if len(words) != 2 && len(words) != 4 {
			return Mask{}, fmt.Errorf("mask=%q needs a percentage (0%% to 100%%) or angle (0deg to 360deg), with optional from <0-360>deg, such as %s 35%%", s, kind)
		}
		m := Mask{Kind: kind}
		switch {
		case strings.HasSuffix(words[1], "%"):
			pct, err := parseMaskPercent(words[1])
			if err != nil {
				return Mask{}, fmt.Errorf("mask=%q: %w", s, err)
			}
			m.Percent = pct
			m.Angle = pct * 3.6
		case strings.HasSuffix(words[1], "deg"):
			deg, err := parseMaskDegrees(words[1])
			if err != nil {
				return Mask{}, fmt.Errorf("mask=%q: %w", s, err)
			}
			m.Angle = deg
			m.Percent = deg / 3.6
			m.AngleUnit = true
		default:
			return Mask{}, fmt.Errorf("mask=%q: sweep amount %q must end with %% (0 to 100) or deg (0 to 360)", s, words[1])
		}
		if len(words) == 4 {
			if words[2] != "from" {
				return Mask{}, fmt.Errorf("mask=%q: expected \"from <angle>deg\" after %s, got %q", s, words[1], words[2])
			}
			from, err := parseMaskDegrees(words[3])
			if err != nil {
				return Mask{}, fmt.Errorf("mask=%q: start angle: %w", s, err)
			}
			if from == 360 {
				from = 0
			}
			m.From = from
		}
		return m, nil
	}
	return Mask{}, errMask
}

// Mask returns the element's active mask, and false when mask= is unset
// or none.
func (el Element) Mask() (Mask, bool) {
	v := el.Attr("mask")
	if v == "" {
		return Mask{}, false
	}
	m, err := ParseMask(v)
	if err != nil || m.Kind == MaskNone {
		return Mask{}, false
	}
	return m, true
}

func parseMaskPercent(s string) (float64, error) {
	num, ok := strings.CutSuffix(s, "%")
	if !ok || num == "" {
		return 0, fmt.Errorf("percentage %q must end with %% and be between 0%% and 100%%", s)
	}
	v, err := strconv.ParseFloat(num, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("percentage %q is not a number from 0%% to 100%%", s)
	}
	if v < 0 || v > 100 {
		return 0, fmt.Errorf("percentage %q is out of range; use 0%% to 100%%", s)
	}
	if v == 0 {
		v = 0
	}
	return v, nil
}

func parseMaskDegrees(s string) (float64, error) {
	num, ok := strings.CutSuffix(s, "deg")
	if !ok || num == "" {
		return 0, fmt.Errorf("angle %q must end with deg and be between 0deg and 360deg", s)
	}
	v, err := strconv.ParseFloat(num, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("angle %q is not a number from 0deg to 360deg", s)
	}
	if v < 0 || v > 360 {
		return 0, fmt.Errorf("angle %q is out of range; use 0deg to 360deg", s)
	}
	if v == 0 {
		v = 0
	}
	return v, nil
}

func formatMaskNumber(v float64) string {
	if v == 0 {
		v = 0
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}
