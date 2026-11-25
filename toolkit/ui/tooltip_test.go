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

func TestMultilineTooltip(t *testing.T) {
	foreground := &components.RenderColor{R: 255, A: 255}
	node := multilineTooltip("February 2024\nMo\tTu\n26\t[27]", foreground)
	if node.Style.Direction != "column" || len(node.Children) != 3 {
		t.Fatalf("unexpected layout: %+v", node)
	}
	if node.Children[0].Children[0].Text != "February 2024" {
		t.Fatal("missing heading")
	}
	for _, row := range node.Children[1:] {
		if len(row.Children) != 2 {
			t.Fatal("missing cells")
		}
		for _, cell := range row.Children {
			if cell.Style.Width != 36 || cell.Style.Color != foreground {
				t.Fatal("missing cell formatting")
			}
		}
	}
	surface := &tooltipTestSurface{}
	rt := &FrameworkRuntime{surface: surface, canvasRenderer: &tooltipTestRenderer{}}
	rt.hover(10, 20, "month\nMo\tTu")
	if surface.image == nil {
		t.Fatal("missing multiline popup")
	}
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
