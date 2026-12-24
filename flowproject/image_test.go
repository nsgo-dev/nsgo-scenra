package flowproject

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func encodeTestPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	// Fill with semi-transparent pixels to exercise alpha-bearing PNGs.
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 120, G: 180, B: 240, A: 128})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func encodeAnimatedTestGIF(t *testing.T, w, h, frames int) []byte {
	t.Helper()
	pal := color.Palette{
		color.RGBA{R: 220, G: 40, B: 40, A: 255},
		color.RGBA{R: 40, G: 180, B: 60, A: 255},
	}
	g := &gif.GIF{}
	for i := range frames {
		img := image.NewPaletted(image.Rect(0, 0, w, h), pal)
		ci := uint8(i % len(pal))
		for j := range img.Pix {
			img.Pix[j] = ci
		}
		g.Image = append(g.Image, img)
		g.Delay = append(g.Delay, 4)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		t.Fatalf("gif.EncodeAll: %v", err)
	}
	return buf.Bytes()
}

func TestStillFrameDecodesFirstFrameOfAnimatedGIF(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "spin.gif"), encodeAnimatedTestGIF(t, 40, 30, 8), 0o644); err != nil {
		t.Fatal(err)
	}
	pics := Disk.Scan(dir, nil).Assets
	pic := pics["assets/spin.gif"]

	f1 := pic.StillFrame()
	if f1 == nil {
		t.Fatalf("expected stillFrame to decode frame 0 of animated GIF")
	}
	if f1.Rect.Dx() != 40 || f1.Rect.Dy() != 30 {
		t.Fatalf("stillFrame size = %dx%d, want 40x30", f1.Rect.Dx(), f1.Rect.Dy())
	}
	// Frame 0 is red (220, 40, 40, 255).
	got := f1.RGBAAt(0, 0)
	if got.R != 220 || got.G != 40 || got.B != 40 || got.A != 255 {
		t.Fatalf("stillFrame pixel(0,0) = %+v, want red frame 0", got)
	}
	if f2 := pic.StillFrame(); f2 != f1 {
		t.Fatalf("expected stillFrame to be cached on assetBlob")
	}
}

func encodeTestJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func encodeTestGIF(t *testing.T, w, h int) []byte {
	t.Helper()
	pal := color.Palette{color.Transparent, color.White}
	img := image.NewPaletted(image.Rect(0, 0, w, h), pal)
	var buf bytes.Buffer
	if err := gif.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func makeWebPVP8(w, h int) []byte {
	buf := make([]byte, 30)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], 22)
	copy(buf[8:12], "WEBP")
	copy(buf[12:16], "VP8 ")
	binary.LittleEndian.PutUint32(buf[16:20], 10)
	buf[23], buf[24], buf[25] = 0x9d, 0x01, 0x2a
	binary.LittleEndian.PutUint16(buf[26:28], uint16(w))
	binary.LittleEndian.PutUint16(buf[28:30], uint16(h))
	return buf
}

func makeWebPVP8L(w, h int) []byte {
	buf := make([]byte, 25)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], 17)
	copy(buf[8:12], "WEBP")
	copy(buf[12:16], "VP8L")
	binary.LittleEndian.PutUint32(buf[16:20], 5)
	buf[20] = 0x2f
	bits := uint32(w-1) | (uint32(h-1) << 14)
	binary.LittleEndian.PutUint32(buf[21:25], bits)
	return buf
}

func makeWebPVP8X(w, h int) []byte {
	buf := make([]byte, 30)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], 22)
	copy(buf[8:12], "WEBP")
	copy(buf[12:16], "VP8X")
	binary.LittleEndian.PutUint32(buf[16:20], 10)
	wm1, hm1 := w-1, h-1
	buf[24], buf[25], buf[26] = byte(wm1), byte(wm1>>8), byte(wm1>>16)
	buf[27], buf[28], buf[29] = byte(hm1), byte(hm1>>8), byte(hm1>>16)
	return buf
}

func TestDecodeImageSizeFormats(t *testing.T) {
	cases := []struct {
		name  string
		data  []byte
		wantW int
		wantH int
	}{
		{"png", encodeTestPNG(t, 48, 32), 48, 32},
		{"jpeg", encodeTestJPEG(t, 64, 40), 64, 40},
		{"gif", encodeTestGIF(t, 24, 16), 24, 16},
		{"webp-vp8", makeWebPVP8(120, 80), 120, 80},
		{"webp-vp8l", makeWebPVP8L(320, 180), 320, 180},
		{"webp-vp8x", makeWebPVP8X(512, 256), 512, 256},
		{"invalid", []byte("not-an-image"), 0, 0},
		{"empty", nil, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w, h := decodeImageSize(tc.data)
			if w != tc.wantW || h != tc.wantH {
				t.Fatalf("decodeImageSize(%s) = (%d, %d), want (%d, %d)", tc.name, w, h, tc.wantW, tc.wantH)
			}
		})
	}
}

func TestScanCachesImageDimensions(t *testing.T) {
	dir := t.TempDir()
	assetsDir := filepath.Join(dir, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assetsDir, "plate.png"), encodeTestPNG(t, 48, 36), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assetsDir, "dock.webp"), makeWebPVP8L(96, 24), 0o644); err != nil {
		t.Fatal(err)
	}
	p := Disk.Scan(dir, nil)
	pics, cache := p.Assets, p.Cache
	if w, h := pics["assets/plate.png"].Dimensions(); w != 48 || h != 36 {
		t.Fatalf("plate.png cached size = (%d, %d), want (48, 36)", w, h)
	}
	if w, h := pics["assets/dock.webp"].Dimensions(); w != 96 || h != 24 {
		t.Fatalf("dock.webp cached size = (%d, %d), want (96, 24)", w, h)
	}
	// Second scan reuses cached dimensions via the shared assetBlob.
	pics2 := Disk.Scan(dir, cache).Assets
	if pics2["assets/plate.png"].blob != pics["assets/plate.png"].blob {
		t.Fatalf("rescan did not reuse plate.png assetBlob")
	}
	if w, h := pics2["assets/plate.png"].Dimensions(); w != 48 || h != 36 {
		t.Fatalf("rescan plate.png size = (%d, %d), want (48, 36)", w, h)
	}
}
