package flowfile

import (
	"strings"
	"testing"
)

func TestParseImageRendering(t *testing.T) {
	for _, in := range []string{"smooth", "pixelated"} {
		got, err := ParseImageRendering(in)
		if err != nil {
			t.Fatalf("ParseImageRendering(%q): %v", in, err)
		}
		if got != in {
			t.Fatalf("ParseImageRendering(%q) = %q, want %q", in, got, in)
		}
	}
	for _, in := range []string{"", "nearest", "crisp", "auto", "pixelated smooth"} {
		if got, err := ParseImageRendering(in); err == nil {
			t.Fatalf("ParseImageRendering(%q) = %q, want error", in, got)
		}
	}
}

func TestImageRenderingParseFormatAndOverrides(t *testing.T) {
	src := `design
box class="gap-4"
  image "Hero sprite" src="assets/hero.png" rendering="pixelated" class="size-16"
  image "Portrait" src="assets/portrait.png" class="size-16"
  image "Soft icon" src="assets/icon.png" rendering="smooth" class="size-12"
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
	if got := kids[0].ImageRendering(); got != ImageRenderingPixelated {
		t.Fatalf("kids[0].ImageRendering() = %q, want pixelated", got)
	}
	if got := kids[1].ImageRendering(); got != ImageRenderingSmooth {
		t.Fatalf("kids[1].ImageRendering() = %q, want smooth", got)
	}
	if got := kids[2].ImageRendering(); got != ImageRenderingSmooth {
		t.Fatalf("kids[2].ImageRendering() = %q, want smooth", got)
	}

	// Canonical formatting orders rendering after src and before class.
	unformatted := `design
image "Hero" class="size-16" rendering=pixelated src="assets/hero.png"
`
	f2, err := Parse(unformatted)
	if err != nil {
		t.Fatalf("Parse unformatted: %v", err)
	}
	want := "design\nimage \"Hero\" src=\"assets/hero.png\" rendering=\"pixelated\" class=\"size-16\"\n"
	if got := f2.Format(); got != want {
		t.Fatalf("Format unformatted:\n%s\nwant:\n%s", got, want)
	}

	// Non-image elements and invalid values are rejected.
	for _, line := range []string{
		`box rendering=pixelated`,
		`text "Hi" rendering=pixelated`,
		`icon star rendering=pixelated`,
		`svg "<svg/>" rendering=pixelated`,
		`use card rendering=pixelated`,
		`image "Hero" src="assets/hero.png" rendering=nearest`,
		`image "Hero" src="assets/hero.png" rendering=""`,
		`use card pic.rendering=nearest`,
	} {
		if _, err := Parse("design\n" + line + "\n"); err == nil {
			t.Fatalf("Parse accepted %s", line)
		}
	}

	// Component variants and use overrides can set or reset rendering=.
	compSrc := `component
box class="gap-2"
  image "Sprite" name="pic" src="assets/sprite.png" class="size-16"
  text "Title" name="label"
end
variant pixel pic.rendering="pixelated"
variant crisp variant="pixel"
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
		if name == "sprite-card" {
			return part, true
		}
		return Part{}, false
	}

	if probs := VariantProblems(comp.Screens[0], "sprite-card", parts); len(probs) > 0 {
		t.Fatalf("VariantProblems: %v", probs)
	}

	// variant=pixel sets pic.rendering=pixelated.
	usePixel, err := ParseUI("use sprite-card variant=pixel\n")
	if err != nil {
		t.Fatal(err)
	}
	drawn := Instance(usePixel[0], part)
	if got := drawn[0].Children[0].ImageRendering(); got != ImageRenderingPixelated {
		t.Fatalf("pixel variant pic rendering = %q, want pixelated", got)
	}

	// use override can switch a pixelated variant back to smooth.
	useSmooth, err := ParseUI("use sprite-card variant=pixel pic.rendering=smooth\n")
	if err != nil {
		t.Fatal(err)
	}
	drawn = Instance(useSmooth[0], part)
	if got := drawn[0].Children[0].ImageRendering(); got != ImageRenderingSmooth {
		t.Fatalf("smooth override pic rendering = %q, want smooth", got)
	}

	// Direct use override without variant sets rendering=pixelated.
	useDirect, err := ParseUI("use sprite-card pic.rendering=pixelated\n")
	if err != nil {
		t.Fatal(err)
	}
	drawn = Instance(useDirect[0], part)
	if got := drawn[0].Children[0].ImageRendering(); got != ImageRenderingPixelated {
		t.Fatalf("direct override pic rendering = %q, want pixelated", got)
	}

	// Overriding rendering on a non-image element reports a problem.
	useBad, err := ParseUI("use sprite-card label.rendering=pixelated\n")
	if err != nil {
		t.Fatal(err)
	}
	probs := OverrideProblems(useBad[0], parts)
	if len(probs) == 0 || !strings.Contains(probs[0], "only images take") {
		t.Fatalf("OverrideProblems(label.rendering) = %v, want image-only error", probs)
	}
}
