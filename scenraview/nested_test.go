package scenraview

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-scenra/scenraview/locales"
)

// nestedProjects is a project whose mobile folder is a project of its
// own, drawing the components and messages it lacks from it.
func nestedProjects(t *testing.T) string {
	return folderOfFiles(t, map[string]string{
		"home.scenra":              "design\nuse button\n",
		"components/button.scenra": "component\ntext key=go\n",
		"locales/en.yaml":          "go: Go\nhi: Hello\n",
		"mobile/x.scenra":          "design\nuse button\ntext key=hi\ntext key=own\n",
		"mobile/locales/en.yaml":   "own: Own\n",
	})
}

func TestTheSidebarSwitchesToANestedProject(t *testing.T) {
	dir := nestedProjects(t)
	app, e := startEditor(t)
	openPath(t, app, e, filepath.Join(dir, "home.scenra"))
	app.WaitFor("design >> text:Go", 5*time.Second)
	app.WaitFor("id:tab-screens-mobile", time.Second)
	// Both platforms are phones, so the tabs go by their folders.
	app.Find("id:sidebar-tabs >> role:tab mobile")
	if e.inside(filepath.Join(dir, "mobile", "x.scenra")) {
		t.Fatal("a file of the nested project is in its parent's")
	}
	if !e.Contains(filepath.Join(dir, "mobile", "x.scenra")) {
		t.Fatal("the editor does not hold the nested project's file")
	}
	app.Press("id:tab-screens-mobile")
	app.WaitUntil(5*time.Second, func() bool { return e.root.GetUntracked() == filepath.Join(dir, "mobile") })
	// The assistant still works in the folder opened.
	if e.folder.GetUntracked() != dir || e.project.GetUntracked() != "mobile" {
		t.Fatalf("folder %s, project %q", e.folder.GetUntracked(), e.project.GetUntracked())
	}
	app.WaitFor("id:files >> label:x", 5*time.Second)
	if app.Exists("id:files >> label:home") {
		t.Fatal("the sidebar still lists the parent's files")
	}
	app.Press("id:files >> label:x")
	// The parent's component draws, saying the nested project's messages
	// and the parent's.
	app.WaitFor("design >> text:Go", 5*time.Second)
	app.Find("design >> text:Hello")
	app.Find("design >> text:Own")
	// Switching back shows the file the folder's own project showed.
	app.Press("id:tab-screens")
	app.WaitUntil(5*time.Second, func() bool { return e.root.GetUntracked() == dir })
	app.WaitUntil(5*time.Second, func() bool { return e.shown().path == filepath.Join(dir, "home.scenra") })
	// Opening a file of the nested project switches to it.
	if err := e.OpenPath(filepath.Join(dir, "mobile", "x.scenra")); err != nil {
		t.Fatal(err)
	}
	app.WaitUntil(5*time.Second, func() bool {
		return e.project.GetUntracked() == "mobile" && e.shown().path == filepath.Join(dir, "mobile", "x.scenra")
	})
}

// platforms is a folder whose own project only shares its components and
// views with the screens of its desktop and mobile projects.
func platforms(t *testing.T) string {
	return folderOfFiles(t, map[string]string{
		"components/button.scenra": "component\ntext \"Go\"\n",
		"views/settings.scenra":    "design in=\"main#content\"\ntext \"Settings page\"\n",
		"desktop/main.scenra":      "design device=desktop\nbox class=\"flex-col\"\n  box outlet=content\n    text \"Welcome\"\n  end\n  box tap=\"open settings\"\n    use button\n  end\nend\n",
		"mobile/home.scenra":       "design\nuse button\n",
	})
}

func TestAFolderThatOnlySharesOpensOnItsScreens(t *testing.T) {
	dir := platforms(t)
	app, e := startEditor(t)
	if err := e.OpenPath(dir); err != nil {
		t.Fatal(err)
	}
	app.WaitUntil(5*time.Second, func() bool { return e.project.GetUntracked() == "desktop" })
	// The platforms go by their devices, and the shared kinds by theirs.
	tr := locales.For(e.cx)
	for _, label := range []string{tr.DesktopScreens(), tr.PhoneScreens(), tr.Views(), tr.Components()} {
		app.WaitFor("id:sidebar-tabs >> role:tab "+label, 5*time.Second)
	}
	app.WaitFor("id:files >> label:main", 5*time.Second)
	app.Press("id:files >> label:main")
	app.WaitFor("design >> text:Welcome", 5*time.Second)
	// A shared view fills the screen's outlet.
	app.Press("design >> text:Go")
	app.WaitFor("design >> text:Settings page", 5*time.Second)
	// The components list as files, and the views too.
	app.Press("id:tab-components")
	app.WaitFor("id:files >> label:button", 5*time.Second)
	app.Press("id:tab-views")
	app.WaitFor("id:files >> label:settings", 5*time.Second)
	if app.Exists("id:files >> label:button") {
		t.Fatal("the views tab lists the components")
	}
	// Choosing the view draws it in its host, a screen of desktop.
	app.Press("id:files >> label:settings")
	app.WaitFor("design >> text:Settings page", 5*time.Second)
	// Going back to desktop shows the screen it showed.
	app.Press("id:tab-screens-desktop")
	app.WaitUntil(5*time.Second, func() bool { return e.shown().path == filepath.Join(dir, "desktop", "main.scenra") })
}
