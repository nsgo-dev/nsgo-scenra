package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	kilnlib "github.com/nsgo-dev/kiln-app/apps/kiln/pkg/kiln"
	"github.com/nsgo-dev/kiln-app/apps/kiln/pkg/modelview"

	"github.com/oneo-me/nsgo-scenra/cmd/scenra/models"
	"github.com/oneo-me/nsgo-scenra/flowfile"
	"github.com/oneo-me/nsgo-scenra/scenraview"
)

// The skill is written by hand, so it must keep naming what the format
// knows.
func TestTheSkillTeachesTheWholeFormat(t *testing.T) {
	data, err := os.ReadFile("resources/skills/scenra/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	skill := string(data)
	if !strings.HasPrefix(skill, "---\nname: scenra\n") {
		t.Fatal("the skill does not name itself scenra")
	}
	var words []string
	for _, spec := range flowfile.Elements {
		words = append(words, "`"+spec.Kind+"`")
		for _, a := range spec.Attrs {
			words = append(words, a+`="…"`)
		}
	}
	words = append(words, "`"+string(flowfile.Component)+"`", "`"+flowfile.ComponentsDir+"/`", "`flows/`", "`views/`", "`"+flowfile.AssetsDir+"/`", "`"+flowfile.FontsDir+"/`")
	words = append(words, "name=", "<a>/<b>=", "`width=fill`", "`preview=`", `backdrop="…"`, "`>`", "`variant <id>`", "`variant=`", "`state=`", "`in=\"<file>#<outlet>\"`", "`design device=desktop class=", `\"`)
	words = append(words, "`"+flowfile.VariablesFile+"`", "`modes:`", "`design mode=tea`", "`shades(color)`", "`color-mix()`", "`calc()`", "`var(--name)`", "`light`", "`dark`", "`default`")
	words = append(words, flowfile.States...)
	words = append(words, flowfile.GlassStyles...)
	words = append(words, flowfile.GlassInteractive)
	words = append(words, flowfile.MaskKinds...)
	words = append(words, flowfile.ImageRenderings...)
	words = append(words, flowfile.ImageRepeats...)
	words = append(words, flowfile.ModelExts...)
	words = append(words, flowfile.CutsceneExts...)
	words = append(words, flowfile.ModelLightings...)
	words = append(words, flowfile.ModelShadings...)
	words = append(words, flowfile.ReservedNames()...)
	for _, a := range flowfile.OverrideAttrs {
		words = append(words, "`<name>."+a+`="…"`+"`")
	}
	words = append(words, `note="…"`, `tap="…"`, "panel=", "selected:", "group-selected:", "gap=", `tap="open #`)
	for _, a := range flowfile.Taps {
		words = append(words, `tap="`+a)
	}
	words = append(words, flowfile.Kinds...)
	words = append(words, flowfile.Statuses...)
	words = append(words, flowfile.Devices...)
	words = append(words, flowfile.CommonIcons...)
	for _, w := range words {
		if !strings.Contains(skill, w) {
			t.Errorf("the skill does not mention %s", w)
		}
	}
}

// The app's skill must name the server's tools and what they take.
func TestTheAppSkillTeachesTheServer(t *testing.T) {
	data, err := os.ReadFile("resources/skills/scenra-app/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	skill := string(data)
	if !strings.HasPrefix(skill, "---\nname: scenra-app\n") {
		t.Fatal("the skill does not name itself scenra-app")
	}
	for _, w := range []string{"`" + scenraview.ServerName + "`", "`" + scenraview.ToolView + "`", "`" + scenraview.ToolLayout + "`", "`" + scenraview.ToolImage + "`", "`" + scenraview.ToolModel + "`", "`tab`",
		`notes="` + scenraview.NotesOpen + `"`, `notes="` + scenraview.NotesNone + `"`, "`element=`", "`depth=`", "`shading`", "`scene_camera`", "`anim`", "`kiln`"} {
		if !strings.Contains(skill, w) {
			t.Errorf("the skill does not mention %s", w)
		}
	}
	// The format's skill stays the same wherever the files are edited.
	format, _ := os.ReadFile("resources/skills/scenra/SKILL.md")
	for _, tool := range []string{scenraview.ToolView, scenraview.ToolModel} {
		if strings.Contains(string(format), tool) {
			t.Errorf("the format's skill names the app's tool %s", tool)
		}
	}
}

// The 3D modelling skill lives apart from scenra, teaches built-in authoring and full model display with the server tools, never shells out to kiln CLI itself, and points to the kiln skill for extended CLI workflows.
func TestThe3DSkillTeachesModellingWithoutCLI(t *testing.T) {
	format, err := os.ReadFile("resources/skills/scenra/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"command -v kiln", "kiln spec", "kiln init", "kiln check", "kiln render", "kiln sculpt", "kiln turntable", "kiln sprite", "kiln assets key"} {
		if strings.Contains(string(format), forbidden) {
			t.Errorf("scenra skill still teaches CLI %q", forbidden)
		}
	}
	for _, want := range []string{"`scenra-3d`", "`kiln`"} {
		if !strings.Contains(string(format), want) {
			t.Errorf("scenra skill does not point to %s", want)
		}
	}

	data, err := os.ReadFile("resources/skills/scenra-3d/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	skill := string(data)
	if !strings.HasPrefix(skill, "---\nname: scenra-3d\n") {
		t.Fatal("the 3D skill does not name itself scenra-3d")
	}
	for _, want := range []string{
		"`assets/models/<name>/`",
		"`model`",
		"checklist",
		"`*.sculpt.yaml`",
		"`*.cad.yaml`",
		"`*.assembly.yaml`",
		"`*.animation.yaml`",
		"`*.cutscene.yaml`",
		"`" + scenraview.ToolView + "`",
		"`" + scenraview.ToolModel + "`",
		"`views`",
		"`azimuth`",
		"`elevation`",
		"`scene_camera`",
		"`shading`",
		"`lighting`",
		"`isolate`",
		"`hide`",
		"`params`",
		"`seed`",
		"`anim`",
		"`anim_time`",
		"`kiln`",
		"still building",
	} {
		if !strings.Contains(skill, want) {
			t.Errorf("scenra-3d skill does not mention %s", want)
		}
	}
	for _, format := range models.SpecFormats {
		link := "(references/" + format + ".md)"
		if !strings.Contains(skill, link) {
			t.Errorf("scenra-3d skill does not link %s", link)
		}
	}
	for _, forbidden := range []string{"command -v kiln", "kiln spec", "kiln cad", "kiln sculpt", "kiln assemble", "kiln render", "kiln views", "kiln check", "kiln turntable", "kiln sprite", "kiln reference", "kiln compare", "kiln fit"} {
		if strings.Contains(skill, forbidden) {
			t.Errorf("scenra-3d skill mentions CLI %q", forbidden)
		}
	}
}

// The kiln skill teaches CLI capabilities beyond Scenra's built-in model display and authoring loop, links its generated references, and warns against running kiln assets key.
func TestTheKilnSkillTeachesExtendedCLICapabilities(t *testing.T) {
	data, err := os.ReadFile("resources/skills/kiln/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	skill := string(data)
	if !strings.HasPrefix(skill, "---\nname: kiln\n") {
		t.Fatal("the kiln skill does not name itself kiln")
	}
	for _, want := range []string{
		"`command -v kiln`",
		"`scenra-3d`",
		"(references/commands.md)",
		"(references/reference.md)",
		"(references/batch.md)",
		"kiln reference",
		"kiln compare",
		"kiln fit",
		"kiln rig",
		"kiln clip",
		"kiln retarget",
		"kiln sprite",
		"kiln turntable",
		"kiln frames",
		"kiln render",
		"kiln mesh",
		"kiln export",
		"kiln draw",
		"kiln inspect",
		"kiln assets",
		"Never run `kiln assets key`",
	} {
		if !strings.Contains(skill, want) {
			t.Errorf("kiln skill does not mention %s", want)
		}
	}
}

// Every format in kiln.Formats() must be classified into scenra-3d or kiln, and every generated reference must match the linked Kiln version byte-for-byte.
func TestThe3DReferencesMatchLinkedKiln(t *testing.T) {
	for _, f := range kilnlib.Formats() {
		if !slices.Contains(models.SpecFormats, f) && !slices.Contains(models.CLISpecFormats, f) {
			t.Errorf("linked Kiln exposes uncategorized format %q; add it to models.SpecFormats or models.CLISpecFormats and run go generate ./cmd/scenra/models", f)
		}
	}
	cliRe := regexp.MustCompile(`\bkiln\s+[a-z]`)
	for _, format := range models.SpecFormats {
		want, err := models.FormatSpec(format)
		if err != nil {
			t.Fatalf("FormatSpec(%q): %v", format, err)
		}
		if cliRe.MatchString(want) {
			t.Errorf("FormatSpec(%q) still mentions a kiln CLI command:\n%s", format, want)
		}
		path := filepath.Join("resources/skills/scenra-3d/references", format+".md")
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v (run go generate ./cmd/scenra/models)", path, err)
		}
		if string(got) != want {
			t.Errorf("%s differs from the linked Kiln's spec; run go generate ./cmd/scenra/models", path)
		}
	}
	for _, format := range models.CLISpecFormats {
		want, err := models.FormatCLISpec(format)
		if err != nil {
			t.Fatalf("FormatCLISpec(%q): %v", format, err)
		}
		path := filepath.Join("resources/skills/kiln/references", format+".md")
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v (run go generate ./cmd/scenra/models)", path, err)
		}
		if string(got) != want {
			t.Errorf("%s differs from the linked Kiln's spec; run go generate ./cmd/scenra/models", path)
		}
	}
}

// Drift test: every command in the linked Kiln's CLI command table must be classified in cmd/scenra/models/spec.go and synced into resources/skills/kiln/references/commands.md.
func TestKilnCLICommandsMatchLinkedKiln(t *testing.T) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/nsgo-dev/kiln-app/apps/kiln").Output()
	if err != nil {
		t.Skipf("cannot locate linked kiln module: %v", err)
	}
	cliPath := filepath.Join(strings.TrimSpace(string(out)), "internal", "cli", "cli.go")
	src, err := os.ReadFile(cliPath)
	if err != nil {
		t.Fatalf("read %s: %v", cliPath, err)
	}
	reTable := regexp.MustCompile(`var commands = \[\]\*command\{([^}]+)\}`)
	m := reTable.FindSubmatch(src)
	if m == nil {
		t.Fatalf("could not find command table in %s; update TestKilnCLICommandsMatchLinkedKiln", cliPath)
	}
	var linkedCmds []string
	for _, item := range strings.Split(string(m[1]), ",") {
		name := strings.TrimSpace(item)
		name = strings.TrimSuffix(name, "Command")
		if name != "" {
			linkedCmds = append(linkedCmds, name)
		}
	}
	linkedCmds = append(linkedCmds, "help")

	classified := models.AllClassifiedCLICommands()
	for _, cmd := range linkedCmds {
		if !classified[cmd] {
			t.Errorf("linked Kiln has new CLI command %q not classified in cmd/scenra/models/spec.go; classify it and run go generate ./cmd/scenra/models", cmd)
		}
	}
	for cmd := range classified {
		if !slices.Contains(linkedCmds, cmd) {
			t.Errorf("cmd/scenra/models/spec.go classifies removed Kiln command %q; update it and run go generate ./cmd/scenra/models", cmd)
		}
	}

	docBytes, err := os.ReadFile("resources/skills/kiln/references/commands.md")
	if err != nil {
		t.Fatalf("read kiln commands reference: %v (run go generate ./cmd/scenra/models)", err)
	}
	doc := string(docBytes)
	for _, cmd := range linkedCmds {
		want := "`kiln " + cmd + "`"
		if !strings.Contains(doc, want) {
			t.Errorf("resources/skills/kiln/references/commands.md does not list %s; run go generate ./cmd/scenra/models", want)
		}
	}
}

// Drift test: every display/build field on modelview.Props and kiln.BuildOptions must be explicitly accounted for so updating Kiln flags any new built-in display capability for Scenra to review and sync.
func TestModelDisplayCapabilitiesMatchLinkedKiln(t *testing.T) {
	propsAccounted := map[string]bool{
		// Wired into Scenra's model element & host bridge:
		"Source": true, "SourceFunc": true, "FS": true, "FSFunc": true,
		"Scene": true, "Controller": true,
		"Angle": true, "AngleFunc": true,
		"Spin": true, "SpinFunc": true, "SpinSpeed": true,
		"Lighting": true, "LightingFunc": true,
		"Shading": true, "ShadingFunc": true,
		"ShowGrid": true, "ShowGridFunc": true,
		"ShowSky": true, "ShowSkyFunc": true,
		"CacheDir": true, "CacheMaxBytes": true,
		"BuildOptions": true, "ReloadFunc": true,
		"DisplayScale": true, "DisplayScaleFunc": true,
		"OnBuild": true, "OnError": true,
		// Standard NSGo view props & callbacks handled by Scenra's canvas/modelTurner:
		"Interactive": true, "InteractiveFunc": true, "AllowPanZoom": true,
		"OnDragEnd": true, "OnCameraChange": true,
		"Background": true, "BackgroundFunc": true, // transparent over Scenra box classes
		"Device": true, "MSAA": true,
		"Class": true, "Style": true, "StyleFunc": true, "Children": true,
		"OnLayout": true, "Ref": true, "Label": true, "LabelFunc": true, "TestID": true,
	}
	pt := reflect.TypeOf(modelview.Props{})
	for i := range pt.NumField() {
		name := pt.Field(i).Name
		if !propsAccounted[name] {
			t.Errorf("modelview.Props gained new field %q; evaluate exposing it on Scenra's model element and update TestModelDisplayCapabilitiesMatchLinkedKiln", name)
		}
	}

	buildAccounted := map[string]bool{
		"AssetOptions":  true, // embedded, checked below
		"Quality":       true,
		"Params":        true,
		"Seed":          true,
		"CacheDir":      true,
		"CacheMaxBytes": true,
	}
	bt := reflect.TypeOf(kilnlib.BuildOptions{})
	for i := range bt.NumField() {
		name := bt.Field(i).Name
		if !buildAccounted[name] {
			t.Errorf("kiln.BuildOptions gained new field %q; evaluate exposing it in Scenra and update TestModelDisplayCapabilitiesMatchLinkedKiln", name)
		}
	}

	assetAccounted := map[string]bool{
		"Camera":         true,
		"StudioLighting": true,
		"Isolate":        true,
		"Hide":           true,
		"BakeProbes":     true, // CLI bake / scene-level optimization
		"ProbeCacheDir":  true,
		"NoCenter":       true, // standalone mesh framing defaults
		"NoGround":       true,
		"Floor":          true,
		"NormalizeSize":  true,
	}
	at := reflect.TypeOf(kilnlib.AssetOptions{})
	for i := range at.NumField() {
		name := at.Field(i).Name
		if !assetAccounted[name] {
			t.Errorf("kiln.AssetOptions gained new field %q; evaluate exposing it in Scenra and update TestModelDisplayCapabilitiesMatchLinkedKiln", name)
		}
	}

	// Verify lighting/shading enums stay aligned with modelview and kiln.
	for _, l := range []modelview.Lighting{modelview.LightingStudio, modelview.LightingScene} {
		if !slices.Contains(flowfile.ModelLightings, string(l)) {
			t.Errorf("flowfile.ModelLightings missing %q", l)
		}
	}
	for _, s := range []modelview.Shading{modelview.ShadingClay, modelview.ShadingWireframe, modelview.ShadingNormal} {
		if !slices.Contains(flowfile.ModelShadings, string(s)) {
			t.Errorf("flowfile.ModelShadings missing %q", s)
		}
	}
	for _, s := range []string{kilnlib.ShadingLit, kilnlib.ShadingClay, kilnlib.ShadingUnlit, kilnlib.ShadingDepth, kilnlib.ShadingNormal, kilnlib.ShadingID, kilnlib.ShadingFaceOrientation, kilnlib.ShadingUV, kilnlib.ShadingMatcap, kilnlib.ShadingAO} {
		if s != "" && !slices.Contains(scenraview.AllModelRenderShadings, s) {
			t.Errorf("scenraview.AllModelRenderShadings missing %q", s)
		}
	}
}

// The format's skill teaches the app's command line wherever the shell has it, and the app's skill how to name its tab.
func TestTheSkillsTeachTheCommandLine(t *testing.T) {
	format, _ := os.ReadFile("resources/skills/scenra/SKILL.md")
	for _, w := range []string{"`command -v scenra`", "`scenra check", "`scenra view`", "`scenra layout", "`scenra image", "`scenra show", "`scenra select", "`scenra open", "`scenra write"} {
		if !strings.Contains(string(format), w) {
			t.Errorf("the skill does not mention %s", w)
		}
	}
	app, _ := os.ReadFile("resources/skills/scenra-app/SKILL.md")
	if !strings.Contains(string(app), "`--tab`") {
		t.Error("the app's skill does not name the command's tab")
	}
}

// The skills' references ship beside them, so each one links must be
// there.
func TestTheSkillLinksItsReferences(t *testing.T) {
	for _, dir := range []string{"resources/skills/scenra", "resources/skills/scenra-3d", "resources/skills/kiln"} {
		data, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		links := regexp.MustCompile(`\]\((references/[^)]+)\)`).FindAllStringSubmatch(string(data), -1)
		if len(links) == 0 {
			t.Fatalf("%s links no references", dir)
		}
		for _, l := range links {
			if _, err := os.Stat(filepath.Join(dir, l[1])); err != nil {
				t.Errorf("%s links %s, which is not there", dir, l[1])
			}
		}
	}
}
