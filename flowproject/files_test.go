package flowproject

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
)

func TestProjectFilesInheritRootAssets(t *testing.T) {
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

	// A scan reads them as it reads the disk.
	given := fstest.MapFS{}
	for p, data := range files {
		given[p] = &fstest.MapFile{Data: data}
	}
	givenPics := Tree{Files: given}.Scan("design", nil).Assets
	diskPics := Disk.Scan(filepath.Join(repo, "design"), nil).Assets
	if !maps.EqualFunc(givenPics, diskPics, func(a, b Asset) bool {
		return string(a.Bytes()) == string(b.Bytes())
	}) {
		t.Fatalf("given pics %v != disk pics %v", givenPics, diskPics)
	}
}

// checkout is a repository holding a project in app, whose mobile folder
// is a project nested in it, beside files no scan of them reads.
func checkout(t *testing.T) string {
	return folderOfFiles(t, map[string]string{
		"README.md":                    "readme",
		"other/y.scenra":               "design\ntext \"Other\"\n",
		"app/home.scenra":              "design\nuse button\n",
		"app/flows/start.scenra":       "flow\n",
		"app/components/button.scenra": "component\ntext key=go\n",
		"app/locales/en.yaml":          "go: Go\nhi: Hello\n",
		"app/assets/logo.png":          "logo",
		"app/notes.txt":                "notes",
		"app/node_modules/x.scenra":    "design\n",
		"app/mobile/x.scenra":          "design\nuse button\ntext key=hi\ntext key=own\nimage src=\"assets/logo.png\"\n",
		"app/mobile/locales/en.yaml":   "own: Own\n",
		"app/mobile/tablet/t.scenra":   "design\n",
	})
}

func TestProjectFilesReadWhatAStillOfTheFileReads(t *testing.T) {
	root := checkout(t)
	files, err := ProjectFiles(root, "app/mobile/x.scenra")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"app/assets/logo.png", "app/components/button.scenra", "app/home.scenra", "app/locales/en.yaml",
		"app/mobile/locales/en.yaml", "app/mobile/tablet/t.scenra", "app/mobile/x.scenra",
	}
	if got := slices.Sorted(maps.Keys(files)); !slices.Equal(got, want) {
		t.Fatalf("files %v, want %v", got, want)
	}
	given := fstest.MapFS{}
	for p, data := range files {
		given[p] = &fstest.MapFile{Data: data}
	}
	p := Tree{Files: given}.Scan("app/mobile", nil)
	parts, pics, docs, nested := p.Parts, p.Assets, p.Designs, p.Nested
	p = Disk.Scan(filepath.Join(root, "app", "mobile"), nil)
	diskParts, diskPics, diskDocs, diskNested := p.Parts, p.Assets, p.Designs, p.Nested
	if !maps.EqualFunc(parts, diskParts, func(a, b flowfile.Part) bool { return a.Path == b.Path && len(a.UI) == len(b.UI) }) {
		t.Errorf("parts %v, from the folder %v", parts, diskParts)
	}
	if !maps.EqualFunc(pics, diskPics, func(a, b Asset) bool {
		return string(a.Bytes()) == string(b.Bytes()) && maps.Equal(a.Messages, b.Messages) && a.Err == b.Err && len(a.lent) == len(b.lent)
	}) {
		t.Errorf("pics %v, from the folder %v", pics, diskPics)
	}
	if !slices.Equal(slices.Sorted(maps.Keys(docs)), slices.Sorted(maps.Keys(diskDocs))) || !slices.Equal(nested, diskNested) {
		t.Errorf("designs %v and nested %v, from the folder %v and %v", docs, nested, diskDocs, diskNested)
	}
	if _, err := ProjectFiles(root, "../x.scenra"); err == nil {
		t.Error("a path outside root reads")
	}
}

// folderOfFiles is a temporary folder holding files, by their paths with slashes.
func folderOfFiles(t *testing.T, files map[string]string) string {
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
