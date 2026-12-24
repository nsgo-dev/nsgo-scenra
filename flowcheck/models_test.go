package flowcheck

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// fakeChecker reports a problem of each model, naming the cutscene checked with it.
type fakeChecker struct{}

func (fakeChecker) CheckModel(_ context.Context, path string) ([]ModelProblem, error) {
	return []ModelProblem{{File: path, Line: 2, Message: "no parts", Fix: "add one"}, {Severity: "info", Message: "unused"}}, nil
}

func (fakeChecker) CheckModelAnim(_ context.Context, path, anim string) ([]ModelProblem, error) {
	return []ModelProblem{{Severity: "warning", File: anim, Message: "no clip of " + filepath.Base(path)}}, nil
}

func TestCheckTellsTheProblemsOfTheModelsUsed(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"assets/mug.cad.yaml":       "parts: []\n",
		"assets/walk.cutscene.yaml": "version: 2\n",
		"mug.scenra":                "design\nmodel \"Mug\" src=assets/mug.cad.yaml\n",
		"walk.scenra":               "design\nmodel \"Mug\" src=assets/mug.cad.yaml anim=assets/walk.cutscene.yaml\n",
	})
	if got, found, err := Checked(dir); err != nil || found {
		t.Fatalf("without a checker: %v\n%s", err, got)
	}
	for file, want := range map[string]string{
		"mug.scenra":  "Problems in the 3D models designs use:\n- assets/mug.cad.yaml:2: error: no parts (fix: add one)\n",
		"walk.scenra": "- assets/walk.cutscene.yaml: warning: no clip of mug.cad.yaml\n",
	} {
		got, found, err := CheckedWith(filepath.Join(dir, file), Options{Models: fakeChecker{}})
		if err != nil || !found || !strings.Contains(got, want) || strings.Contains(got, "unused") {
			t.Errorf("%s: %v, no %q in:\n%s", file, err, want, got)
		}
	}
}
