package scenraview

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

// transparentPNG builds a 2x2 RGBA PNG whose (0,0) pixel is fully transparent
// and whose (1,1) pixel is opaque red.
func transparentPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.SetNRGBA(1, 1, color.NRGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// transparentWebP is a valid 2x2 lossless VP8L WebP with alpha transparency:
// (0,0) is transparent and (1,1) is opaque red.
var transparentWebP = []byte{
	0x52, 0x49, 0x46, 0x46, 0x1e, 0x00, 0x00, 0x00,
	0x57, 0x45, 0x42, 0x50, 0x56, 0x50, 0x38, 0x4c,
	0x11, 0x00, 0x00, 0x00, 0x2f, 0x01, 0x40, 0x00,
	0x10, 0x0f, 0x10, 0xf3, 0x1f, 0xf3, 0x1f, 0x8c,
	0x11, 0x88, 0xe8, 0x7f, 0x08, 0x00,
}

func TestLoadedImagesPreserveAlphaTransparency(t *testing.T) {
	pngBytes := transparentPNG(t)
	dir := folderOfFiles(t, map[string]string{
		"assets/sprite.png":  string(pngBytes),
		"assets/sprite.webp": string(transparentWebP),
		"home.scenra": `design
box class="h-4 bg-muted"
end
box class="h-4 bg-zinc-900"
end
box class="bg-emerald-500 p-4 gap-2"
  image "PNG sprite" src="assets/sprite.png" class="w-16 h-16"
  image "WebP sprite" src="assets/sprite.webp" class="w-16 h-16"
end
image "Remote sprite" src="https://example.com/sprite.png" class="w-16 h-16"
image "Framed sprite" src="assets/sprite.png" class="w-16 h-16 bg-zinc-900"
image "Empty" class="w-16 h-16"
image "Missing" src="assets/missing.png" class="w-16 h-16"
`,
	})
	app, e := startEditor(t)
	openPath(t, app, e, filepath.Join(dir, "home.scenra"))
	app.WaitUntil(5*time.Second, func() bool {
		return len(app.Find("id:element-0/2.0").Image.Source.Data) == len(pngBytes)
	})

	mutedBg := app.Find("id:element-0/0").Style.Background
	zincBg := app.Find("id:element-0/1").Style.Background
	if mutedBg&0xff == 0 || zincBg&0xff == 0 || mutedBg == zincBg {
		t.Fatalf("unexpected reference colors: muted=%#x zinc=%#x", uint32(mutedBg), uint32(zincBg))
	}

	// Loaded transparent PNG over a colored panel keeps an unset (transparent) background.
	panel := app.Find("id:element-0/2")
	if panel.Style.Background&0xff == 0 {
		t.Fatal("backdrop panel has transparent background")
	}
	pngView := app.Find("id:element-0/2.0")
	if pngView.Kind != nsgotest.KindImage {
		t.Fatalf("png sprite kind = %v, want %v", pngView.Kind, nsgotest.KindImage)
	}
	if pngView.Style.Background != 0 {
		t.Fatalf("loaded PNG background = %#x, want 0 (unset)", uint32(pngView.Style.Background))
	}
	if !bytes.Equal(pngView.Image.Source.Data, pngBytes) {
		t.Fatal("loaded PNG data does not match asset")
	}
	decoded, err := png.Decode(bytes.NewReader(pngView.Image.Source.Data))
	if err != nil {
		t.Fatalf("decode loaded PNG: %v", err)
	}
	if _, _, _, a := decoded.At(0, 0).RGBA(); a != 0 {
		t.Fatalf("PNG pixel (0,0) alpha = %d, want 0", a)
	}
	if _, _, _, a := decoded.At(1, 1).RGBA(); a == 0 {
		t.Fatal("PNG pixel (1,1) alpha = 0, want opaque")
	}

	// Loaded transparent WebP over a colored panel keeps a transparent background.
	webpView := app.Find("id:element-0/2.1")
	if webpView.Kind != nsgotest.KindImage {
		t.Fatalf("webp sprite kind = %v, want %v", webpView.Kind, nsgotest.KindImage)
	}
	if webpView.Style.Background != 0 {
		t.Fatalf("loaded WebP background = %#x, want 0 (unset)", uint32(webpView.Style.Background))
	}
	if !bytes.Equal(webpView.Image.Source.Data, transparentWebP) {
		t.Fatal("loaded WebP data does not match asset")
	}

	// Loaded remote URL image does not apply bg-muted by default.
	urlView := app.Find("id:element-0/3")
	if urlView.Kind != nsgotest.KindImage {
		t.Fatalf("URL sprite kind = %v, want %v", urlView.Kind, nsgotest.KindImage)
	}
	if urlView.Style.Background != 0 {
		t.Fatalf("loaded URL image background = %#x, want 0 (unset)", uint32(urlView.Style.Background))
	}
	if urlView.Image.Source.URI != "https://example.com/sprite.png" {
		t.Fatalf("loaded URL image source = %+v", urlView.Image.Source)
	}

	// Explicit background class on a loaded image still takes effect.
	framedView := app.Find("id:element-0/4")
	if framedView.Kind != nsgotest.KindImage {
		t.Fatalf("framed sprite kind = %v, want %v", framedView.Kind, nsgotest.KindImage)
	}
	if framedView.Style.Background != zincBg {
		t.Fatalf("framed image background = %v, want %v", framedView.Style.Background, zincBg)
	}

	// Placeholders (empty src or missing asset) retain bg-muted.
	for _, tc := range []struct {
		name string
		id   string
	}{
		{"empty src", "id:element-0/5"},
		{"missing asset", "id:element-0/6"},
	} {
		v := app.Find(tc.id)
		if v.Kind == nsgotest.KindImage {
			t.Fatalf("%s rendered as loaded image instead of placeholder", tc.name)
		}
		if v.Style.Background != mutedBg {
			t.Fatalf("%s placeholder background = %v, want %v", tc.name, v.Style.Background, mutedBg)
		}
	}
}
