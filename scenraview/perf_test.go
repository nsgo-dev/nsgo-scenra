package scenraview

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

func TestReadFolderReusesScanCacheAndPreservesAssetIdentity(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "assets", "models", "hero", "turntable"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.scenra"), []byte("design\nimage \"Hero\" src=\"assets/hero.png\" class=\"w-32 h-24\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "hero.png"), encodeTestPNG(t, 64, 48), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "models", "hero", "turntable", "frame_001.png"), encodeTestPNG(t, 64, 48), 0o644); err != nil {
		t.Fatal(err)
	}

	var e *Editor
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		e = New(cx, Options{Folder: dir})
		return Workspace{Editor: e}
	})
	app.WaitUntil(5*time.Second, func() bool {
		return e.assets.GetUntracked()["assets/hero.png"].Present()
	})

	var firstPtr *byte
	var secondPtr *byte
	var frame flowproject.Asset
	app.Post(func() {
		b1 := e.assets.GetUntracked()["assets/hero.png"].Bytes()
		firstPtr = &b1[0]
		_, _, _, pics := e.readFolder(dir)
		b2 := pics["assets/hero.png"].Bytes()
		secondPtr = &b2[0]
		frame = pics["assets/models/hero/turntable/frame_001.png"]
	})
	app.Settle()

	if firstPtr == nil || firstPtr != secondPtr {
		t.Fatalf("readFolder did not preserve asset byte slice identity")
	}
	// Its bytes now are the file's as it has since become, unless they
	// were read before.
	if err := os.WriteFile(filepath.Join(dir, "assets", "models", "hero", "turntable", "frame_001.png"), []byte("later"), 0o644); err != nil {
		t.Fatal(err)
	}
	if string(frame.Bytes()) != "later" {
		t.Fatalf("readFolder unexpectedly loaded unreferenced turntable frame bytes")
	}
}

func TestUnrelatedAssetChurnDoesNotInvalidateDesignLook(t *testing.T) {
	f, err := flowfile.Parse("design\nuse card\nimage \"Hero\" src=\"assets/hero.gif\" class=\"w-40 h-32\"\n")
	if err != nil {
		t.Fatal(err)
	}
	cardPart := flowfile.Part{
		Path: "components/card.scenra",
		UI: []flowfile.Element{
			{Kind: "image", Attrs: map[string]string{"src": "assets/card.png"}},
		},
		Variants: []flowfile.Variant{
			{ID: "alt", Attrs: map[string]string{"img.src": "assets/card-alt.png"}},
		},
	}
	unusedPart := flowfile.Part{
		Path: "components/unused.scenra",
		UI:   []flowfile.Element{{Kind: "text", Text: "v1"}},
	}
	partsA := flowproject.Components{"card": cardPart, "unused": unusedPart}
	t0 := time.Unix(1000, 0)
	t1 := time.Unix(2000, 0)
	assetsA := flowproject.Assets{
		"assets/hero.gif":     {Stamp: flowproject.Stamp{Size: 100, Mod: t0}},
		"assets/card.png":     {Stamp: flowproject.Stamp{Size: 50, Mod: t0}},
		"assets/card-alt.png": {Stamp: flowproject.Stamp{Size: 60, Mod: t0}},
	}
	dsA := flowproject.Designs{"other": {Kind: flowfile.Design}}

	makeLook := func(parts flowproject.Components, pics flowproject.Assets, ds flowproject.Designs) lookOf {
		return lookOf{
			text:    f.Format(),
			name:    "main",
			doc:     f,
			parts:   parts,
			assets:  pics,
			designs: ds,
			deps:    collectLookDeps("main", f, parts, ds, nil),
		}
	}

	base := makeLook(partsA, assetsA, dsA)

	// Adding an unreferenced Kiln turntable frame must not invalidate look.
	assetsChurn := flowproject.Assets{
		"assets/hero.gif":                        {Stamp: flowproject.Stamp{Size: 100, Mod: t0}},
		"assets/card.png":                        {Stamp: flowproject.Stamp{Size: 50, Mod: t0}},
		"assets/card-alt.png":                    {Stamp: flowproject.Stamp{Size: 60, Mod: t0}},
		"assets/models/hero/turntable/f_001.png": {Stamp: flowproject.Stamp{Size: 999, Mod: t1}},
	}
	if !sameLook(base, makeLook(partsA, assetsChurn, dsA)) {
		t.Fatalf("unrelated turntable frame invalidated design look")
	}

	// Changing an unused component or unrelated design must not invalidate look.
	partsChurn := flowproject.Components{
		"card":   cardPart,
		"unused": {Path: "components/unused.scenra", UI: []flowfile.Element{{Kind: "text", Text: "v2"}}},
	}
	dsChurn := flowproject.Designs{"other": {Kind: flowfile.Design, Screens: []flowfile.Screen{{ID: "s1"}}}}
	if !sameLook(base, makeLook(partsChurn, assetsChurn, dsChurn)) {
		t.Fatalf("unrelated component or design invalidated design look")
	}

	// Updating a referenced image (direct or via variant) must invalidate look.
	assetsHeroUpdated := flowproject.Assets{
		"assets/hero.gif":     {Stamp: flowproject.Stamp{Size: 200, Mod: t1}},
		"assets/card.png":     {Stamp: flowproject.Stamp{Size: 50, Mod: t0}},
		"assets/card-alt.png": {Stamp: flowproject.Stamp{Size: 60, Mod: t0}},
	}
	if sameLook(base, makeLook(partsA, assetsHeroUpdated, dsA)) {
		t.Fatalf("updating referenced hero.gif failed to invalidate design look")
	}

	assetsVariantUpdated := flowproject.Assets{
		"assets/hero.gif":     {Stamp: flowproject.Stamp{Size: 100, Mod: t0}},
		"assets/card.png":     {Stamp: flowproject.Stamp{Size: 50, Mod: t0}},
		"assets/card-alt.png": {Stamp: flowproject.Stamp{Size: 99, Mod: t1}},
	}
	if sameLook(base, makeLook(partsA, assetsVariantUpdated, dsA)) {
		t.Fatalf("updating variant-referenced asset failed to invalidate design look")
	}
}

func TestUnseenImageLaysOutWithoutReadingAssetBytes(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "hero.png"), encodeTestPNG(t, 128, 96), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := flowfile.Parse("design width=320 height=240\nimage \"Hero\" src=\"assets/hero.png\" class=\"w-32 h-24\"\n")
	if err != nil {
		t.Fatal(err)
	}
	p := flowproject.Disk.Scan(dir, nil)
	parts, pics := p.Parts, p.Assets

	var sel selection
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		sel = stillSelection(cx, f.Screens, parts, pics)
		sel.unseen = true
		sel.origins = []core.Point{{}}
		return unseen("test-unseen", []core.Node{screenView(cx, f, 0, sel)})
	})
	app.Settle()

	fr, ok := sel.frames["0/0"]
	if !ok {
		t.Fatalf("expected unseen image to report layout frame")
	}
	if fr.Size.Width != 128 || fr.Size.Height != 96 {
		t.Fatalf("unseen image size = %v, want 128x96", fr.Size)
	}
	// Its bytes now are the file's as it has since become, unless they
	// were read before.
	if err := os.WriteFile(filepath.Join(dir, "assets", "hero.png"), []byte("later"), 0o644); err != nil {
		t.Fatal(err)
	}
	if string(pics["assets/hero.png"].Bytes()) != "later" {
		t.Fatalf("unseen layout unexpectedly read image bytes from disk")
	}
}
