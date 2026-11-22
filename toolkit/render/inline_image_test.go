package render

import (
	"image"
	"image/color"
	"testing"

	"toolkit/ui/components"
)

func TestInlineImagesCenteredInBar(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	red := color.NRGBA{R: 255, A: 255}
	source.SetNRGBA(0, 0, red)
	renderer := &canvasRenderer{}
	icon := &components.RenderNode{Type: components.RenderNodeImage, Image: source, Style: components.RenderStyle{Width: 24}}
	width, height := renderer.measureNodeDimensions(icon)
	if width != 24 || height != 24 {
		t.Fatalf("icon measured %dx%d, want 24x24", width, height)
	}
	root := &components.RenderNode{
		Type:     components.RenderNodeContainer,
		Children: []*components.RenderNode{icon, icon},
		Style:    components.RenderStyle{Width: 52, Gap: 4, Padding: [4]int{0, 10, 0, 10}},
	}
	canvas := NewCanvas(72, 30, nil)
	renderer.renderNodeToImage(root, canvas, 0, 0, 72, 30)
	for _, x := range []int{10, 33, 38, 61} {
		for y := 0; y < 30; y++ {
			want := color.RGBA{}
			if y >= 3 && y < 27 {
				want = color.RGBA{R: 255, A: 255}
			}
			if got := canvas.Image().RGBAAt(x, y); got != want {
				t.Fatalf("pixel (%d,%d) = %v, want %v", x, y, got, want)
			}
		}
	}
}

func TestInlineImage(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	source.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	canvas := NewCanvas(8, 8, nil)
	renderer := &canvasRenderer{}
	node := &components.RenderNode{Type: components.RenderNodeImage, Image: source, Style: components.RenderStyle{Width: 4}}
	renderer.renderImageWithFallback(node, canvas, 0, 0, 4, 4)
	if got := canvas.Image().RGBAAt(3, 3); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatal(got)
	}
	if scaledInlineImage(source, 1) != source || scaledInlineImage(source, 0) != source {
		t.Fatal("unnecessary copy of inline image")
	}
}
