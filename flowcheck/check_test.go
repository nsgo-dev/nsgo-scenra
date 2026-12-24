package flowcheck

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

func TestCheckTellsTheProblemsWithoutAnEditor(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"home.scenra":            "design\nbox\n  text \"Go\" tap=\"open nowhere\" class=\"text-glow\"\n  use card\n  image src=\"assets/logo.png\"\nend\n",
		"settings.scenra":        "design\nbox\n  text \"Back\" tap=\"open gone\"\nend\n",
		"flows/broken.scenra":    "flow\nnode a \"A\nnode b\n",
		"views/old/stray.scenra": "design\ntext \"Stray\"\n",
		"components/tab.scenra":  "component\ntext \"Tab\" note=\"Make it larger\"\n",
	})
	all, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`home.scenra: tap "open nowhere": there is no design nowhere`,
		`settings.scenra: tap "open gone"`,
		"flows/broken.scenra: line ",
		"- views/old/stray.scenra\n",
		`home.scenra: use "card": there is no components/card.scenra`,
		`home.scenra: src "assets/logo.png": there is no assets/logo.png`,
		"home.scenra: text-glow",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("no %q in:\n%s", want, all)
		}
	}
	// What the user sees in an editor is not told.
	if strings.Contains(all, "Make it larger") || strings.Contains(all, "The user") {
		t.Errorf("the check tells of the editor:\n%s", all)
	}
	// A file tells only its own problems, its project's files counting.
	one, err := Check(filepath.Join(dir, "settings.scenra"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(one, `settings.scenra: tap "open gone"`) || strings.Contains(one, "home.scenra") || strings.Contains(one, "broken") {
		t.Errorf("the file's check:\n%s", one)
	}
	clean, err := Check(filepath.Join(dir, "components", "tab.scenra"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(clean, "components/tab.scenra of the project in "+dir) || !strings.HasSuffix(clean, "No problems found.\n") {
		t.Errorf("the component's check:\n%s", clean)
	}
	// A folder without a project of its own checks its design folder's.
	repo := folderOfFiles(t, map[string]string{"design/home.scenra": "design\ntext \"Home\"\n"})
	if got, err := Check(repo); err != nil || !strings.Contains(got, "project is in "+filepath.Join(repo, "design")) || !strings.HasSuffix(got, "No problems found.\n") {
		t.Errorf("the repository's check: %v\n%s", err, got)
	}
	if _, err := Check(filepath.Join(dir, "missing.scenra")); err == nil {
		t.Error("a missing file checked")
	}
}

func TestExamplesHaveNoProblems(t *testing.T) {
	if got, found, err := Checked("../examples/coffee-shop"); err != nil || found {
		t.Errorf("%v\n%s", err, got)
	}
}

func TestCheckKnowsTheVariablesFonts(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"variables.yaml": "variables:\n  font-sans: Inter\n  font-serif: Noto Serif SC\n  font-mono: JetBrains Mono\n  font-display: Cinzel Decorative\n",
		"home.scenra":    "design\ntext \"Sans\" class=\"font-sans\"\ntext \"Serif\" class=\"font-serif\"\ntext \"Mono\" class=\"font-mono\"\ntext \"Display\" class=\"font-(--font-display)\"\ntext \"SerifToken\" class=\"font-(--font-serif)\"\n",
	})
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "No problems found.") {
		t.Fatalf("the check flags font classes:\n%s", got)
	}
}

func TestCheckKnowsTheClassesPlacingPictures(t *testing.T) {
	classes := []string{
		"object-cover", "object-contain", "object-fill", "object-none", "object-scale-down",
		"object-center", "object-top", "object-bottom", "object-left", "object-right",
		"object-top-left", "object-top-right", "object-bottom-left", "object-bottom-right", "object-[25%_75%]",
	}
	var b strings.Builder
	b.WriteString("design\n")
	for _, class := range classes {
		b.WriteString("image \"Scene\" src=\"assets/bg.png\" class=\"w-64 h-32 " + class + "\"\n")
	}
	dir := folderOfFiles(t, map[string]string{"scene.scenra": b.String(), "assets/bg.png": "picture"})
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "No problems found.") {
		t.Fatalf("the check flags object-* classes:\n%s", got)
	}
	bad := folderOfFiles(t, map[string]string{"bad.scenra": "design\nbox class=\"object-bogus\"\nend\n"})
	if got, _ := Check(bad); !strings.Contains(got, "bad.scenra: object-bogus\n") {
		t.Fatalf("the check knows object-bogus:\n%s", got)
	}
}

func TestCheckTellsOfMessagesAndCatalogs(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"home.scenra":            "design\ntext key=hi\ntext key=gone\nuse card title.key=bye\n",
		"components/card.scenra": "component\ntext key=hi name=title\nvariant other title.key=late\n",
		"locales/en.yaml":        "hi: Hello\nbye: Bye\nlate: Late\n",
		"locales/zh-Hans.yaml":   "hi: 你好\n",
		"locales/pt-br.yaml":     "hi: Olá\n",
		"locales/fr.yaml":        "- x\n",
	})
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"home.scenra: key=gone: no message in locales/en.yaml, locales/zh-Hans.yaml",
		"home.scenra: key=bye: no message in locales/zh-Hans.yaml",
		"components/card.scenra: key=late: no message in locales/zh-Hans.yaml",
		"locales/pt-br.yaml is not named by a canonical BCP 47 tag; name it locales/pt-BR.yaml",
		"locales/fr.yaml: want a mapping",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "key=hi") {
		t.Errorf("a key every catalog has:\n%s", got)
	}
	bare := folderOfFiles(t, map[string]string{"home.scenra": "design\ntext key=hi\n"})
	if got, _ := Check(bare); !strings.Contains(got, "key=hi: there are no catalogs; write the messages in locales/, such as locales/en.yaml") {
		t.Errorf("without catalogs:\n%s", got)
	}
}

func TestCheckTellsOfNamesTheCatalogsLack(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"home.scenra":          "design key=home\n",
		"flows/pay.scenra":     "flow key=pay\nnode a\n",
		"locales/en.yaml":      "home: Home\npay: Pay\n",
		"locales/zh-Hans.yaml": "pay: 付款\n",
	})
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "home.scenra: key=home: no message in locales/zh-Hans.yaml") || strings.Contains(got, "key=pay") {
		t.Fatalf("check says:\n%s", got)
	}
}

func TestCheckReportsInvalidMask(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"bad-range.scenra":        "design\nbox mask=\"bottom 120%\"\nend\n",
		"bad-angle.scenra":        "design\nimage \"Skill\" src=\"assets/skill.png\" mask=\"sweep-cw 400deg\"\n",
		"bad-override.scenra":     "design\nuse badge label.mask=\"bottom 50%\"\n",
		"components/badge.scenra": "component\ntext \"Hi\" name=label\n",
	})
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`bad-range.scenra: line 2:`,
		`out of range`,
		`bad-angle.scenra: line 2:`,
		`bad-override.scenra: use "badge": label.mask="bottom 50%" sets the mask of label, a text, which only boxes and images take`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
}

func TestCheckReportsModelsThatCannotDraw(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"assets/mug.cad.yaml":       "parts: []\n",
		"assets/mug.yaml":           "parts: []\n",
		"assets/walk.cutscene.yaml": "version: 2\n",
		"fine.scenra":               "design\nmodel \"Mug\" src=assets/mug.cad.yaml anim=assets/walk.cutscene.yaml\nmodel \"Later\"\n",
		"missing.scenra":            "design\nmodel \"Mug\" src=assets/gone.glb anim=assets/missing.cutscene.yaml\n",
		"kind.scenra":               "design\nmodel \"Mug\" src=assets/mug.yaml anim=assets/mug.yaml\n",
		"remote.scenra":             "design\nmodel \"Mug\" src=https://example.com/mug.glb\n",
	})
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`missing.scenra: model src "assets/gone.glb": there is no assets/gone.glb`,
		`missing.scenra: model anim "assets/missing.cutscene.yaml": there is no assets/missing.cutscene.yaml`,
		`kind.scenra: model src "assets/mug.yaml": put the model in assets/, as a file ending in .cad.yaml, .sculpt.yaml, .assembly.yaml, .scene.yaml, .glb, .gltf, .obj, .stl, and name it there`,
		`kind.scenra: model anim "assets/mug.yaml": put the cutscene in assets/, as a file ending in .cutscene.yaml, and name it there`,
		`remote.scenra: model src "https://example.com/mug.glb": put the model in assets/`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "fine.scenra") {
		t.Errorf("a model drawing a file of the project has problems:\n%s", got)
	}
}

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
	p := flowproject.Disk.Scan(dir, nil)
	files, parts, pics, nested := p.Files, p.Parts, p.Assets, p.Nested
	if !slices.Equal(nested, []string{"mobile"}) || slices.ContainsFunc(files, func(en flowproject.Entry) bool { return strings.HasPrefix(en.Path, "mobile/") }) {
		t.Fatalf("files %v, nested %v", files, nested)
	}
	if _, ok := pics["locales/en.yaml"]; !ok {
		t.Fatalf("pics %v", pics)
	}
	mobile := filepath.Join(dir, "mobile")
	p = flowproject.Disk.Scan(mobile, nil)
	parts, pics = p.Parts, p.Assets
	if parts["button"].Path != "../components/button.scenra" {
		t.Fatalf("parts %v", parts)
	}
	if msgs := pics.Messages("en"); msgs["own"] != "Own" || msgs["hi"] != "Hello" {
		t.Fatalf("messages %v", msgs)
	}
	if string(pics["assets/logo.png"].Bytes()) != "logo" {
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

func TestNestedProjectsShareTheViewsOfTheirParent(t *testing.T) {
	dir := platforms(t)
	p := flowproject.Disk.Scan(dir, nil)
	docs, nested := p.Designs, p.Nested
	if _, ok := docs["main"]; !ok || !slices.Equal(nested, []string{"desktop", "mobile"}) {
		t.Fatalf("the parent does not see the screens its views fill: %v %v", slices.Collect(maps.Keys(docs)), nested)
	}
	p = flowproject.Disk.Scan(filepath.Join(dir, "desktop"), nil)
	parts, docs := p.Parts, p.Designs
	if _, ok := docs["settings"]; !ok || parts["settings"].Path != "../views/settings.scenra" {
		t.Fatalf("desktop does not share the views: %v", parts)
	}
	for _, path := range []string{dir, filepath.Join(dir, "desktop"), filepath.Join(dir, "views", "settings.scenra")} {
		if got, _ := Check(path); !strings.Contains(got, "No problems found.") {
			t.Errorf("%s:\n%s", path, got)
		}
	}
}

func TestANestedProjectIsToldToMoveWhatItShares(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"components/button.scenra":     "component\ntext \"Go\"\n",
		"mobile/home.scenra":           "design\nuse bar\n",
		"mobile/components/bar.scenra": "component\ntext \"Bar\"\n",
	})
	if got, _ := Check(filepath.Join(dir, "mobile")); !strings.Contains(got, "keeps only its screens at its top: move its components into those at the top of "+dir) {
		t.Errorf("the nested project is not told to move its components:\n%s", got)
	}
}

func TestCheckReportsInvalidImageRendering(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"bad-value.scenra":       "design\nimage \"Hero\" src=\"assets/hero.png\" rendering=nearest\n",
		"bad-override.scenra":    "design\nuse card label.rendering=pixelated\n",
		"components/card.scenra": "component\ntext \"Hi\" name=label\n",
	})
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`bad-value.scenra: line 2: unknown rendering "nearest"`,
		`bad-override.scenra: use "card": label.rendering="pixelated" sets the rendering of label, a text, which only images take`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
}

func TestCheckReportsInvalidImageRepeat(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"bad-repeat.scenra":      "design\nimage \"Wall\" src=\"assets/stone.png\" repeat=diagonal\n",
		"bad-scale.scenra":       "design\nimage \"Wall\" src=\"assets/stone.png\" repeat=both tile-scale=0\n",
		"bad-override.scenra":    "design\nuse card label.repeat=both\n",
		"bad-scale-ovr.scenra":   "design\nuse card label.tile-scale=2\n",
		"components/card.scenra": "component\ntext \"Hi\" name=label\n",
	})
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`bad-repeat.scenra: line 2: unknown repeat "diagonal"`,
		`bad-scale.scenra: line 2: invalid tile-scale "0"`,
		`bad-override.scenra: use "card": label.repeat="both" sets the repeat of label, a text, which only images take`,
		`bad-scale-ovr.scenra: use "card": label.tile-scale="2" sets the tile-scale of label, a text, which only images take`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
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
	pics := flowproject.Tree{Bound: repo}.Scan(mobile, nil).Assets
	if got := string(pics["assets/plate.png"].Bytes()); got != "root-plate" {
		t.Fatalf("plate = %q, want %q", got, "root-plate")
	}
	if got := string(pics["assets/icon.png"].Bytes()); got != "design-icon" {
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

func TestCheckResolvesInheritedRootAssets(t *testing.T) {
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
}

func TestCheckReportsInvalidImageSlice(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"bad-slice.scenra":       "design\nimage \"Panel\" src=\"assets/plate.png\" slice=\"8 12 16\"\n",
		"bad-scale.scenra":       "design\nimage \"Panel\" src=\"assets/plate.png\" slice=\"8\" slice-scale=0\n",
		"bad-override.scenra":    "design\nuse card label.slice=\"8\"\n",
		"bad-scale-ovr.scenra":   "design\nuse card label.slice-scale=2\n",
		"components/card.scenra": "component\ntext \"Hi\" name=label\n",
	})
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`bad-slice.scenra: line 2: slice= takes 1, 2 or 4 non-negative pixel insets`,
		`bad-scale.scenra: line 2: invalid slice-scale "0"`,
		`bad-override.scenra: use "card": label.slice="8" sets the slice of label, a text, which only images take`,
		`bad-scale-ovr.scenra: use "card": label.slice-scale="2" sets the slice-scale of label, a text, which only images take`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
}

func TestCheckTellsWhatVariablesGetWrong(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"variables.yaml": "modes:\n  brand: [coffee, tea]\nvariables:\n  brand:\n    coffee: \"#d97706\"\n    tea: \"#16a34a\"\n  gutter: 16px\n  broken: var(--nowhere)\n  ok: var(--primary)\n",
		"home.scenra":    "design mode=\"tea latte\"\nbox class=\"bg-brand p-(--gutter) text-brand/50 bg-nope\"\nend\n",
	})
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"--broken (line 8): there is no variable --nowhere",
		`home.scenra: mode "latte": there is no such mode`,
		"home.scenra: bg-nope\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "bg-brand") || strings.Contains(got, "gutter)") || strings.Contains(got, "--ok") {
		t.Errorf("classes naming variables draw nothing:\n%s", got)
	}
	bad := folderOfFiles(t, map[string]string{"variables.yaml": "colors: {}\n", "home.scenra": "design\n"})
	if got, _ := Check(bad); !strings.Contains(got, "unknown section") {
		t.Errorf("a broken file:\n%s", got)
	}
}

func TestCheckReportsClipsVideosCannotPlay(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"assets/turn.mp4":        "clip",
		"assets/turn.png":        "picture",
		"fine.scenra":            "design\nvideo \"Cup\" src=assets/turn.mp4 poster=assets/turn.png\nuse card clip.src=assets/turn.mp4\n",
		"missing.scenra":         "design\nvideo \"Cup\" src=assets/gone.mov poster=assets/gone.png\n",
		"picture.scenra":         "design\nvideo \"Cup\" src=assets/turn.png\n",
		"remote.scenra":          "design\nvideo \"Cup\" src=https://example.com/cup.mp4\n",
		"outside.scenra":         "design\nvideo \"Cup\" src=clips/cup.mp4\n",
		"override.scenra":        "design\nuse card clip.src=assets/gone.m4v\n",
		"components/card.scenra": "component\nvideo \"Clip\" name=clip\n",
	})
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`missing.scenra: video src "assets/gone.mov": there is no assets/gone.mov`,
		`missing.scenra: src "assets/gone.png": there is no assets/gone.png`,
		`picture.scenra: video src "assets/turn.png": put the clip in assets/, as a file ending in .mp4, .mov, .m4v, and name it there`,
		`remote.scenra: video src "https://example.com/cup.mp4": put the clip in assets/`,
		`outside.scenra: video src "clips/cup.mp4": put the clip in assets/`,
		`override.scenra: video src "assets/gone.m4v": there is no assets/gone.m4v`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "fine.scenra") {
		t.Errorf("a video playing a clip of the project has problems:\n%s", got)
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
