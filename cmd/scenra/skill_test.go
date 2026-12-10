package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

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
	for _, w := range []string{"`" + scenraview.ServerName + "`", "`" + scenraview.ToolView + "`", "`" + scenraview.ToolLayout + "`", "`" + scenraview.ToolImage + "`", "`tab`",
		`notes="` + scenraview.NotesOpen + `"`, `notes="` + scenraview.NotesNone + `"`, "`element=`", "`depth=`"} {
		if !strings.Contains(skill, w) {
			t.Errorf("the skill does not mention %s", w)
		}
	}
	// The format's skill stays the same wherever the files are edited.
	format, _ := os.ReadFile("resources/skills/scenra/SKILL.md")
	if strings.Contains(string(format), scenraview.ToolView) {
		t.Error("the format's skill names the app's tools")
	}
}

// The format's skill teaches Kiln's command line wherever the shell has it, as the app puts it on the agents' PATH.
func TestTheSkillTeachesKiln(t *testing.T) {
	data, err := os.ReadFile("resources/skills/scenra/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"`command -v kiln`", "`-json`", "`kiln spec <format>`", "`kiln init -template cad`", "`kiln check -json <file>`", "`assets/models/<name>/`", "-transparent", "`kiln turntable", "`kiln sprite", "`kiln assets key`"} {
		if !strings.Contains(string(data), w) {
			t.Errorf("the skill does not mention %s", w)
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
	data, err := os.ReadFile("resources/skills/scenra/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	links := regexp.MustCompile(`\]\((references/[^)]+)\)`).FindAllStringSubmatch(string(data), -1)
	if len(links) == 0 {
		t.Fatal("the skill links no references")
	}
	for _, l := range links {
		if _, err := os.Stat(filepath.Join("resources/skills/scenra", l[1])); err != nil {
			t.Errorf("the skill links %s, which is not there", l[1])
		}
	}
}
