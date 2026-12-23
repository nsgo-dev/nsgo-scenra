package models

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
	"github.com/nsgo-dev/nsgo-scenra/scenraview"
)

// makeMockScreen creates a crisp synthetic UI mockup texture with distinct
// header/card/accent bands and an asymmetric top-left badge so UV orientation
// and color fidelity are immediately verifiable.
func makeMockScreen(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.RGBA{R: 248, G: 249, B: 252, A: 255}
			if y < h/7 {
				// Top header bar (deep indigo)
				c = color.RGBA{R: 49, G: 46, B: 129, A: 255}
				if x < w/5 && y > h/28 && y < h/9 {
					// Asymmetric top-left coral badge to verify un-mirrored UVs
					c = color.RGBA{R: 244, G: 63, B: 94, A: 255}
				}
			} else if y > h*18/100 && y < h*48/100 && x > w*7/100 && x < w*93/100 {
				// Hero card (vibrant blue gradient)
				t := float64(x) / float64(w)
				c = color.RGBA{
					R: uint8(37 + t*80),
					G: uint8(99 + t*40),
					B: uint8(235 - t*30),
					A: 255,
				}
			} else if y > h*54/100 && y < h*80/100 && x > w*7/100 && x < w*93/100 {
				// Secondary card (soft slate)
				c = color.RGBA{R: 226, G: 232, B: 240, A: 255}
			} else if y > h*88/100 {
				// Bottom tab bar
				c = color.RGBA{R: 255, G: 255, B: 255, A: 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func TestRenderDeviceShellAllForms(t *testing.T) {
	k := New("")
	cases := []struct {
		name   string
		shell  scenraview.DeviceShell
		camera flowfile.Camera
	}{
		{
			name: "phone-silver-hero",
			shell: scenraview.DeviceShell{
				Kind:         scenraview.DeviceShellPhone,
				Finish:       scenraview.ShellFinishSilver,
				ScreenWidth:  390,
				ScreenHeight: 800,
				Screen:       makeMockScreen(390, 800),
			},
			camera: scenraview.DefaultDeviceShellCamera,
		},
		{
			name: "phone-black-back",
			shell: scenraview.DeviceShell{
				Kind:         scenraview.DeviceShellPhone,
				Finish:       scenraview.ShellFinishBlack,
				ScreenWidth:  390,
				ScreenHeight: 800,
				Screen:       makeMockScreen(390, 800),
			},
			camera: flowfile.Camera{Azimuth: 155, Elevation: 12},
		},
		{
			name: "tablet-blue-hero",
			shell: scenraview.DeviceShell{
				Kind:         scenraview.DeviceShellTablet,
				Finish:       scenraview.ShellFinishBlue,
				ScreenWidth:  820,
				ScreenHeight: 1080,
				Screen:       makeMockScreen(410, 540),
			},
			camera: scenraview.DefaultDeviceShellCamera,
		},
		{
			name: "laptop-silver-hero",
			shell: scenraview.DeviceShell{
				Kind:         scenraview.DeviceShellLaptop,
				Finish:       scenraview.ShellFinishSilver,
				ScreenWidth:  1200,
				ScreenHeight: 760,
				Screen:       makeMockScreen(600, 380),
			},
			camera: flowfile.Camera{Azimuth: 24, Elevation: 16},
		},
		{
			name: "monitor-gold-hero",
			shell: scenraview.DeviceShell{
				Kind:         scenraview.DeviceShellMonitor,
				Finish:       scenraview.ShellFinishGold,
				ScreenWidth:  1200,
				ScreenHeight: 760,
				Screen:       makeMockScreen(600, 380),
			},
			camera: flowfile.Camera{Azimuth: -26, Elevation: 12},
		},
		{
			name: "phone-landscape-silver-hero",
			shell: scenraview.DeviceShell{
				Kind:         scenraview.DeviceShellPhone,
				Finish:       scenraview.ShellFinishSilver,
				ScreenWidth:  800,
				ScreenHeight: 390,
				Screen:       makeMockScreen(800, 390),
			},
			camera: scenraview.DefaultDeviceShellCamera,
		},
		{
			name: "tablet-landscape-blue-hero",
			shell: scenraview.DeviceShell{
				Kind:         scenraview.DeviceShellTablet,
				Finish:       scenraview.ShellFinishBlue,
				ScreenWidth:  1080,
				ScreenHeight: 820,
				Screen:       makeMockScreen(540, 410),
			},
			camera: scenraview.DefaultDeviceShellCamera,
		},
	}

	outDir := os.Getenv("SCENRA_TEST_SHELL_OUT")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			img, err := k.RenderDeviceShell(context.Background(), tc.shell, tc.camera, 480, 480)
			if err != nil {
				t.Fatalf("RenderDeviceShell(%s): %v", tc.name, err)
			}
			if img == nil || img.Bounds().Dx() != 480 || img.Bounds().Dy() != 480 {
				t.Fatalf("unexpected image bounds for %s: %v", tc.name, img)
			}
			var opaque, transparent int
			for i := 3; i < len(img.Pix); i += 4 {
				if img.Pix[i] > 200 {
					opaque++
				} else if img.Pix[i] == 0 {
					transparent++
				}
			}
			if opaque < 1000 {
				t.Fatalf("%s rendered too few opaque pixels: %d", tc.name, opaque)
			}
			if transparent < 1000 {
				t.Fatalf("%s did not keep transparent backdrop: %d", tc.name, transparent)
			}
			if outDir != "" {
				_ = os.MkdirAll(outDir, 0o755)
				f, err := os.Create(filepath.Join(outDir, tc.name+".png"))
				if err == nil {
					_ = png.Encode(f, img)
					_ = f.Close()
				}
			}
		})
	}
}

func TestBuildDeviceShellEdgeCases(t *testing.T) {
	shells := []scenraview.DeviceShell{
		{Kind: scenraview.DeviceShellPhone, Finish: scenraview.ShellFinishSilver, ScreenWidth: 800, ScreenHeight: 390}, // landscape phone, nil screen
		{Kind: scenraview.DeviceShellTablet, Finish: scenraview.ShellFinishGold, ScreenWidth: 1080, ScreenHeight: 820, Screen: makeMockScreen(200, 150)},
		{Kind: scenraview.DeviceShellLaptop, Finish: scenraview.ShellFinishBlack}, // default dimensions, nil screen
		{Kind: scenraview.DeviceShellMonitor, Finish: scenraview.ShellFinishBlue, ScreenWidth: 1600, ScreenHeight: 900, Screen: makeMockScreen(320, 180)},
	}
	for i, sh := range shells {
		sc, err := buildDeviceShellScene(sh)
		if err != nil {
			t.Fatalf("case %d (%s/%s): buildDeviceShellScene: %v", i, sh.Kind, sh.Finish, err)
		}
		if b, ok, err := sc.Bounds(""); err != nil || !ok || b.Max.X <= b.Min.X || b.Max.Y <= b.Min.Y {
			t.Fatalf("case %d (%s/%s): invalid bounds %v (ok=%v, err=%v)", i, sh.Kind, sh.Finish, b, ok, err)
		}
		if sh.Kind == scenraview.DeviceShellPhone && sh.ScreenWidth > sh.ScreenHeight {
			b, _, _ := sc.Bounds("")
			// Landscape phone must be wider than tall and grounded near Y=0.
			if (b.Max.X - b.Min.X) <= (b.Max.Y - b.Min.Y) {
				t.Fatalf("landscape phone bounds should be wider than tall: %v", b)
			}
			if math.Abs(float64(b.Min.Y)) > 0.02 {
				t.Fatalf("landscape phone should be grounded at Y=0, got minY=%.4f", b.Min.Y)
			}
		}
	}
}

func TestFitScreenImage(t *testing.T) {
	// Near-matching phone aspect (390x800 vs 0.4600) skips letterboxing and avoids copying.
	portrait := makeMockScreen(390, 800)
	if got := fitScreenImage(portrait, 0.4600, false); got != portrait {
		t.Fatalf("expected near-matching portrait image to be reused directly without letterboxing")
	}

	// Mismatched aspect (portrait on 16:9 monitor) letterboxes to match target aspect.
	pillarboxed := fitScreenImage(portrait, 1.7801, false)
	gotAspect := float64(pillarboxed.Bounds().Dx()) / float64(pillarboxed.Bounds().Dy())
	if math.Abs(gotAspect-1.7801) > 0.01 {
		t.Fatalf("pillarboxed aspect = %.4f, want ~1.7801", gotAspect)
	}

	// Landscape 90° CCW rotation maps top-left (0,0) -> (0, W-1) so it reads upright when rotZ=-pi/2.
	land := image.NewRGBA(image.Rect(0, 0, 4, 2))
	tl := color.RGBA{R: 255, G: 0, B: 0, A: 255}
	tr := color.RGBA{R: 0, G: 255, B: 0, A: 255}
	bl := color.RGBA{R: 0, G: 0, B: 255, A: 255}
	br := color.RGBA{R: 255, G: 255, B: 0, A: 255}
	land.SetRGBA(0, 0, tl)
	land.SetRGBA(3, 0, tr)
	land.SetRGBA(0, 1, bl)
	land.SetRGBA(3, 1, br)
	rot := rotateRGBA90CCW(land)
	if rot.Bounds().Dx() != 2 || rot.Bounds().Dy() != 4 {
		t.Fatalf("rotated bounds = %v, want 2x4", rot.Bounds())
	}
	if got := rot.RGBAAt(0, 3); got != tl {
		t.Fatalf("rot(0,3) = %v, want TL %v", got, tl)
	}
	if got := rot.RGBAAt(0, 0); got != tr {
		t.Fatalf("rot(0,0) = %v, want TR %v", got, tr)
	}
	if got := rot.RGBAAt(1, 3); got != bl {
		t.Fatalf("rot(1,3) = %v, want BL %v", got, bl)
	}
	if got := rot.RGBAAt(1, 0); got != br {
		t.Fatalf("rot(1,0) = %v, want BR %v", got, br)
	}
}

func BenchmarkBuildDeviceShellScene(b *testing.B) {
	cases := []struct {
		name  string
		shell scenraview.DeviceShell
	}{
		{"phone", scenraview.DeviceShell{Kind: scenraview.DeviceShellPhone, Finish: scenraview.ShellFinishSilver, ScreenWidth: 390, ScreenHeight: 800, Screen: makeMockScreen(390, 800)}},
		{"tablet", scenraview.DeviceShell{Kind: scenraview.DeviceShellTablet, Finish: scenraview.ShellFinishBlue, ScreenWidth: 820, ScreenHeight: 1080, Screen: makeMockScreen(820, 1080)}},
		{"laptop", scenraview.DeviceShell{Kind: scenraview.DeviceShellLaptop, Finish: scenraview.ShellFinishSilver, ScreenWidth: 1200, ScreenHeight: 760, Screen: makeMockScreen(1200, 760)}},
		{"monitor", scenraview.DeviceShell{Kind: scenraview.DeviceShellMonitor, Finish: scenraview.ShellFinishGold, ScreenWidth: 1200, ScreenHeight: 760, Screen: makeMockScreen(1200, 760)}},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				sc, err := buildDeviceShellScene(tc.shell)
				if err != nil || sc == nil {
					b.Fatalf("buildDeviceShellScene(%s): %v", tc.name, err)
				}
			}
		})
	}
}
