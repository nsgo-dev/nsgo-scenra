package flowfile

import (
	"fmt"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
)

// ModelExts are the endings of the files a model may draw from the assets folder: Kiln's sources, and the binary glTF built from one or made elsewhere.
var ModelExts = []string{".cad.yaml", ".sculpt.yaml", ".assembly.yaml", ".scene.yaml", ".glb"}

// IsModel reports whether the file at p, relative to the project's folder with slashes, is a 3D model of the assets folder.
func IsModel(p string) bool {
	p = path.Clean(p)
	return strings.HasPrefix(p, AssetsDir+"/") && namesModel(p)
}

// namesModel reports whether src ends as a model's file does, which tells the model a use gives a model from the picture it gives an image.
func namesModel(src string) bool {
	name := strings.ToLower(path.Base(src))
	return slices.ContainsFunc(ModelExts, func(ext string) bool { return strings.HasSuffix(name, ext) && name != ext })
}

// Models are the srcs of els' models, and of those uses change, each once, in the order they are first written.
func Models(els []Element) []string {
	return sources(els, func(el Element) []string {
		if el.Kind == "model" {
			return []string{el.Attr("src")}
		}
		return nil
	}, func(attr, value string) bool { return attr == "src" && namesModel(value) })
}

// Camera is where a model is seen from, in degrees: Azimuth around it, 0 in front and 90 at its right, and Elevation above it, or below it when negative.
type Camera struct {
	Azimuth, Elevation float64
}

// DefaultCamera sees a model without a camera=, from its front right and a little above.
var DefaultCamera = Camera{35, 20}

// MaxElevation is how far above or below a model its camera goes, short of straight over it, where turning around it would have no direction.
const MaxElevation = 89

// MaxSpin is the most degrees a second spin= turns a model.
const MaxSpin = 360

// Turned is c turned by azimuth and elevation degrees, within what camera= takes.
func (c Camera) Turned(azimuth, elevation float64) Camera {
	return Camera{wrapDegrees(c.Azimuth + azimuth), min(max(c.Elevation+elevation, -MaxElevation), MaxElevation)}
}

// Rounded is c in whole degrees, as turning a model by hand writes it.
func (c Camera) Rounded() Camera {
	return Camera{wrapDegrees(math.Round(c.Azimuth)), math.Round(c.Elevation) + 0}
}

// String writes c as a canonical camera= attribute value.
func (c Camera) String() string {
	return formatMaskNumber(c.Azimuth) + " " + formatMaskNumber(c.Elevation)
}

// wrapDegrees is the angle v from over -180 to 180.
func wrapDegrees(v float64) float64 {
	v = math.Mod(v, 360)
	switch {
	case v > 180:
		v -= 360
	case v <= -180:
		v += 360
	}
	return v + 0
}

// ParseCamera validates and parses a camera= attribute value.
func ParseCamera(s string) (Camera, error) {
	words := strings.Fields(s)
	if len(words) != 2 {
		return Camera{}, fmt.Errorf("camera=%q is not two angles; use the degrees around the model and above it, such as camera=\"35 20\"", s)
	}
	around, aok := parseDegrees(words[0], 360)
	above, eok := parseDegrees(words[1], MaxElevation)
	if !aok || !eok {
		return Camera{}, fmt.Errorf("camera=%q is out of range; use degrees around the model from -360 to 360 and above it from -%d to %d, such as camera=\"35 20\"", s, MaxElevation, MaxElevation)
	}
	return Camera{wrapDegrees(around), above}, nil
}

// ParseSpin validates and parses a spin= attribute value, degrees a second.
func ParseSpin(s string) (float64, error) {
	v, ok := parseDegrees(strings.TrimSpace(s), MaxSpin)
	if !ok || v < 0 {
		return 0, fmt.Errorf("spin=%q is not a speed; use degrees a second from 0, which rests, to %d, such as spin=30", s, MaxSpin)
	}
	return v, nil
}

// parseDegrees reads a number from -limit to limit.
func parseDegrees(s string, limit float64) (float64, bool) {
	v, err := strconv.ParseFloat(s, 64)
	return v + 0, err == nil && !math.IsNaN(v) && math.Abs(v) <= limit
}

// Camera is where the model is seen from, DefaultCamera when camera= is unset.
func (el Element) Camera() Camera {
	c, err := ParseCamera(el.Attr("camera"))
	if err != nil {
		return DefaultCamera
	}
	return c
}

// Spin is how many degrees a second the model turns, 0 at rest.
func (el Element) Spin() float64 {
	v, _ := ParseSpin(el.Attr("spin"))
	return v
}

// modelAttrs are the attributes only models take. Unlike other attributes they stay free as names, as files from before models may name a button camera, so on a use they change the text of such an element.
var modelAttrs = []string{"camera", "spin"}

// checkModelAttr says what is wrong with the value of an attribute only models take.
func checkModelAttr(attr, value string) string {
	var err error
	switch attr {
	case "camera":
		_, err = ParseCamera(value)
	case "spin":
		_, err = ParseSpin(value)
	}
	if err != nil {
		return err.Error()
	}
	return ""
}
