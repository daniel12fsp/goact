package ui

import (
	"image"
	"testing"
	renderpkg "toolkit/render"
	"toolkit/ui/components"
)

type tooltipTestSurface struct {
	testSurface
	image image.Image
	x, y  int
}

func (s *tooltipTestSurface) ShowTooltip(img image.Image, x, y int) error {
	s.image, s.x, s.y = img, x, y
	return nil
}

type tooltipTestRenderer struct {
	testCanvasRenderer
	text string
}

func (r *tooltipTestRenderer) Image(trees []*components.RenderTree, w, h int, _, _ *components.RenderColor, _ []components.LayoutUnit) (*image.RGBA, []renderpkg.ClickRegion, error) {
	r.text = trees[0].Root.Text
	return image.NewRGBA(image.Rect(0, 0, w, h)), nil, nil
}

func TestRuntimeHoverPresentsAndDismissesTooltip(t *testing.T) {
	surface := &tooltipTestSurface{}
	renderer := &tooltipTestRenderer{}
	rt := &FrameworkRuntime{surface: surface, canvasRenderer: renderer}
	rt.hover(42, 12, "RAM: 4 / 8 GiB")
	if surface.image == nil || renderer.text != "RAM: 4 / 8 GiB" || surface.x != 42 || surface.y != 12 {
		t.Fatal("hover did not render tooltip popup")
	}
	rt.hover(-1, -1, "")
	if surface.image != nil {
		t.Fatal("tooltip not dismissed")
	}
	rt.surface = testSurface{}
	rt.hover(0, 0, "unsupported surface")
}
