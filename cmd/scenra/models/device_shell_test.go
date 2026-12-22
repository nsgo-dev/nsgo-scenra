package models

import (
	"context"
	"image"
	"image/color"
	"image/png"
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
	}
}
