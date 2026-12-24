package flowproject

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFontAssetDiscoveryAndInheritance(t *testing.T) {
	outer := folderOfFiles(t, map[string]string{
		"assets/fonts/outside.ttf":              "outside-font",
		"repo/assets/fonts/NotoSerifSC.otf":     "root-serif",
		"repo/assets/fonts/Display.TTF":         "root-display",
		"repo/assets/fonts/sub/Gothic.otf":      "root-gothic",
		"repo/assets/fonts/README.txt":          "not-a-font",
		"repo/assets/loose.ttf":                 "not-in-fonts-dir",
		"repo/design/hud.scenra":                "design\ntext \"Title\" class=\"font-serif\"\n",
		"repo/design/assets/fonts/Display.TTF":  "design-display",
		"repo/design/assets/fonts/empty.ttf":    "",
		"repo/design/mobile/hud.scenra":         "design\ntext \"Mobile\" class=\"font-serif\"\n",
		"repo/design/mobile/assets/fonts/m.ttf": "mobile-font",
	})
	repo := filepath.Join(outer, "repo")
	design := filepath.Join(repo, "design")
	mobile := filepath.Join(design, "mobile")

	p := Tree{Bound: repo}.Scan(design, nil)
	pics, cache := p.Assets, p.Cache
	if got := string(pics["assets/fonts/NotoSerifSC.otf"].Data); got != "root-serif" {
		t.Fatalf("inherited serif = %q, want %q", got, "root-serif")
	}
	if got := string(pics["assets/fonts/sub/Gothic.otf"].Data); got != "root-gothic" {
		t.Fatalf("inherited nested gothic = %q, want %q", got, "root-gothic")
	}
	if got := string(pics["assets/fonts/Display.TTF"].Data); got != "design-display" {
		t.Fatalf("overridden display = %q, want %q", got, "design-display")
	}
	for _, excluded := range []string{
		"assets/fonts/outside.ttf",
		"assets/fonts/README.txt",
		"assets/loose.ttf",
		"assets/fonts/empty.ttf",
	} {
		if _, ok := pics[excluded]; ok {
			t.Errorf("unexpected asset %q in scan", excluded)
		}
	}

	// Opening design/ directly with bound=design does not escape to repo/assets/fonts/.
	bounded := Tree{Bound: design}.Scan(design, nil).Assets
	if _, ok := bounded["assets/fonts/NotoSerifSC.otf"]; ok {
		t.Fatal("bounded scan of design/ escaped into repo/assets/fonts/")
	}
	if got := string(bounded["assets/fonts/Display.TTF"].Data); got != "design-display" {
		t.Fatalf("bounded local display = %q, want %q", got, "design-display")
	}

	// Nested platform inherits both parent design/assets/fonts/ and repo/assets/fonts/.
	mobilePics := Tree{Bound: repo}.Scan(mobile, nil).Assets
	if got := string(mobilePics["assets/fonts/NotoSerifSC.otf"].Data); got != "root-serif" {
		t.Fatalf("mobile inherited root serif = %q, want %q", got, "root-serif")
	}
	if got := string(mobilePics["assets/fonts/Display.TTF"].Data); got != "design-display" {
		t.Fatalf("mobile inherited design display = %q, want %q", got, "design-display")
	}
	if got := string(mobilePics["assets/fonts/m.ttf"].Data); got != "mobile-font" {
		t.Fatalf("mobile own font = %q, want %q", got, "mobile-font")
	}

	// Rescan picks up font modifications, additions and deletions.
	serifPath := filepath.Join(repo, "assets", "fonts", "NotoSerifSC.otf")
	if err := os.WriteFile(serifPath, []byte("root-serif-v2"), 0o644); err != nil {
		t.Fatal(err)
	}
	addedPath := filepath.Join(repo, "assets", "fonts", "Added.otf")
	if err := os.WriteFile(addedPath, []byte("added-font"), 0o644); err != nil {
		t.Fatal(err)
	}
	p = Tree{Bound: repo}.Scan(design, cache)
	pics2, cache := p.Assets, p.Cache
	if got := string(pics2["assets/fonts/NotoSerifSC.otf"].Data); got != "root-serif-v2" {
		t.Fatalf("rescanned serif = %q, want %q", got, "root-serif-v2")
	}
	if got := string(pics2["assets/fonts/Added.otf"].Data); got != "added-font" {
		t.Fatalf("rescanned added font = %q, want %q", got, "added-font")
	}
	if err := os.Remove(addedPath); err != nil {
		t.Fatal(err)
	}
	pics3 := Tree{Bound: repo}.Scan(design, cache).Assets
	if _, ok := pics3["assets/fonts/Added.otf"]; ok {
		t.Fatal("deleted font still present after rescan")
	}

	// ProjectFiles includes project and inherited fonts and omits shadowed root fonts.
	files, err := ProjectFiles(repo, "design/hud.scenra")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"assets/fonts/NotoSerifSC.otf",
		"assets/fonts/sub/Gothic.otf",
		"design/assets/fonts/Display.TTF",
		"design/hud.scenra",
		"design/mobile/hud.scenra",
	}
	if got := slices.Sorted(maps.Keys(files)); !slices.Equal(got, want) {
		t.Fatalf("ProjectFiles(design/hud.scenra) = %v, want %v", got, want)
	}
	if _, ok := files["assets/fonts/Display.TTF"]; ok {
		t.Fatal("shadowed root font should be omitted from ProjectFiles")
	}
}

func TestProjectsListsNestedProjectsDeep(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"home.scenra":                "design\n",
		"mobile/x.scenra":            "design\n",
		"mobile/watch/w.scenra":      "design\n",
		"mobile/components/c.scenra": "component\ntext \"C\"\n",
		"components/nested/x.scenra": "component\ntext \"Stray\"\n",
		"node_modules/pkg/y.scenra":  "design\n",
	})
	if got := Disk.ProjectsIn(dir); !slices.Equal(got, []string{"mobile", "mobile/watch"}) {
		t.Fatalf("projects %v", got)
	}
	if sub, ok := Disk.ProjectHolding(dir, filepath.Join(dir, "mobile", "watch", "w.scenra")); !ok || sub != "mobile/watch" {
		t.Fatalf("holding %q %v", sub, ok)
	}
}

func TestLazyAssetBlobSkipsUnreferencedFilesAndPreservesSliceIdentity(t *testing.T) {
	dir := t.TempDir()
	mustWrite := func(rel string, data []byte) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("main.scenra", []byte("design\nimage \"Hero\" src=\"assets/hero.png\" class=\"w-32 h-24\"\n"))
	mustWrite("assets/hero.png", encodeTestPNG(t, 64, 48))
	for i := 1; i <= 5; i++ {
		mustWrite(fmt.Sprintf("assets/models/hero/turntable/frame_%03d.png", i), encodeTestPNG(t, 128, 96))
	}

	p := Disk.Scan(dir, nil)
	pics, cache := p.Assets, p.Cache
	hero := pics["assets/hero.png"]
	frame1 := pics["assets/models/hero/turntable/frame_001.png"]
	if !hero.Present() || !frame1.Present() {
		t.Fatalf("expected scanned assets to be present")
	}
	if hero.blob == nil || hero.blob.data != nil {
		t.Fatalf("expected hero.png to remain unloaded before first read")
	}
	if frame1.blob == nil || frame1.blob.data != nil {
		t.Fatalf("expected unreferenced turntable frame to remain unloaded")
	}

	b1 := hero.Bytes()
	if len(b1) == 0 {
		t.Fatalf("expected hero.png bytes to load on demand")
	}
	if frame1.blob.data != nil {
		t.Fatalf("reading hero.png must not load unreferenced turntable frames")
	}

	pics2 := Disk.Scan(dir, cache).Assets
	b2 := pics2["assets/hero.png"].Bytes()
	if &b1[0] != &b2[0] {
		t.Fatalf("rescan did not preserve byte slice identity for unchanged asset")
	}
	if pics2["assets/models/hero/turntable/frame_001.png"].blob.data != nil {
		t.Fatalf("rescan must not load unreferenced turntable frames")
	}
}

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
	p := Tree{Bound: repo}.Scan(design, nil)
	pics, cache := p.Assets, p.Cache
	if got := string(pics["assets/shared/hud/plate.png"].Bytes()); got != "root-plate" {
		t.Fatalf("inherited plate = %q, want %q", got, "root-plate")
	}
	if got := string(pics["assets/icon.png"].Bytes()); got != "local-icon" {
		t.Fatalf("overridden icon = %q, want %q", got, "local-icon")
	}
	if _, ok := pics["assets/outside.png"]; ok {
		t.Fatal("scan escaped repository root into outer/assets/")
	}
	if _, ok := pics["assets/notes.txt"]; ok {
		t.Fatal("non-image file in repo/assets/ was inherited")
	}

	// Opening design/ directly with bound=design does not escape to repo/assets/.
	bounded := Tree{Bound: design}.Scan(design, nil).Assets
	if _, ok := bounded["assets/shared/hud/plate.png"]; ok {
		t.Fatal("bounded scan of design/ escaped into repo/assets/")
	}
	if got := string(bounded["assets/icon.png"].Bytes()); got != "local-icon" {
		t.Fatalf("bounded local icon = %q, want %q", got, "local-icon")
	}

	// Nested platform project under design/ inherits both design/assets/ and repo/assets/.
	mobilePics := Tree{Bound: repo}.Scan(mobile, nil).Assets
	if got := string(mobilePics["assets/shared/hud/plate.png"].Bytes()); got != "root-plate" {
		t.Fatalf("mobile inherited plate = %q, want %q", got, "root-plate")
	}
	if got := string(mobilePics["assets/icon.png"].Bytes()); got != "local-icon" {
		t.Fatalf("mobile inherited local icon = %q, want %q", got, "local-icon")
	}
	if got := string(mobilePics["assets/badge.png"].Bytes()); got != "mobile-badge" {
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
	p = Tree{Bound: repo}.Scan(design, cache)
	pics2, cache := p.Assets, p.Cache
	if got := string(pics2["assets/shared/hud/plate.png"].Bytes()); got != "root-plate-v2" {
		t.Fatalf("rescanned plate = %q, want %q", got, "root-plate-v2")
	}
	if got := string(pics2["assets/shared/hud/new.png"].Bytes()); got != "new-asset" {
		t.Fatalf("rescanned added asset = %q, want %q", got, "new-asset")
	}
	if pics.Same(pics2) {
		t.Fatal("the assets are the same after repo/assets/ update")
	}
	if err := os.Remove(addedPath); err != nil {
		t.Fatal(err)
	}
	pics3 := Tree{Bound: repo}.Scan(design, cache).Assets
	if _, ok := pics3["assets/shared/hud/new.png"]; ok {
		t.Fatal("deleted repo/assets/ file still present after rescan")
	}
}
