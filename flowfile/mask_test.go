package flowfile

import (
	"math"
	"strings"
	"testing"
)

func TestParseMask(t *testing.T) {
	valid := []struct {
		in      string
		kind    string
		pct     float64
		angle   float64
		angUnit bool
		from    float64
		canon   string
	}{
		{"none", MaskNone, 0, 0, false, 0, "none"},
		{"  none  ", MaskNone, 0, 0, false, 0, "none"},
		{"bottom 65%", MaskBottom, 65, 0, false, 0, "bottom 65%"},
		{"top 0%", MaskTop, 0, 0, false, 0, "top 0%"},
		{"left 100%", MaskLeft, 100, 0, false, 0, "left 100%"},
		{"right 33.50%", MaskRight, 33.5, 0, false, 0, "right 33.5%"},
		{"sweep-cw 35%", MaskSweepCW, 35, 126, false, 0, "sweep-cw 35%"},
		{"sweep-ccw 25%", MaskSweepCCW, 25, 90, false, 0, "sweep-ccw 25%"},
		{"sweep-cw 90deg", MaskSweepCW, 25, 90, true, 0, "sweep-cw 90deg"},
		{"sweep-ccw 360deg", MaskSweepCCW, 100, 360, true, 0, "sweep-ccw 360deg"},
		{"sweep-cw 0deg", MaskSweepCW, 0, 0, true, 0, "sweep-cw 0deg"},
		{"sweep-cw 50% from 90deg", MaskSweepCW, 50, 180, false, 90, "sweep-cw 50% from 90deg"},
		{"sweep-ccw 120deg from 180deg", MaskSweepCCW, 120.0 / 3.6, 120, true, 180, "sweep-ccw 120deg from 180deg"},
		{"sweep-cw 35% from 0deg", MaskSweepCW, 35, 126, false, 0, "sweep-cw 35%"},
		{"sweep-cw 35% from 360deg", MaskSweepCW, 35, 126, false, 0, "sweep-cw 35%"},
		{"  bottom   65.0%  ", MaskBottom, 65, 0, false, 0, "bottom 65%"},
	}
	for _, tc := range valid {
		got, err := ParseMask(tc.in)
		if err != nil {
			t.Errorf("ParseMask(%q) unexpected error: %v", tc.in, err)
			continue
		}
		if got.Kind != tc.kind || math.Abs(got.Percent-tc.pct) > 1e-9 || math.Abs(got.Angle-tc.angle) > 1e-9 || got.AngleUnit != tc.angUnit || math.Abs(got.From-tc.from) > 1e-9 {
			t.Errorf("ParseMask(%q) = %+v, want kind=%q pct=%v angle=%v angUnit=%v from=%v", tc.in, got, tc.kind, tc.pct, tc.angle, tc.angUnit, tc.from)
		}
		if got.String() != tc.canon {
			t.Errorf("ParseMask(%q).String() = %q, want %q", tc.in, got.String(), tc.canon)
		}
	}

	invalid := []string{
		"",
		"   ",
		"diagonal 50%",
		"none 50%",
		"bottom",
		"bottom 50",
		"bottom 50deg",
		"bottom -1%",
		"bottom 101%",
		"bottom NaN%",
		"bottom Inf%",
		"bottom 50% extra",
		"top 150%",
		"left -0.1%",
		"right abc%",
		"sweep-cw",
		"sweep-cw 35",
		"sweep-cw -5%",
		"sweep-cw 105%",
		"sweep-cw -1deg",
		"sweep-cw 361deg",
		"sweep-ccw 400deg",
		"sweep-cw 50% at 90deg",
		"sweep-cw 50% from",
		"sweep-cw 50% from 90",
		"sweep-cw 50% from 90%",
		"sweep-cw 50% from -10deg",
		"sweep-cw 50% from 361deg",
		"sweep-cw 50% from 90deg extra",
	}
	for _, s := range invalid {
		if got, err := ParseMask(s); err == nil {
			t.Errorf("ParseMask(%q) = %+v, want error", s, got)
		}
	}
}

func TestMaskRoundTripAndValidation(t *testing.T) {
	src := `design
box class="size-24 rounded-full overflow-hidden" mask="bottom 65%"
  image "HP liquid" src="assets/hp.png" class="size-full" mask="top 80%"
end
box class="size-16 rounded-xl bg-black/60" mask="sweep-cw 35%"
end
box class="size-16 rounded-xl bg-black/60" mask="sweep-ccw 120deg from 90deg"
end
box class="size-16" mask="none"
end
`
	f, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if got := f.Format(); got != src {
		t.Fatalf("Format() mismatch:\ngot:\n%s\nwant:\n%s", got, src)
	}
	if m, ok := f.Screens[0].UI[0].Mask(); !ok || m.Kind != MaskBottom || m.Percent != 65 {
		t.Fatalf("box mask = (%+v, %v), want bottom 65%%", m, ok)
	}
	if m, ok := f.Screens[0].UI[0].Children[0].Mask(); !ok || m.Kind != MaskTop || m.Percent != 80 {
		t.Fatalf("image mask = (%+v, %v), want top 80%%", m, ok)
	}
	if m, ok := f.Screens[0].UI[3].Mask(); ok {
		t.Fatalf("mask=none returned active mask %+v, want false", m)
	}

	// Canonical formatting orders mask after glass and before mode, and normalizes whitespace/units.
	unordered := `design
box mode=dark mask="  sweep-cw   35.0%  from  0deg " glass=regular class="size-16"
end
image "HP" mask="  bottom   65.0% " class="size-full" src="assets/hp.png"
`
	f2, err := Parse(unordered)
	if err != nil {
		t.Fatalf("Parse(unordered) failed: %v", err)
	}
	want := "design\nbox class=\"size-16\" glass=\"regular\" mask=\"sweep-cw 35%\" mode=\"dark\"\nend\nimage \"HP\" src=\"assets/hp.png\" class=\"size-full\" mask=\"bottom 65%\"\n"
	if got := f2.Format(); got != want {
		t.Fatalf("canonical Format():\ngot:\n%s\nwant:\n%s", got, want)
	}

	// Non-box, non-image elements reject mask=.
	for _, bad := range []string{
		`text "Hi" mask="bottom 50%"`,
		`icon star mask="bottom 50%"`,
		`svg "<svg/>" mask="bottom 50%"`,
		`use card mask="bottom 50%"`,
		`box mask="bottom 120%"` + "\nend",
		`image "HP" mask="sweep-cw 400deg"`,
		`use card orb.mask="bottom 150%"`,
	} {
		if _, err := Parse("design\n" + bad + "\n"); err == nil {
			t.Errorf("Parse(%q) succeeded, want error", bad)
		}
	}

	// Component variants and use overrides can set or clear mask=.
	compSrc := `component
box name="frame" class="size-16 rounded-full overflow-hidden"
  image "Liquid" name="fill" src="assets/hp.png" class="size-full" mask="bottom 100%"
  box name="cd" class="absolute inset-0 bg-black/60" mask="none"
  end
  text "HP" name="label"
end
variant half fill.mask="  bottom  50.0% "
variant cooling cd.mask="sweep-cw 40% from 90deg"
`
	cf, err := Parse(compSrc)
	if err != nil {
		t.Fatalf("Parse(component) failed: %v", err)
	}
	wantComp := strings.Replace(compSrc, `fill.mask="  bottom  50.0% "`, `fill.mask="bottom 50%"`, 1)
	if got := cf.Format(); got != wantComp {
		t.Fatalf("component Format():\ngot:\n%s\nwant:\n%s", got, wantComp)
	}
	part := Part{UI: cf.Screens[0].UI, Variants: cf.Screens[0].Variants}
	parts := func(name string) (Part, bool) {
		if name == "orb" {
			return part, true
		}
		return Part{}, false
	}
	if probs := VariantProblems(cf.Screens[0], "orb", parts); len(probs) != 0 {
		t.Fatalf("VariantProblems = %v, want none", probs)
	}

	useHalf, err := ParseUI("use orb variant=half\n")
	if err != nil {
		t.Fatal(err)
	}
	drawn := Instance(useHalf[0], part)
	if m, ok := drawn[0].Children[0].Mask(); !ok || m.Kind != MaskBottom || m.Percent != 50 {
		t.Fatalf("half variant fill mask = (%+v, %v), want bottom 50%%", m, ok)
	}

	useClear, err := ParseUI("use orb variant=cooling cd.mask=none fill.mask=\"left 25%\"\n")
	if err != nil {
		t.Fatal(err)
	}
	drawn = Instance(useClear[0], part)
	if m, ok := drawn[0].Children[1].Mask(); ok {
		t.Fatalf("cleared cd mask = %+v, want inactive", m)
	}
	if m, ok := drawn[0].Children[0].Mask(); !ok || m.Kind != MaskLeft || m.Percent != 25 {
		t.Fatalf("overridden fill mask = (%+v, %v), want left 25%%", m, ok)
	}

	// Overriding mask on a text element reports a problem.
	useBad, err := ParseUI("use orb label.mask=\"bottom 50%\"\n")
	if err != nil {
		t.Fatal(err)
	}
	if probs := OverrideProblems(useBad[0], parts); len(probs) != 1 || !strings.Contains(probs[0], "only boxes and images take") {
		t.Fatalf("OverrideProblems(label.mask) = %v, want box/image-only error", probs)
	}
}
