package scenraview

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

const themeVariables = `modes:
  brand: [coffee, tea]
  density: [comfortable, compact]
variables:
  brand:
    coffee: "#d97706"
    tea: "#16a34a"
    tea dark: "#4ade80"
  gutter:
    default: 16px
    compact: 8px
  radius: 6px
`

func TestDesignsDrawTheVariablesInTheirModes(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"variables.yaml": themeVariables,
		"home.scenra": "design a\nbox class=\"bg-brand p-(--gutter) rounded-(--radius)\"\n  text \"Coffee\"\nend\n" +
			"box class=\"bg-brand p-(--gutter)\" mode=\"tea compact\"\n  box class=\"h-4 bg-brand\" mode=dark\n  end\nend\n\n" +
			"design b mode=tea\nbox class=\"bg-brand\"\n  text \"Tea\"\nend\n",
		"components/chip.scenra": "component\nbox class=\"bg-brand p-(--gutter)\"\n  text \"Chip\"\nend\nvariant dense mode=compact\n",
	})
	app, e := startEditor(t)
	openPath(t, app, e, filepath.Join(dir, "home.scenra"))
	app.WaitFor("design >> text:Tea", 5*time.Second)
	style := func(id string) nsgotest.ViewStyle { t.Helper(); return app.Find("id:" + id).Style }
	// pad is how far in the element at the selector first holds what it
	// holds.
	pad := func(sel string) float32 {
		t.Helper()
		return float32(app.Find(sel + ".0").Frame.Origin.X)
	}
	if s := style("element-0/0"); s.Background != core.RGB(0xd97706) || s.CornerRadius == 0 {
		t.Fatalf("the default modes draw %+v", s)
	}
	if s := style("element-0/1"); s.Background != core.RGB(0x16a34a) {
		t.Fatalf("mode=\"tea compact\" draws %v", s.Background)
	}
	if a, b := pad("id:element-0/0"), pad("id:element-0/1"); a != 16 || b != 8 {
		t.Fatalf("the gutters are %v and %v, not 16 and 8", a, b)
	}
	// An element inside keeps the modes around it and adds its own.
	if s := style("element-0/1.0"); s.Background != core.RGB(0x4ade80) {
		t.Fatalf("mode=dark in tea draws %v", s.Background)
	}
	if s := style("element-1/0"); s.Background != core.RGB(0x16a34a) {
		t.Fatalf("the design's mode draws %v", s.Background)
	}

	// A component shows its variants and the project's other modes
	// beside it.
	openPath(t, app, e, filepath.Join(dir, "components", "chip.scenra"))
	app.WaitFor("id:mode-tea", 5*time.Second)
	if s := app.Find("id:mode-tea >> id:element-0/0").Style; s.Background != core.RGB(0x16a34a) {
		t.Fatalf("the tea mode draws %v", s.Background)
	}
	if a, b := pad("id:variant >> id:element-0/0"), pad("id:variant-dense >> id:element-0/0"); a != 16 || b != 8 {
		t.Fatalf("the gutters are %v and %v, not 16 and 8", a, b)
	}
	app.Find("id:mode-compact")
}

func TestCheckTellsWhatVariablesGetWrong(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"variables.yaml": themeVariables + "  broken: var(--nowhere)\n  ok: var(--primary)\n",
		"home.scenra":    "design mode=\"tea latte\"\nbox class=\"bg-brand p-(--gutter) text-brand/50 bg-nope\"\nend\n",
	})
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"--broken (line 13): there is no variable --nowhere",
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

func TestTheVariablesShowOnAPageOfTheirOwn(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"variables.yaml": themeVariables + "  space:\n    sm: calc(var(--gutter) / 2)\n  broken: var(--nowhere)\n",
		"home.scenra":    "design\ntext \"Home\"\n",
	})
	app, e := startEditor(t)
	openPath(t, app, e, filepath.Join(dir, "home.scenra"))
	// The variables show atop the components.
	app.WaitFor("id:tab-components", 5*time.Second)
	app.Press("id:tab-components")
	app.WaitFor("id:sidebar-variables", 5*time.Second)
	app.Press("id:sidebar-variables")
	app.WaitFor("id:variables >> id:variable-brand", time.Second)
	if got := shownName(app); got != "Variables" {
		t.Fatalf("the header names %q", got)
	}
	swatch := func(id string) core.Color { t.Helper(); return app.Find("id:" + id + "-swatch").Style.Background }
	if got := swatch("variable-brand-light"); got != core.RGB(0xd97706) {
		t.Fatalf("brand shows %v in light", got)
	}
	// A group's variables show under it by the rest of their names, and
	// an expression beside its value.
	app.Find("id:variables-group-space")
	app.Find("id:variable-space-sm-light >> text:8px")
	app.Find("id:variable-space-sm-light >> text:calc(var(--gutter) / 2)")
	app.Find("id:variable-broken-light >> text:there is no variable --nowhere")
	// The axes' tabs pick the modes the values show in.
	app.Press("id:variables-axis-brand >> text:tea")
	app.WaitUntil(time.Second, func() bool { return swatch("variable-brand-light") == core.RGB(0x16a34a) })
	if got := swatch("variable-brand-dark"); got != core.RGB(0x4ade80) {
		t.Fatalf("brand shows %v in tea dark", got)
	}
	app.Press("id:variables-axis-density >> text:compact")
	app.WaitFor("id:variable-space-sm-light >> text:4px", time.Second)
	// Choosing a file shows it again.
	app.Press("id:tab-screens")
	app.WaitFor("id:files >> label:home", time.Second)
	app.Press("id:files >> label:home")
	app.WaitForGone("id:variables", time.Second)
}

func TestDesignToolbarSwitchesDesignTheme(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"variables.yaml": `variables:
  surface:
    light: "#eeeeee"
    dark: "#222222"
`,
		"home.scenra": "design a\nbox class=\"bg-surface\"\n  text \"Auto\"\nend\n\n" +
			"design b mode=light\nbox class=\"bg-surface\"\n  text \"Pinned\"\nend\n",
		"components/chip.scenra": "component\nbox class=\"bg-surface\"\n  text \"Chip\"\nend\n",
	})
	app, e := startEditor(t)
	openPath(t, app, e, filepath.Join(dir, "home.scenra"))
	app.WaitFor("design >> text:Auto", 5*time.Second)

	// Defaults to following the app appearance (light in tests).
	if got := e.DesignTheme(); got != core.AppearanceSystem {
		t.Fatalf("default DesignTheme = %v, want AppearanceSystem", got)
	}
	bg := func(id string) core.Color { t.Helper(); return app.Find("id:" + id).Style.Background }
	if got := bg("element-0/0"); got != core.RGB(0xeeeeee) {
		t.Fatalf("default background = %v, want #eeeeee", got)
	}

	// Switch to dark from the design toolbar; an explicit mode=light design keeps light.
	app.Press("id:design-theme")
	app.WaitFor("id:design-theme-dark", time.Second)
	app.Find("id:design-theme-app")
	app.Press("id:design-theme-dark")
	app.WaitUntil(5*time.Second, func() bool { return bg("element-0/0") == core.RGB(0x222222) })
	if got := e.DesignTheme(); got != core.AppearanceDark {
		t.Fatalf("DesignTheme after dark = %v, want AppearanceDark", got)
	}
	if got := bg("element-1/0"); got != core.RGB(0xeeeeee) {
		t.Fatalf("explicit mode=light background = %v, want #eeeeee", got)
	}

	// Switch back to follow app from the showcase toolbar.
	app.Post(e.ShowComponents)
	app.WaitFor("id:showcase >> text:Chip", 5*time.Second)
	if got := app.Find("id:showcase >> id:element-0/0").Style.Background; got != core.RGB(0x222222) {
		t.Fatalf("showcase dark background = %v, want #222222", got)
	}
	app.Press("id:showcase-theme")
	app.WaitFor("id:showcase-theme-app", time.Second)
	app.Press("id:showcase-theme-app")
	app.WaitUntil(5*time.Second, func() bool {
		return app.Find("id:showcase >> id:element-0/0").Style.Background == core.RGB(0xeeeeee)
	})
	if got := e.DesignTheme(); got != core.AppearanceSystem {
		t.Fatalf("DesignTheme after follow app = %v, want AppearanceSystem", got)
	}
}
