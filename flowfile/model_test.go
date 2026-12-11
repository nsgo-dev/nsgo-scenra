package flowfile

import (
	"slices"
	"strings"
	"testing"
)

func TestModelsParseAndFormatWithTheirCameras(t *testing.T) {
	f, err := Parse("design\nmodel \"A mug\" class=\"h-64\" spin=30 camera=\"-325  15.50\" src=assets/models/mug/mug.assembly.yaml\n")
	if err != nil {
		t.Fatal(err)
	}
	el := f.Screens[0].UI[0]
	if el.Kind != "model" || el.Text != "A mug" || el.Camera() != (Camera{35, 15.5}) || el.Spin() != 30 {
		t.Fatalf("model read as %+v, seen from %v", el, el.Camera())
	}
	want := "model \"A mug\" src=\"assets/models/mug/mug.assembly.yaml\" camera=\"35 15.5\" spin=\"30\" class=\"h-64\"\n"
	got := FormatUI(f.Screens[0].UI)
	if got != want {
		t.Fatalf("formatted %q, want %q", got, want)
	}
	if again, err := ParseUI(got); err != nil || FormatUI(again) != want {
		t.Fatalf("read again as %v, %v", again, err)
	}
	if plain := (Element{Kind: "model"}); plain.Camera() != DefaultCamera || plain.Spin() != 0 {
		t.Fatalf("a model without attributes is seen from %v and spins at %v", plain.Camera(), plain.Spin())
	}
	for line, want := range map[string]string{
		"model \"Mug\" camera=35":               "is not two angles",
		"model \"Mug\" camera=35,15":            "is not two angles",
		"model \"Mug\" camera=\"front 15\"":     "is out of range",
		"model \"Mug\" camera=\"35 90\"":        "is out of range",
		"model \"Mug\" spin=fast":               "is not a speed",
		"model \"Mug\" spin=-30":                "is not a speed",
		"model \"Mug\" poster=assets/a.png":     `model takes no attribute "poster"`,
		"image \"Mug\" camera=\"35 15\"":        `image takes no attribute "camera"`,
		"use card mug.camera=35":                "is not two angles",
		"use card mug.spin=fast":                "is not a speed",
		"model \"Mug\" name=src camera=\"0 0\"": `name "src" is not a name`,
	} {
		if _, err := ParseUI(line + "\n"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", line, err, want)
		}
	}
}

func TestTurningAModelStaysWithinWhatCamerasTake(t *testing.T) {
	c := Camera{170, 80}.Turned(20.4, 30)
	if c.Elevation != MaxElevation || c.Rounded() != (Camera{-170, MaxElevation}) {
		t.Fatalf("turned to %v", c)
	}
	if got := (Camera{-0.2, -0.3}).Rounded().String(); got != "0 0" {
		t.Fatalf("the front is written %q", got)
	}
	if got, err := ParseCamera(c.String()); err != nil || got != c {
		t.Fatalf("%q read again as %v, %v", c, got, err)
	}
}

// Files from before models may name elements camera and spin, so both stay free as names.
func TestElementsMayStillBeNamedCameraAndSpin(t *testing.T) {
	part := Part{UI: []Element{
		{Kind: "text", Text: "Take", Attrs: map[string]string{"name": "camera"}},
		{Kind: "text", Text: "Turn", Attrs: map[string]string{"name": "spin"}},
	}}
	src := "use shutter camera=\"Take a photo\" spin=\"Flip\" note=\"Its labels\"\n"
	els, err := ParseUI("text \"Take\" name=camera\n" + src)
	if err != nil {
		t.Fatal(err)
	}
	if got := FormatUI(els[1:]); got != "use \"shutter\" camera=\"Take a photo\" spin=\"Flip\" note=\"Its labels\"\n" {
		t.Fatalf("formatted %q", got)
	}
	if drawn := Instance(els[1], part); drawn[0].Text != "Take a photo" || drawn[1].Text != "Flip" {
		t.Fatalf("the use drew %+v", drawn)
	}
}

func TestModelsAreFilesOfTheAssetsFolder(t *testing.T) {
	for p, want := range map[string]bool{
		"assets/models/mug/mug.assembly.yaml": true,
		"assets/mug.cad.yaml":                 true,
		"assets/mug.SCULPT.yaml":              true,
		"assets/room.scene.yaml":              true,
		"assets/mug.glb":                      true,
		"assets/mug.gltf":                     true,
		"assets/mug.obj":                      true,
		"assets/mug.stl":                      true,
		"assets/mug.material.yaml":            false,
		"assets/mug.yaml":                     false,
		"assets/.glb":                         false,
		"assets/mug.png":                      false,
		"models/mug.glb":                      false,
		"assets/../mug.glb":                   false,
	} {
		if IsModel(p) != want {
			t.Errorf("IsModel(%q) is %v", p, !want)
		}
	}
	els, err := ParseUI("model \"a\" src=assets/a.glb\nimage \"b\" src=assets/b.png\nbox\n  use card mug.src=assets/c.cad.yaml pic.src=assets/d.png clip.src=assets/e.mp4\nend\n")
	if err != nil {
		t.Fatal(err)
	}
	if got := Models(els); !slices.Equal(got, []string{"assets/a.glb", "assets/c.cad.yaml"}) {
		t.Errorf("models %v", got)
	}
	if got := Images(els); !slices.Equal(got, []string{"assets/b.png", "assets/d.png"}) {
		t.Errorf("images %v", got)
	}
}

func TestUsesChangeModels(t *testing.T) {
	part := Part{UI: []Element{
		{Kind: "model", Text: "Mug", Attrs: map[string]string{"name": "mug", "src": "assets/a.glb", "spin": "30"}},
		{Kind: "image", Text: "Pic", Attrs: map[string]string{"name": "pic"}},
	}}
	parts := func(name string) (Part, bool) { return part, name == "card" }
	use := func(attrs map[string]string) Element { return Element{Kind: "use", Text: "card", Attrs: attrs} }
	drawn := Instance(use(map[string]string{"mug.src": "assets/b.cad.yaml", "mug.camera": "90 10", "mug.spin": "0"}), part)
	if drawn[0].Attr("src") != "assets/b.cad.yaml" || drawn[0].Camera() != (Camera{90, 10}) || drawn[0].Spin() != 0 {
		t.Fatalf("the use drew %+v", drawn[0])
	}
	for _, c := range []struct{ key, value, want string }{
		{"mug.src", "assets/b.sculpt.yaml", ""},
		{"mug.camera", "0 0", ""},
		{"mug.shading", "clay", ""},
		{"mug.lighting", "studio", ""},
		{"mug.anim", "assets/walk.cutscene.yaml", ""},
		{"mug.anim", "assets/walk.yaml", "sets the anim of mug, a model, to assets/walk.yaml, which is no file ending in .cutscene.yaml"},
		{"mug.src", "assets/b.png", "sets the src of mug, a model, to assets/b.png, which is no file ending in .cad.yaml"},
		{"pic.src", "assets/b.glb", "sets the src of pic, an image, to assets/b.glb, a 3D model"},
		{"pic.camera", "0 0", "sets the camera of pic, a image, which only models take"},
		{"pic.spin", "30", "sets the spin of pic, a image, which only models take"},
		{"pic.shading", "clay", "sets the shading of pic, a image, which only models take"},
	} {
		got := strings.Join(OverrideProblems(use(map[string]string{c.key: c.value}), parts), "; ")
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s=%s: %q, want %q", c.key, c.value, got, c.want)
		}
	}
}

func TestModelDisplayAndAnimationAttrs(t *testing.T) {
	line := `model "Hero" src=assets/hero.scene.yaml scene-camera="  main  " lighting=STUDIO shading=Wireframe sky=TRUE grid=true floor=false isolate="body  sword" hide="debug" params="z=2.50 a=10" seed=42 anim=assets/walk.cutscene.yaml anim-time=1.250`
	f, err := Parse("design\n" + line + "\n")
	if err != nil {
		t.Fatal(err)
	}
	el := f.Screens[0].UI[0]
	if el.SceneCamera() != "main" || el.ModelLighting() != "studio" || el.ModelShading() != "wireframe" ||
		!el.ModelSky() || !el.ModelGrid() || el.ModelFloor() ||
		!slices.Equal(el.ModelIsolate(), []string{"body", "sword"}) ||
		!slices.Equal(el.ModelHide(), []string{"debug"}) ||
		el.ModelParams()["a"] != 10 || el.ModelParams()["z"] != 2.5 ||
		el.ModelAnim() != "assets/walk.cutscene.yaml" || el.ModelAnimTime() != 1.25 {
		t.Fatalf("parsed model attrs unexpectedly: %+v", el)
	}
	if seed, ok := el.ModelSeed(); !ok || seed != 42 {
		t.Fatalf("seed = %d, %v", seed, ok)
	}
	want := "model \"Hero\" src=\"assets/hero.scene.yaml\" scene-camera=\"main\" lighting=\"studio\" shading=\"wireframe\" sky=\"true\" grid=\"true\" floor=\"false\" isolate=\"body sword\" hide=\"debug\" params=\"a=10 z=2.5\" seed=\"42\" anim=\"assets/walk.cutscene.yaml\" anim-time=\"1.25\"\n"
	if got := FormatUI(f.Screens[0].UI); got != want {
		t.Fatalf("formatted:\n%s\nwant:\n%s", got, want)
	}
	if got := ModelAnims(f.Screens[0].UI); !slices.Equal(got, []string{"assets/walk.cutscene.yaml"}) {
		t.Fatalf("ModelAnims = %v", got)
	}
	for bad, msg := range map[string]string{
		`model "M" lighting=neon`:     "lighting=",
		`model "M" shading=toon`:      "shading=",
		`model "M" sky=yes`:           "sky=",
		`model "M" grid=1`:            "grid=",
		`model "M" floor=on`:          "floor=",
		`model "M" isolate="  "`:      "isolate=",
		`model "M" hide=""`:           "hide=",
		`model "M" params="bad"`:      "params=",
		`model "M" params="w=abc"`:    "non-numeric",
		`model "M" seed=1.5`:          "seed=",
		`model "M" scene-camera="  "`: "scene-camera=",
		`model "M" anim-time=-1`:      "anim-time=",
		`model "M" anim-time=fast`:    "anim-time=",
	} {
		if _, err := ParseUI(bad + "\n"); err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("%s: got %v, want %q", bad, err, msg)
		}
	}
	// Model-only attrs stay free as component element names.
	for _, name := range []string{"lighting", "shading", "sky", "grid", "floor", "isolate", "hide", "params", "seed", "anim"} {
		if !ValidName(name) {
			t.Errorf("%q became a reserved name", name)
		}
	}
}
