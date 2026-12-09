package flowfile

import (
	"fmt"
	"slices"
	"strings"
)

// Image rendering modes rendering= takes, controlling how raster images
// scale: smoothly by default, or pixelated (nearest-neighbor) for pixel
// art.
const (
	ImageRenderingSmooth    = "smooth"
	ImageRenderingPixelated = "pixelated"
)

// ImageRenderings are the values rendering= takes on an image element.
var ImageRenderings = []string{ImageRenderingSmooth, ImageRenderingPixelated}

// ParseImageRendering validates a rendering= attribute value.
func ParseImageRendering(s string) (string, error) {
	if !slices.Contains(ImageRenderings, s) {
		return "", fmt.Errorf("unknown rendering %q; use %s", s, strings.Join(ImageRenderings, ", "))
	}
	return s, nil
}

// ImageRendering returns the element's image rendering mode:
// ImageRenderingPixelated when rendering=pixelated, and
// ImageRenderingSmooth otherwise.
func (el Element) ImageRendering() string {
	if el.Attr("rendering") == ImageRenderingPixelated {
		return ImageRenderingPixelated
	}
	return ImageRenderingSmooth
}
