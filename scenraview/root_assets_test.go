package scenraview

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestDesignProjectInheritsRootAssetsWithLocalPrecedence(t *testing.T) {
	outer := folderOfFiles(t, map[string]string{
		"assets/outside.png":                  "outside",
		"repo/assets/shared/hud/plate.png":    "root-plate",
		"repo/assets/icon.png":                "root-icon",
		"repo/assets/notes.txt":               "not-an-image",
		"repo/design/hud.scenra":              "design\nimage src=\"assets/shared/hud/plate.png\"\nimage src=\"assets/icon.png\"\n",
		"repo/design/assets/icon.png":         "local-icon",
		"repo/design/mobile/hud.scenra":       "design\nimage src=\"assets/shared/hud/plate.png\"\nimage src=\"assets/icon.png\"\n",
		"repo/design/mobile/assets/badge.png": "mobile-badge",
	})
	repo := filepath.Join(outer, "repo")
	design := filepath.Join(repo, "design")
	mobile := filepath.Join(design, "mobile")

	// design/ inherits repo/assets/ with design/assets/ taking precedence,
	// without escaping repo/.
	_, _, pics, cache, _, _ := tree{bound: repo}.scan(design, nil)
	if got := string(pics["assets/shared/hud/plate.png"].bytes()); got != "root-plate" {
		t.Fatalf("inherited plate = %q, want %q", got, "root-plate")
	}
	if got := string(pics["assets/icon.png"].bytes()); got != "local-icon" {
		t.Fatalf("overridden icon = %q, want %q", got, "local-icon")
	}
	if _, ok := pics["assets/outside.png"]; ok {
		t.Fatal("scan escaped repository root into outer/assets/")
	}
	if _, ok := pics["assets/notes.txt"]; ok {
		t.Fatal("non-image file in repo/assets/ was inherited")
	}

	// Opening design/ directly with bound=design does not escape to repo/assets/.
	_, _, bounded, _, _, _ := tree{bound: design}.scan(design, nil)
	if _, ok := bounded["assets/shared/hud/plate.png"]; ok {
		t.Fatal("bounded scan of design/ escaped into repo/assets/")
	}
	if got := string(bounded["assets/icon.png"].bytes()); got != "local-icon" {
		t.Fatalf("bounded local icon = %q, want %q", got, "local-icon")
	}

	// Nested platform project under design/ inherits both design/assets/ and repo/assets/.
	_, _, mobilePics, _, _, _ := tree{bound: repo}.scan(mobile, nil)
	if got := string(mobilePics["assets/shared/hud/plate.png"].bytes()); got != "root-plate" {
		t.Fatalf("mobile inherited plate = %q, want %q", got, "root-plate")
	}
	if got := string(mobilePics["assets/icon.png"].bytes()); got != "local-icon" {
		t.Fatalf("mobile inherited local icon = %q, want %q", got, "local-icon")
	}
	if got := string(mobilePics["assets/badge.png"].bytes()); got != "mobile-badge" {
		t.Fatalf("mobile own badge = %q, want %q", got, "mobile-badge")
	}

	// Rescan picks up modifications, additions and deletions in repo/assets/.
	platePath := filepath.Join(repo, "assets", "shared", "hud", "plate.png")
	if err := os.WriteFile(platePath, []byte("root-plate-v2"), 0o644); err != nil {
		t.Fatal(err)
	}
	addedPath := filepath.Join(repo, "assets", "shared", "hud", "new.png")
	if err := os.WriteFile(addedPath, []byte("new-asset"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, pics2, cache, _, _ := tree{bound: repo}.scan(design, cache)
	if got := string(pics2["assets/shared/hud/plate.png"].bytes()); got != "root-plate-v2" {
		t.Fatalf("rescanned plate = %q, want %q", got, "root-plate-v2")
	}
	if got := string(pics2["assets/shared/hud/new.png"].bytes()); got != "new-asset" {
		t.Fatalf("rescanned added asset = %q, want %q", got, "new-asset")
	}
	if sameAssets(pics, pics2) {
		t.Fatal("sameAssets reported unchanged after repo/assets/ update")
	}
	if err := os.Remove(addedPath); err != nil {
		t.Fatal(err)
	}
	_, _, pics3, _, _, _ := tree{bound: repo}.scan(design, cache)
	if _, ok := pics3["assets/shared/hud/new.png"]; ok {
		t.Fatal("deleted repo/assets/ file still present after rescan")
	}
}

func TestDesignNestedPlatformOnlyInheritsRootAssets(t *testing.T) {
	// design/ holds only nested platform folders and shared assets, with no
	// .scenra files directly at design/'s top.
	repo := folderOfFiles(t, map[string]string{
		"assets/plate.png":          "root-plate",
		"assets/icon.png":           "root-icon",
		"design/assets/icon.png":    "design-icon",
		"design/mobile/hud.scenra":  "design\nimage src=\"assets/plate.png\"\nimage src=\"assets/icon.png\"\n",
		"design/desktop/hud.scenra": "design device=desktop\nimage src=\"assets/plate.png\"\n",
	})
	mobile := filepath.Join(repo, "design", "mobile")
	_, _, pics, _, _, _ := tree{bound: repo}.scan(mobile, nil)
	if got := string(pics["assets/plate.png"].bytes()); got != "root-plate" {
		t.Fatalf("plate = %q, want %q", got, "root-plate")
	}
	if got := string(pics["assets/icon.png"].bytes()); got != "design-icon" {
		t.Fatalf("icon = %q, want %q", got, "design-icon")
	}
	for _, path := range []string{mobile, filepath.Join(mobile, "hud.scenra")} {
		got, err := Check(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "No problems found.") {
			t.Errorf("Check(%s):\n%s", path, got)
		}
	}
}

func TestCheckAndServerResolveInheritedRootAssets(t *testing.T) {
	repo := folderOfFiles(t, map[string]string{
		"assets/shared/hud/plate.png": "root-plate",
		"design/hud.scenra":           "design\nimage src=\"assets/shared/hud/plate.png\"\n",
		"design/mobile/hud.scenra":    "design\nimage src=\"assets/shared/hud/plate.png\"\n",
	})
	for _, path := range []string{
		repo,
		filepath.Join(repo, "design"),
		filepath.Join(repo, "design", "hud.scenra"),
		filepath.Join(repo, "design", "mobile"),
		filepath.Join(repo, "design", "mobile", "hud.scenra"),
	} {
		got, err := Check(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "No problems found.") {
			t.Errorf("Check(%s):\n%s", path, got)
		}
	}

	// Escaping with ../ is still rejected.
	badRepo := folderOfFiles(t, map[string]string{
		"assets/plate.png":  "root-plate",
		"design/hud.scenra": "design\nimage src=\"../assets/plate.png\"\n",
	})
	if got, err := Check(badRepo); err != nil || !strings.Contains(got, `put the picture in assets/`) {
		t.Errorf("Check with ../ path: %v\n%s", err, got)
	}

	// The editor and its MCP server view resolve repo/assets/ when opening repo.
	app, e := startEditor(t)
	if err := e.OpenPath(repo); err != nil {
		t.Fatal(err)
	}
	app.WaitUntil(5*time.Second, func() bool {
		return string(e.assets.GetUntracked()["assets/shared/hud/plate.png"].bytes()) == "root-plate"
	})
	if got := e.viewOf(); strings.Contains(got, "there is no") || strings.Contains(got, "assets/shared/hud/plate.png") {
		t.Fatalf("server view reported asset problem:\n%s", got)
	}
}

func TestProjectFilesAndStillInheritRootAssets(t *testing.T) {
	repo := folderOfFiles(t, map[string]string{
		"assets/shared/hud/plate.png": "root-plate",
		"assets/icon.png":             "root-icon",
		"design/assets/icon.png":      "local-icon",
		"design/hud.scenra":           "design\ntext \"HUD\"\nimage src=\"assets/shared/hud/plate.png\"\nimage src=\"assets/icon.png\"\n",
		"design/mobile/hud.scenra":    "design\ntext \"Mobile HUD\"\nimage src=\"assets/shared/hud/plate.png\"\nimage src=\"assets/icon.png\"\n",
	})

	// ProjectFiles from repo root includes inherited root assets and omits
	// shadowed root assets overridden by design/assets/.
	files, err := ProjectFiles(repo, "design/hud.scenra")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"assets/shared/hud/plate.png",
		"design/assets/icon.png",
		"design/hud.scenra",
		"design/mobile/hud.scenra",
	}
	if got := slices.Sorted(maps.Keys(files)); !slices.Equal(got, want) {
		t.Fatalf("ProjectFiles(design/hud.scenra) = %v, want %v", got, want)
	}

	// ProjectFiles for a nested platform project under design/ also includes
	// repo/assets/.
	mobileFiles, err := ProjectFiles(repo, "design/mobile/hud.scenra")
	if err != nil {
		t.Fatal(err)
	}
	if string(mobileFiles["assets/shared/hud/plate.png"]) != "root-plate" {
		t.Fatalf("mobile ProjectFiles missing root plate: %v", slices.Sorted(maps.Keys(mobileFiles)))
	}
	if string(mobileFiles["design/assets/icon.png"]) != "local-icon" {
		t.Fatalf("mobile ProjectFiles missing local icon: %v", slices.Sorted(maps.Keys(mobileFiles)))
	}

	// ProjectFiles rooted at design/ does not escape to repo/assets/.
	designOnly, err := ProjectFiles(filepath.Join(repo, "design"), "hud.scenra")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := designOnly["assets/shared/hud/plate.png"]; ok {
		t.Fatalf("ProjectFiles rooted at design/ escaped: %v", slices.Sorted(maps.Keys(designOnly)))
	}

	// Still resolves inherited root assets identically from Files and from disk.
	given := fstest.MapFS{}
	for p, data := range files {
		given[p] = &fstest.MapFile{Data: data}
	}
	_, _, givenPics, _, _, _ := tree{files: given}.scan("design", nil)
	_, _, diskPics, _, _, _ := scan(filepath.Join(repo, "design"), nil)
	if !maps.EqualFunc(givenPics, diskPics, func(a, b asset) bool {
		return string(a.bytes()) == string(b.bytes())
	}) {
		t.Fatalf("given pics %v != disk pics %v", givenPics, diskPics)
	}
	source := string(files["design/hud.scenra"])
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Children: []core.Node{
			Still{Source: source, Project: "design", Files: given, TestID: "given"},
			Still{Source: source, Project: filepath.Join(repo, "design"), TestID: "disk"},
		}}
	})
	for _, id := range []string{"given", "disk"} {
		app.WaitFor("id:"+id+" >> text:HUD", 5*time.Second)
	}
	if g, d := app.Find("id:given").Frame.Size, app.Find("id:disk").Frame.Size; g != d {
		t.Fatalf("Still drawn from files at %v, from disk at %v", g, d)
	}
}
