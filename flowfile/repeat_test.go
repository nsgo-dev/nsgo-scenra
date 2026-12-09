package flowfile

import (
	"strings"
	"testing"
)

func TestParseImageRepeat(t *testing.T) {
	for _, in := range []string{ImageRepeatBoth, ImageRepeatX, ImageRepeatY} {
		got, err := ParseImageRepeat(in)
		if err != nil {
			t.Fatalf("ParseImageRepeat(%q): %v", in, err)
		}
		if got != in {
			t.Fatalf("ParseImageRepeat(%q) = %q, want %q", in, got, in)
		}
	}
	for _, in := range []string{"", " ", "none", "repeat", "repeat-x", "xy", "BOTH", "X"} {
		if got, err := ParseImageRepeat(in); err == nil {
			t.Fatalf("ParseImageRepeat(%q) = %q, want error", in, got)
		}
	}
}

func TestParseImageTileScale(t *testing.T) {
	good := []struct {
		in   string
		want float64
	}{
		{"1", 1},
		{"2", 2},
		{"0.5", 0.5},
		{"2.5", 2.5},
	}
	for _, tc := range good {
		got, err := ParseImageTileScale(tc.in)
		if err != nil {
			t.Fatalf("ParseImageTileScale(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("ParseImageTileScale(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	for _, in := range []string{"", " ", "0", "-1", "-0.5", "2 3", "2x", "NaN", "Inf", "-Inf"} {
		if got, err := ParseImageTileScale(in); err == nil {
			t.Fatalf("ParseImageTileScale(%q) = %v, want error", in, got)
		}
	}
}

func TestImageRepeatParseFormatAndOverrides(t *testing.T) {
	src := `design
box class="gap-4"
  image "Stone" src="assets/stone.png" rendering="pixelated" repeat="both" tile-scale="2" class="h-48 w-64"
  image "Border" src="assets/trim.png" repeat="x" class="h-8 w-64"
  image "Pillar" src="assets/pillar.png" repeat="y" tile-scale="1.5" class="h-64 w-8"
  image "Plain" src="assets/plain.png" class="size-16"
end
`
	f, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := f.Format(); got != src {
		t.Fatalf("Format:\n%s\nwant:\n%s", got, src)
	}
	kids := f.Screens[0].UI[0].Children

	if rep, ok := kids[0].ImageRepeat(); !ok || rep != ImageRepeatBoth {
		t.Fatalf("kids[0].ImageRepeat() = %q, %v", rep, ok)
	}
	if got := kids[0].ImageTileScale(); got != 2 {
		t.Fatalf("kids[0].ImageTileScale() = %v, want 2", got)
	}
	if rep, ok := kids[1].ImageRepeat(); !ok || rep != ImageRepeatX {
		t.Fatalf("kids[1].ImageRepeat() = %q, %v", rep, ok)
	}
	if got := kids[1].ImageTileScale(); got != 1 {
		t.Fatalf("kids[1].ImageTileScale() = %v, want 1", got)
	}
	if rep, ok := kids[2].ImageRepeat(); !ok || rep != ImageRepeatY {
		t.Fatalf("kids[2].ImageRepeat() = %q, %v", rep, ok)
	}
	if got := kids[2].ImageTileScale(); got != 1.5 {
		t.Fatalf("kids[2].ImageTileScale() = %v, want 1.5", got)
	}
	if _, ok := kids[3].ImageRepeat(); ok {
		t.Fatal("kids[3].ImageRepeat() = ok, want false")
	}
	if got := kids[3].ImageTileScale(); got != 1 {
		t.Fatalf("kids[3].ImageTileScale() = %v, want 1", got)
	}

	// Canonical formatting orders repeat and tile-scale after rendering/slice and before class.
	unformatted := `design
image "Stone" class="w-64" tile-scale=2 repeat=both rendering=pixelated src="assets/stone.png"
`
	f2, err := Parse(unformatted)
	if err != nil {
		t.Fatalf("Parse unformatted: %v", err)
	}
	want := "design\nimage \"Stone\" src=\"assets/stone.png\" rendering=\"pixelated\" repeat=\"both\" tile-scale=\"2\" class=\"w-64\"\n"
	if got := f2.Format(); got != want {
		t.Fatalf("Format unformatted:\n%s\nwant:\n%s", got, want)
	}

	// Non-image elements and invalid values are rejected.
	for _, line := range []string{
		`box repeat=both`,
		`box tile-scale=2`,
		`text "Hi" repeat=x`,
		`text "Hi" tile-scale=2`,
		`icon star repeat=y`,
		`svg "<svg/>" repeat=both`,
		`use card repeat=both`,
		`use card tile-scale=2`,
		`image "Stone" src="assets/stone.png" repeat=""`,
		`image "Stone" src="assets/stone.png" repeat=none`,
		`image "Stone" src="assets/stone.png" repeat=xy`,
		`image "Stone" src="assets/stone.png" tile-scale=0`,
		`image "Stone" src="assets/stone.png" tile-scale=-2`,
		`use card bg.repeat=none`,
		`use card bg.tile-scale=0`,
	} {
		if _, err := Parse("design\n" + line + "\n"); err == nil {
			t.Fatalf("Parse accepted %s", line)
		}
	}

	// Component variants and use overrides can set and replace repeat / tile-scale.
	compSrc := `component
box class="gap-2"
  image "Wall" name="bg" src="assets/stone.png" repeat="both" class="h-24 w-48"
  text "Title" name="label"
end
variant crisp bg.rendering="pixelated" bg.repeat="x" bg.tile-scale="2"
`
	comp, err := Parse(compSrc)
	if err != nil {
		t.Fatalf("Parse component: %v", err)
	}
	if got := comp.Format(); got != compSrc {
		t.Fatalf("Format component:\n%s\nwant:\n%s", got, compSrc)
	}
	part := Part{UI: comp.Screens[0].UI, Variants: comp.Screens[0].Variants}
	parts := func(name string) (Part, bool) {
		if name == "panel" {
			return part, true
		}
		return Part{}, false
	}

	if probs := VariantProblems(comp.Screens[0], "panel", parts); len(probs) > 0 {
		t.Fatalf("VariantProblems: %v", probs)
	}

	useCrisp, err := ParseUI("use panel variant=crisp\n")
	if err != nil {
		t.Fatal(err)
	}
	drawn := Instance(useCrisp[0], part)
	if rep, ok := drawn[0].Children[0].ImageRepeat(); !ok || rep != ImageRepeatX {
		t.Fatalf("variant bg repeat = %q, %v", rep, ok)
	}
	if got := drawn[0].Children[0].ImageTileScale(); got != 2 {
		t.Fatalf("variant bg tile-scale = %v, want 2", got)
	}

	useDirect, err := ParseUI("use panel variant=crisp bg.repeat=y bg.tile-scale=3\n")
	if err != nil {
		t.Fatal(err)
	}
	drawn = Instance(useDirect[0], part)
	if rep, ok := drawn[0].Children[0].ImageRepeat(); !ok || rep != ImageRepeatY {
		t.Fatalf("override bg repeat = %q, %v", rep, ok)
	}
	if got := drawn[0].Children[0].ImageTileScale(); got != 3 {
		t.Fatalf("override bg tile-scale = %v, want 3", got)
	}

	// Overriding repeat or tile-scale on a non-image element reports a problem.
	for _, line := range []string{
		`use panel label.repeat=both`,
		`use panel label.tile-scale=2`,
	} {
		useBad, err := ParseUI(line + "\n")
		if err != nil {
			t.Fatal(err)
		}
		probs := OverrideProblems(useBad[0], parts)
		if len(probs) == 0 || !strings.Contains(probs[0], "only images take") {
			t.Fatalf("OverrideProblems(%s) = %v, want image-only error", line, probs)
		}
	}
}
