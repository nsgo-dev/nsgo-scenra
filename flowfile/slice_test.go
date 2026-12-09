package flowfile

import (
	"strings"
	"testing"
)

func TestParseImageSlice(t *testing.T) {
	good := []struct {
		in   string
		want ImageSlice
		str  string
	}{
		{"8", ImageSlice{8, 8, 8, 8}, "8"},
		{"0", ImageSlice{0, 0, 0, 0}, "0"},
		{"4.5", ImageSlice{4.5, 4.5, 4.5, 4.5}, "4.5"},
		{"8 12", ImageSlice{8, 12, 8, 12}, "8 12"},
		{"  8   12  ", ImageSlice{8, 12, 8, 12}, "8 12"},
		{"8 8", ImageSlice{8, 8, 8, 8}, "8"},
		{"8 12 8 12", ImageSlice{8, 12, 8, 12}, "8 12"},
		{"4 8 12 16", ImageSlice{4, 8, 12, 16}, "4 8 12 16"},
		{"0 8 0 8", ImageSlice{0, 8, 0, 8}, "0 8"},
	}
	for _, tc := range good {
		got, err := ParseImageSlice(tc.in)
		if err != nil {
			t.Fatalf("ParseImageSlice(%q): %v", tc.in, err)
		}
		if got != tc.want || got.String() != tc.str {
			t.Fatalf("ParseImageSlice(%q) = %+v (%q), want %+v (%q)", tc.in, got, got.String(), tc.want, tc.str)
		}
	}
	bad := []string{"", "   ", "8 12 16", "1 2 3 4 5", "-4", "8 -2", "8px", "abc", "NaN", "Inf", "-Inf"}
	for _, in := range bad {
		if got, err := ParseImageSlice(in); err == nil {
			t.Fatalf("ParseImageSlice(%q) = %+v, want error", in, got)
		}
	}
}

func TestParseImageSliceScale(t *testing.T) {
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
		got, err := ParseImageSliceScale(tc.in)
		if err != nil {
			t.Fatalf("ParseImageSliceScale(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("ParseImageSliceScale(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	bad := []string{"", " ", "0", "-1", "-0.5", "2 3", "2x", "NaN", "Inf", "-Inf"}
	for _, in := range bad {
		if got, err := ParseImageSliceScale(in); err == nil {
			t.Fatalf("ParseImageSliceScale(%q) = %v, want error", in, got)
		}
	}
}

func TestImageSliceParseFormatAndOverrides(t *testing.T) {
	src := `design
box class="gap-4"
  image "Panel" src="assets/plate.png" rendering="pixelated" slice="8" slice-scale="2" class="h-32 w-64"
  image "Bar" src="assets/bar.png" slice="4 12" class="h-8 w-48"
  image "Tooltip" src="assets/tip.png" slice="6 8 10 12" class="h-24 w-48"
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

	if sl, ok := kids[0].ImageSlice(); !ok || sl != (ImageSlice{8, 8, 8, 8}) {
		t.Fatalf("kids[0].ImageSlice() = %+v, %v", sl, ok)
	}
	if got := kids[0].ImageSliceScale(); got != 2 {
		t.Fatalf("kids[0].ImageSliceScale() = %v, want 2", got)
	}
	if sl, ok := kids[1].ImageSlice(); !ok || sl != (ImageSlice{4, 12, 4, 12}) {
		t.Fatalf("kids[1].ImageSlice() = %+v, %v", sl, ok)
	}
	if got := kids[1].ImageSliceScale(); got != 1 {
		t.Fatalf("kids[1].ImageSliceScale() = %v, want 1", got)
	}
	if sl, ok := kids[2].ImageSlice(); !ok || sl != (ImageSlice{6, 8, 10, 12}) {
		t.Fatalf("kids[2].ImageSlice() = %+v, %v", sl, ok)
	}
	if _, ok := kids[3].ImageSlice(); ok {
		t.Fatal("kids[3].ImageSlice() = ok, want false")
	}

	// Canonical formatting orders slice and slice-scale after rendering and before class.
	unformatted := `design
image "Panel" class="w-64" slice-scale=2 slice="8 12" rendering=pixelated src="assets/plate.png"
`
	f2, err := Parse(unformatted)
	if err != nil {
		t.Fatalf("Parse unformatted: %v", err)
	}
	want := "design\nimage \"Panel\" src=\"assets/plate.png\" rendering=\"pixelated\" slice=\"8 12\" slice-scale=\"2\" class=\"w-64\"\n"
	if got := f2.Format(); got != want {
		t.Fatalf("Format unformatted:\n%s\nwant:\n%s", got, want)
	}

	// Non-image elements and invalid values are rejected.
	for _, line := range []string{
		`box slice="8"`,
		`box slice-scale=2`,
		`text "Hi" slice="8"`,
		`text "Hi" slice-scale=2`,
		`icon star slice="8"`,
		`svg "<svg/>" slice="8"`,
		`use card slice="8"`,
		`use card slice-scale=2`,
		`image "Panel" src="assets/plate.png" slice=""`,
		`image "Panel" src="assets/plate.png" slice="8 12 16"`,
		`image "Panel" src="assets/plate.png" slice="-4"`,
		`image "Panel" src="assets/plate.png" slice-scale=0`,
		`image "Panel" src="assets/plate.png" slice-scale=-2`,
		`use card bg.slice="8 12 16"`,
		`use card bg.slice-scale=0`,
	} {
		if _, err := Parse("design\n" + line + "\n"); err == nil {
			t.Fatalf("Parse accepted %s", line)
		}
	}

	// Component variants and use overrides can set and replace slice / slice-scale.
	compSrc := `component
box class="gap-2"
  image "Frame" name="bg" src="assets/plate.png" slice="8" class="h-24 w-48"
  text "Title" name="label"
end
variant crisp bg.rendering="pixelated" bg.slice="6 10" bg.slice-scale="2"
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
	if sl, ok := drawn[0].Children[0].ImageSlice(); !ok || sl != (ImageSlice{6, 10, 6, 10}) {
		t.Fatalf("variant bg slice = %+v, %v", sl, ok)
	}
	if got := drawn[0].Children[0].ImageSliceScale(); got != 2 {
		t.Fatalf("variant bg slice-scale = %v, want 2", got)
	}

	useDirect, err := ParseUI("use panel variant=crisp bg.slice=\"4 8 12 16\" bg.slice-scale=3\n")
	if err != nil {
		t.Fatal(err)
	}
	drawn = Instance(useDirect[0], part)
	if sl, ok := drawn[0].Children[0].ImageSlice(); !ok || sl != (ImageSlice{4, 8, 12, 16}) {
		t.Fatalf("override bg slice = %+v, %v", sl, ok)
	}
	if got := drawn[0].Children[0].ImageSliceScale(); got != 3 {
		t.Fatalf("override bg slice-scale = %v, want 3", got)
	}

	// Overriding slice or slice-scale on a non-image element reports a problem.
	for _, line := range []string{
		`use panel label.slice="8"`,
		`use panel label.slice-scale=2`,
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
