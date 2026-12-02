package scenraview

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// nestedProjects is a project whose mobile folder is a project of its
// own, drawing the components, messages and pictures it lacks from it.
func nestedProjects(t *testing.T) string {
	return folderOfFiles(t, map[string]string{
		"home.scenra":              "design\nuse button\n",
		"components/button.scenra": "component\ntext key=go\n",
		"locales/en.yaml":          "go: Go\nhi: Hello\n",
		"assets/logo.png":          "logo",
		"mobile/x.scenra":          "design\nuse button\ntext key=hi\ntext key=own\nimage src=\"assets/logo.png\"\n",
		"mobile/locales/en.yaml":   "own: Own\n",
	})
}

func TestNestedProjectsDrawWhatTheyLackFromTheirParent(t *testing.T) {
	dir := nestedProjects(t)
	files, parts, pics, _, _, nested := scan(dir, nil)
	if !slices.Equal(nested, []string{"mobile"}) || slices.ContainsFunc(files, func(en entry) bool { return strings.HasPrefix(en.path, "mobile/") }) {
		t.Fatalf("files %v, nested %v", files, nested)
	}
	if _, ok := pics["locales/en.yaml"]; !ok {
		t.Fatalf("pics %v", pics)
	}
	mobile := filepath.Join(dir, "mobile")
	_, parts, pics, _, _, _ = scan(mobile, nil)
	if parts["button"].Path != "../components/button.scenra" {
		t.Fatalf("parts %v", parts)
	}
	if msgs := pics.messages("en"); msgs["own"] != "Own" || msgs["hi"] != "Hello" {
		t.Fatalf("messages %v", msgs)
	}
	if string(pics["assets/logo.png"].data) != "logo" {
		t.Fatalf("pics %v", pics)
	}
	for _, path := range []string{dir, mobile, filepath.Join(mobile, "x.scenra")} {
		got, err := Check(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "No problems found.") {
			t.Errorf("%s:\n%s", path, got)
		}
	}
	if got, _ := Check(dir); !strings.Contains(got, "Projects nested in it") || !strings.Contains(got, ": mobile.") {
		t.Errorf("the parent does not tell of the nested project:\n%s", got)
	}
	if got, _ := Check(mobile); !strings.Contains(got, "nested in the project in "+dir) {
		t.Errorf("the nested project does not tell of its parent:\n%s", got)
	}
}

func TestTheProjectsOwnFoldersHoldNoProject(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"home.scenra":                "design\ntext \"Home\"\n",
		"components/nested/x.scenra": "component\ntext \"Stray\"\n",
	})
	if got, _ := Check(dir); !strings.Contains(got, "- components/nested/x.scenra\n") || strings.Contains(got, "Projects nested") {
		t.Errorf("a stray component is not told:\n%s", got)
	}
}

func TestTheSidebarOpensANestedProject(t *testing.T) {
	dir := nestedProjects(t)
	app, e := startEditor(t)
	openPath(t, app, e, filepath.Join(dir, "home.scenra"))
	app.WaitFor("design >> text:Go", 5*time.Second)
	app.WaitFor("id:files >> label:mobile", time.Second)
	if e.inside(filepath.Join(dir, "mobile", "x.scenra")) {
		t.Fatal("a file of the nested project is in its parent's")
	}
	app.Press("id:files >> label:mobile")
	app.WaitUntil(5*time.Second, func() bool { return e.root.GetUntracked() == filepath.Join(dir, "mobile") })
	app.WaitFor("id:files >> label:x", 5*time.Second)
	app.Press("id:files >> label:x")
	// The parent's component draws, saying the nested project's messages
	// and the parent's.
	app.WaitFor("design >> text:Go", 5*time.Second)
	app.Find("design >> text:Hello")
	app.Find("design >> text:Own")
}
