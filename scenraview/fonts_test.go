package scenraview

import (
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

func TestFontRegistrationDeduplication(t *testing.T) {
	var registered []string
	reg := fontRegistry{
		register: func(_ *core.Scope, data []byte) error {
			registered = append(registered, string(data))
			return nil
		},
	}

	pics := flowproject.Assets{
		"assets/fonts/a.ttf":     {Data: []byte("font-a")},
		"assets/fonts/b.otf":     {Data: []byte("font-b")},
		"assets/fonts/copy.ttf":  {Data: []byte("font-a")}, // identical content
		"assets/fonts/empty.ttf": {Data: nil},
		"assets/icon.png":        {Data: []byte("png-bytes")},
	}
	reg.registerAll(nil, pics)
	if !slices.Equal(registered, []string{"font-a", "font-b"}) {
		t.Fatalf("first registerAll = %v, want [font-a font-b]", registered)
	}

	// Calling again with the same assets registers nothing new.
	reg.registerAll(nil, pics)
	if len(registered) != 2 {
		t.Fatalf("second registerAll re-registered fonts: %v", registered)
	}

	// Updating a font file's content registers the new bytes once.
	pics["assets/fonts/a.ttf"] = flowproject.Asset{Data: []byte("font-a-v2")}
	reg.registerAll(nil, pics)
	if !slices.Equal(registered, []string{"font-a", "font-b", "font-a-v2"}) {
		t.Fatalf("updated registerAll = %v, want [font-a font-b font-a-v2]", registered)
	}
}

func TestEditorAndStillRegisterProjectFontsWithDeduplication(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	orig := projectFonts.register
	projectFonts.mu.Lock()
	origSeen := projectFonts.seen
	projectFonts.seen = nil
	projectFonts.register = func(_ *core.Scope, data []byte) error {
		mu.Lock()
		calls = append(calls, string(data))
		mu.Unlock()
		return nil
	}
	projectFonts.mu.Unlock()
	t.Cleanup(func() {
		projectFonts.mu.Lock()
		projectFonts.seen = origSeen
		projectFonts.register = orig
		projectFonts.mu.Unlock()
	})
	snapshot := func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(calls)
	}

	repo := folderOfFiles(t, map[string]string{
		"assets/fonts/NotoSerifSC.otf": "root-serif-bytes",
		"design/assets/fonts/Mono.ttf": "local-mono-bytes",
		"design/hud.scenra":            "design\ntext \"HUD\" class=\"font-serif\"\n",
	})

	// Editor scans and registers both inherited and local fonts once.
	app, e := startEditor(t)
	if err := e.OpenPath(repo); err != nil {
		t.Fatal(err)
	}
	app.WaitUntil(5*time.Second, func() bool {
		return len(snapshot()) == 2
	})
	if got := snapshot(); !slices.Equal(got, []string{"local-mono-bytes", "root-serif-bytes"}) {
		t.Fatalf("editor registered %v, want [local-mono-bytes root-serif-bytes]", got)
	}

	// A rescan with unchanged fonts does not re-register them.
	e.readFolder(repo)
	if got := snapshot(); len(got) != 2 {
		t.Fatalf("editor rescan re-registered fonts: %v", got)
	}

	// Still drawing the same project does not re-register already-seen fonts,
	// and registers any new font from Files.
	files, err := ProjectFiles(repo, "design/hud.scenra")
	if err != nil {
		t.Fatal(err)
	}
	given := fstest.MapFS{}
	for p, data := range files {
		given[p] = &fstest.MapFile{Data: data}
	}
	given["design/assets/fonts/Extra.otf"] = &fstest.MapFile{Data: []byte("still-extra-bytes")}
	source := string(files["design/hud.scenra"])
	stillApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Still{Source: source, Project: "design", Files: given, TestID: "still"}
	})
	stillApp.WaitFor("id:still >> text:HUD", 5*time.Second)
	stillApp.WaitUntil(5*time.Second, func() bool {
		return len(snapshot()) == 3
	})
	if got := snapshot(); !slices.Equal(got, []string{"local-mono-bytes", "root-serif-bytes", "still-extra-bytes"}) {
		t.Fatalf("Still registered %v, want [local-mono-bytes root-serif-bytes still-extra-bytes]", got)
	}
}

func TestVariablesFontResolution(t *testing.T) {
	const varsYAML = "variables:\n  font-sans: Inter\n  font-serif: Noto Serif SC\n  font-mono: JetBrains Mono\n  font-display: Cinzel Decorative\n"
	const screenSrc = "design\ntext \"Sans\" class=\"font-sans\"\ntext \"Serif\" class=\"font-serif\"\ntext \"Mono\" class=\"font-mono\"\ntext \"Display\" class=\"font-(--font-display)\"\ntext \"SerifToken\" class=\"font-(--font-serif)\"\n"
	dir := folderOfFiles(t, map[string]string{
		"variables.yaml": varsYAML,
		"home.scenra":    screenSrc,
	})

	vars, err := flowfile.ParseVariables([]byte(varsYAML))
	if err != nil {
		t.Fatal(err)
	}

	// themeOf configures Sans, Mono, Tokens and Tailwind font families.
	theme := themeOf(vars, nil)
	if theme.Sans != "Inter" || theme.Mono != "JetBrains Mono" {
		t.Fatalf("theme Sans=%q Mono=%q", theme.Sans, theme.Mono)
	}
	if theme.Tokens["font-serif"] != "Noto Serif SC" || theme.Tokens["font-display"] != "Cinzel Decorative" {
		t.Fatalf("theme Tokens = %v", theme.Tokens)
	}
	if theme.Tailwind == nil {
		t.Fatal("theme.Tailwind is nil, want fontFamily extension")
	}

	// Rendered texts resolve font-sans, font-serif, font-mono, and font-(--name)
	// to the configured font families.
	app, e := startEditor(t)
	openPath(t, app, e, filepath.Join(dir, "home.scenra"))
	app.WaitFor("design >> text:SerifToken", 5*time.Second)

	wantFonts := map[string]string{
		"element-0/0": "Inter",
		"element-0/1": "Noto Serif SC",
		"element-0/2": "JetBrains Mono",
		"element-0/3": "Cinzel Decorative",
		"element-0/4": "Noto Serif SC",
	}
	for id, want := range wantFonts {
		if got := app.Find("id:" + id).TextStyle.Font.Family; got != want {
			t.Errorf("%s FontFamily = %q, want %q", id, got, want)
		}
	}
}
