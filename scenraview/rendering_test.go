package scenraview

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

func TestImageSamplingMappingAndCanvasHelper(t *testing.T) {
	pixelEl := flowfile.Element{
		Kind:  "image",
		Text:  "Hero",
		Attrs: map[string]string{"src": "assets/hero.png", "rendering": flowfile.ImageRenderingPixelated},
	}
	smoothEl := flowfile.Element{
		Kind:  "image",
		Text:  "Photo",
		Attrs: map[string]string{"src": "assets/photo.png", "rendering": flowfile.ImageRenderingSmooth},
	}
	defaultEl := flowfile.Element{
		Kind:  "image",
		Text:  "Default",
		Attrs: map[string]string{"src": "assets/default.png"},
	}

	if got := imageSampling(pixelEl); got != core.ImageSamplingNearest {
		t.Fatalf("imageSampling(pixelated) = %v, want ImageSamplingNearest", got)
	}
	if got := imageSampling(smoothEl); got != core.ImageSamplingSmooth {
		t.Fatalf("imageSampling(smooth) = %v, want ImageSamplingSmooth", got)
	}
	if got := imageSampling(defaultEl); got != core.ImageSamplingSmooth {
		t.Fatalf("imageSampling(default) = %v, want ImageSamplingSmooth", got)
	}

	// Canvas helper sets SetImageSmoothing(false) for pixelated and true for smooth/default.
	if got := applyImageSampling(core.NewDrawing(nil), pixelEl); got == nil {
		t.Fatal("applyImageSampling(pixelEl) returned nil")
	}
	if got := applyImageSampling(core.NewDrawing(nil), smoothEl); got == nil {
		t.Fatal("applyImageSampling(smoothEl) returned nil")
	}

	// elementBody maps rendering=pixelated to core.Image{Sampling: core.ImageSamplingNearest}.
	sel := selection{
		assets: flowproject.Assets{
			"assets/hero.png":    {Data: []byte("png")},
			"assets/default.png": {Data: []byte("png")},
		},
	}
	pixelNode := elementBody(nil, pixelEl, []int{0}, sel)
	pixelImg, ok := pixelNode.(core.Image)
	if !ok {
		t.Fatalf("elementBody(pixelEl) = %T, want core.Image", pixelNode)
	}
	if pixelImg.Sampling != core.ImageSamplingNearest {
		t.Fatalf("pixelImg.Sampling = %v, want ImageSamplingNearest", pixelImg.Sampling)
	}

	defaultNode := elementBody(nil, defaultEl, []int{1}, sel)
	defaultImg, ok := defaultNode.(core.Image)
	if !ok {
		t.Fatalf("elementBody(defaultEl) = %T, want core.Image", defaultNode)
	}
	if defaultImg.Sampling != core.ImageSamplingSmooth {
		t.Fatalf("defaultImg.Sampling = %v, want ImageSamplingSmooth", defaultImg.Sampling)
	}

	// Component use override <name>.rendering=pixelated reaches core.Image.Sampling.
	part := flowfile.Part{
		UI: []flowfile.Element{
			{Kind: "image", Text: "Sprite", Attrs: map[string]string{"name": "pic", "src": "assets/hero.png"}},
		},
	}
	useEl := flowfile.Element{
		Kind:  "use",
		Text:  "sprite",
		Attrs: map[string]string{"pic.rendering": flowfile.ImageRenderingPixelated},
	}
	drawn := flowfile.Instance(useEl, part)
	overriddenNode := elementBody(nil, drawn[0], []int{2}, sel)
	overriddenImg, ok := overriddenNode.(core.Image)
	if !ok {
		t.Fatalf("elementBody(overridden) = %T, want core.Image", overriddenNode)
	}
	if overriddenImg.Sampling != core.ImageSamplingNearest {
		t.Fatalf("overriddenImg.Sampling = %v, want ImageSamplingNearest", overriddenImg.Sampling)
	}
}
