package flowproject

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/draw"
	"image/gif"
)

// decodeImageSize reads the intrinsic pixel dimensions of a PNG, JPEG,
// GIF or WebP image from its header bytes. It returns (0, 0) when the
// format is unrecognized or truncated.
func decodeImageSize(data []byte) (int, int) {
	if len(data) == 0 {
		return 0, 0
	}
	if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil && cfg.Width > 0 && cfg.Height > 0 {
		return cfg.Width, cfg.Height
	}
	return decodeWebPSize(data)
}

// decodeWebPSize parses the width and height from a RIFF/WEBP header
// (VP8, VP8L or VP8X bitstream).
func decodeWebPSize(data []byte) (int, int) {
	if len(data) < 25 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return 0, 0
	}
	switch string(data[12:16]) {
	case "VP8 ":
		// Lossy keyframe: 3-byte frame tag, 3-byte start code 0x9d 0x01 0x2a,
		// then 16-bit LE width and height (lower 14 bits each).
		if len(data) < 30 || data[23] != 0x9d || data[24] != 0x01 || data[25] != 0x2a {
			return 0, 0
		}
		w := int(binary.LittleEndian.Uint16(data[26:28]) & 0x3fff)
		h := int(binary.LittleEndian.Uint16(data[28:30]) & 0x3fff)
		if w > 0 && h > 0 {
			return w, h
		}
	case "VP8L":
		// Lossless: signature byte 0x2f at offset 20, followed by 14-bit
		// (width-1) and 14-bit (height-1) packed in a 32-bit LE word.
		if data[20] != 0x2f {
			return 0, 0
		}
		bits := binary.LittleEndian.Uint32(data[21:25])
		w := int(bits&0x3fff) + 1
		h := int((bits>>14)&0x3fff) + 1
		if w > 0 && h > 0 {
			return w, h
		}
	case "VP8X":
		// Extended: 24-bit LE (width-1) at 24..26, 24-bit LE (height-1) at 27..29.
		if len(data) < 30 {
			return 0, 0
		}
		w := (int(data[24]) | int(data[25])<<8 | int(data[26])<<16) + 1
		h := (int(data[27]) | int(data[28])<<8 | int(data[29])<<16) + 1
		if w > 0 && h > 0 {
			return w, h
		}
	}
	return 0, 0
}

// decodeGIFStillFrame decodes only the first frame of a GIF into an *image.RGBA
// so static thumbnails (such as Home covers) avoid decoding and animating all
// frames of large animated GIFs (workaround until core.Image exposes a Still
// option: https://github.com/nsgo-dev/nsgo/issues/3745). Returns nil for
// non-GIF or undecodable data.
func decodeGIFStillFrame(data []byte) *image.RGBA {
	if len(data) < 6 || (!bytes.HasPrefix(data, []byte("GIF87a")) && !bytes.HasPrefix(data, []byte("GIF89a"))) {
		return nil
	}
	img, err := gif.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	b := img.Bounds()
	if b.Empty() {
		return nil
	}
	if rgba, ok := img.(*image.RGBA); ok && b.Min == (image.Point{}) {
		return rgba
	}
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	return rgba
}
