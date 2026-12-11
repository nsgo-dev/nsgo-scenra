package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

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
		`notes="` + scenraview.NotesOpen + `"`, `notes="` + scenraview.NotesNone + `"`, "`element=`", "`depth=`"} {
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

// The 3D modelling skill lives apart from scenra, teaches authoring sources with the model element and server tools, and never points agents at a kiln CLI.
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
	if !strings.Contains(string(format), "`scenra-3d`") {
		t.Error("scenra skill does not point to the scenra-3d skill")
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
		"`" + scenraview.ToolView + "`",
		"`" + scenraview.ToolModel + "`",
		"`views`",
		"`azimuth`",
		"`elevation`",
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

// The 3D skill's format references are generated from the linked Kiln version; this fails when Kiln updates without regenerating them or when CLI invocations leak into them.
func TestThe3DReferencesMatchLinkedKiln(t *testing.T) {
	for _, req := range []string{"cad", "sculpt", "assembly", "texture", "scene"} {
		found := false
		for _, f := range models.SpecFormats {
			if f == req {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("models.SpecFormats lacks required format %q", req)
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
	for _, dir := range []string{"resources/skills/scenra", "resources/skills/scenra-3d"} {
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
