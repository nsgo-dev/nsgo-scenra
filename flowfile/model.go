package flowfile

import (
	"fmt"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
)

// ModelExts are the endings of the files a model may draw from the assets folder: Kiln's sources, and the mesh formats Kiln loads directly.
var ModelExts = []string{".cad.yaml", ".sculpt.yaml", ".assembly.yaml", ".scene.yaml", ".glb", ".gltf", ".obj", ".stl"}

// CutsceneExts are the endings of the timeline cutscene files a model's anim= may play from the assets folder.
var CutsceneExts = []string{".cutscene.yaml"}

// ModelLightings are the lighting modes a model's lighting= attribute takes.
var ModelLightings = []string{"auto", "studio", "scene"}

// ModelShadings are the shading modes a model's shading= attribute takes.
var ModelShadings = []string{"lit", "clay", "wireframe", "normal"}

// IsModel reports whether the file at p, relative to the project's folder with slashes, is a 3D model of the assets folder.
func IsModel(p string) bool {
	p = path.Clean(p)
	return strings.HasPrefix(p, AssetsDir+"/") && namesModel(p)
}

// IsCutscene reports whether the file at p, relative to the project's folder with slashes, is a timeline cutscene of the assets folder.
func IsCutscene(p string) bool {
	p = path.Clean(p)
	return strings.HasPrefix(p, AssetsDir+"/") && namesCutscene(p)
}

// namesModel reports whether src ends as a model's file does, which tells the model a use gives a model from the picture it gives an image.
func namesModel(src string) bool {
	name := strings.ToLower(path.Base(src))
	return slices.ContainsFunc(ModelExts, func(ext string) bool { return strings.HasSuffix(name, ext) && name != ext })
}

// namesCutscene reports whether src ends as a timeline cutscene file does.
func namesCutscene(src string) bool {
	name := strings.ToLower(path.Base(src))
	return slices.ContainsFunc(CutsceneExts, func(ext string) bool { return strings.HasSuffix(name, ext) && name != ext })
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

// ModelAnims are the anims of els' models, and of those uses change, each once, in the order they are first written.
func ModelAnims(els []Element) []string {
	return sources(els, func(el Element) []string {
		if el.Kind == "model" {
			return []string{el.Attr("anim")}
		}
		return nil
	}, func(attr, _ string) bool { return attr == "anim" })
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

// ParseSceneCamera validates a scene-camera= attribute naming a camera object or glTF camera node in a scene.
func ParseSceneCamera(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || strings.ContainsAny(s, "\r\n") {
		return "", fmt.Errorf("scene-camera=%q is empty; name a camera object ID or glTF node such as scene-camera=hero", s)
	}
	return s, nil
}

// ParseModelLighting validates a lighting= attribute value.
func ParseModelLighting(s string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(s))
	if !slices.Contains(ModelLightings, v) {
		return "", fmt.Errorf("lighting=%q is unknown; use %s", s, strings.Join(ModelLightings, ", "))
	}
	return v, nil
}

// ParseModelShading validates a shading= attribute value.
func ParseModelShading(s string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(s))
	if !slices.Contains(ModelShadings, v) {
		return "", fmt.Errorf("shading=%q is unknown; use %s", s, strings.Join(ModelShadings, ", "))
	}
	return v, nil
}

// ParseModelBool validates a boolean model attribute (sky=, grid=, floor=).
func ParseModelBool(attr, s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("%s=%q is not true or false", attr, s)
	}
}

// ParseModelIDs validates a space-separated list of scene object IDs (isolate=, hide=).
func ParseModelIDs(attr, s string) ([]string, error) {
	ids := strings.Fields(s)
	if len(ids) == 0 {
		return nil, fmt.Errorf("%s=%q lists no object IDs; separate object IDs with spaces", attr, s)
	}
	return ids, nil
}

// ParseModelParams validates a space-separated list of key=number overrides for CAD, sculpt or assembly parameters.
func ParseModelParams(s string) (map[string]float64, error) {
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil, fmt.Errorf("params=%q lists no parameters; use key=number pairs such as params=\"width=120 height=80\"", s)
	}
	out := make(map[string]float64, len(words))
	for _, w := range words {
		k, raw, ok := strings.Cut(w, "=")
		if !ok || k == "" || raw == "" {
			return nil, fmt.Errorf("params=%q has %q, which is not key=number; use pairs such as params=\"width=120 height=80\"", s, w)
		}
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("params=%q has non-numeric value %q for %s", s, raw, k)
		}
		out[k] = v + 0
	}
	return out, nil
}

// FormatModelParams writes params canonically with sorted keys.
func FormatModelParams(params map[string]float64) string {
	if len(params) == 0 {
		return ""
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + "=" + formatMaskNumber(params[k])
	}
	return strings.Join(parts, " ")
}

// ParseModelSeed validates a seed= integer override for procedural sculpts and assemblies.
func ParseModelSeed(s string) (int64, error) {
	v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("seed=%q is not an integer, such as seed=42", s)
	}
	return v, nil
}

// ParseAnimTime validates an anim-time= attribute value in non-negative seconds.
func ParseAnimTime(s string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0, fmt.Errorf("anim-time=%q is not a non-negative time in seconds, such as anim-time=0.5", s)
	}
	return v + 0, nil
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

// HasCamera reports whether camera= is explicitly set on el.
func (el Element) HasCamera() bool {
	return el.Attr("camera") != ""
}

// SceneCamera is the named scene camera ID set by scene-camera=, or "" when unset.
func (el Element) SceneCamera() string {
	v, err := ParseSceneCamera(el.Attr("scene-camera"))
	if err != nil {
		return ""
	}
	return v
}

// Spin is how many degrees a second the model turns, 0 at rest.
func (el Element) Spin() float64 {
	v, _ := ParseSpin(el.Attr("spin"))
	return v
}

// ModelLighting is the lighting= mode, "" (auto) when unset or "auto".
func (el Element) ModelLighting() string {
	v, err := ParseModelLighting(el.Attr("lighting"))
	if err != nil || v == "auto" {
		return ""
	}
	return v
}

// ModelShading is the shading= mode, "" (lit) when unset or "lit".
func (el Element) ModelShading() string {
	v, err := ParseModelShading(el.Attr("shading"))
	if err != nil || v == "lit" {
		return ""
	}
	return v
}

// ModelSky reports whether sky=true is set.
func (el Element) ModelSky() bool {
	v, _ := ParseModelBool("sky", el.Attr("sky"))
	return v
}

// ModelGrid reports whether grid=true is set.
func (el Element) ModelGrid() bool {
	v, _ := ParseModelBool("grid", el.Attr("grid"))
	return v
}

// ModelFloor reports whether floor=true is set.
func (el Element) ModelFloor() bool {
	v, _ := ParseModelBool("floor", el.Attr("floor"))
	return v
}

// ModelIsolate returns the object IDs set by isolate=.
func (el Element) ModelIsolate() []string {
	ids, _ := ParseModelIDs("isolate", el.Attr("isolate"))
	return ids
}

// ModelHide returns the object IDs set by hide=.
func (el Element) ModelHide() []string {
	ids, _ := ParseModelIDs("hide", el.Attr("hide"))
	return ids
}

// ModelParams returns the parameter overrides set by params=.
func (el Element) ModelParams() map[string]float64 {
	p, _ := ParseModelParams(el.Attr("params"))
	return p
}

// ModelSeed returns the seed override set by seed= and whether it was set.
func (el Element) ModelSeed() (int64, bool) {
	raw := el.Attr("seed")
	if raw == "" {
		return 0, false
	}
	v, err := ParseModelSeed(raw)
	return v, err == nil
}

// ModelAnim returns the cutscene path set by anim=, or "" when unset.
func (el Element) ModelAnim() string {
	return el.Attr("anim")
}

// ModelAnimTime returns the animation timestamp in seconds set by anim-time=, 0 when unset.
func (el Element) ModelAnimTime() float64 {
	v, _ := ParseAnimTime(el.Attr("anim-time"))
	return v
}

// modelAttrs are the attributes only models take. Unlike other attributes they stay free as names, as files from before models may name an element camera, grid or sky, so on a use they change the text of such an element.
var modelAttrs = []string{"camera", "scene-camera", "spin", "lighting", "shading", "sky", "grid", "floor", "isolate", "hide", "params", "seed", "anim", "anim-time"}

// checkModelAttr says what is wrong with the value of an attribute only models take.
func checkModelAttr(attr, value string) string {
	var err error
	switch attr {
	case "camera":
		_, err = ParseCamera(value)
	case "scene-camera":
		_, err = ParseSceneCamera(value)
	case "spin":
		_, err = ParseSpin(value)
	case "lighting":
		_, err = ParseModelLighting(value)
	case "shading":
		_, err = ParseModelShading(value)
	case "sky", "grid", "floor":
		_, err = ParseModelBool(attr, value)
	case "isolate", "hide":
		_, err = ParseModelIDs(attr, value)
	case "params":
		_, err = ParseModelParams(value)
	case "seed":
		_, err = ParseModelSeed(value)
	case "anim":
		// Path existence and asset folder checks run during project check, like image/video/model src.
	case "anim-time":
		_, err = ParseAnimTime(value)
	}
	if err != nil {
		return err.Error()
	}
	return ""
}

// canonicalModelAttr returns the canonical formatted value of a validated model attribute.
func canonicalModelAttr(attr, value string) string {
	switch attr {
	case "camera":
		if c, err := ParseCamera(value); err == nil {
			return c.String()
		}
	case "scene-camera":
		if v, err := ParseSceneCamera(value); err == nil {
			return v
		}
	case "lighting":
		if v, err := ParseModelLighting(value); err == nil {
			return v
		}
	case "shading":
		if v, err := ParseModelShading(value); err == nil {
			return v
		}
	case "sky", "grid", "floor":
		if v, err := ParseModelBool(attr, value); err == nil {
			return strconv.FormatBool(v)
		}
	case "isolate", "hide":
		if ids, err := ParseModelIDs(attr, value); err == nil {
			return strings.Join(ids, " ")
		}
	case "params":
		if p, err := ParseModelParams(value); err == nil {
			return FormatModelParams(p)
		}
	case "seed":
		if v, err := ParseModelSeed(value); err == nil {
			return strconv.FormatInt(v, 10)
		}
	case "anim-time":
		if v, err := ParseAnimTime(value); err == nil {
			return formatMaskNumber(v)
		}
	}
	return value
}
