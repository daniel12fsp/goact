package image

import (
	"testing"

	"toolkit/ui"
)

type componentFakeProvider struct {
	pixels []byte
	width  int
	height int
}

func (p componentFakeProvider) Load(string) ([]byte, int, int, error) {
	return p.pixels, p.width, p.height, nil
}

func TestComponentRenderUsesExplicitSizeAsFlexItem(t *testing.T) {
	t.Parallel()
	c := NewWithProvider("icon", componentFakeProvider{pixels: []byte{255, 0, 0, 255}, width: 512, height: 512}, WithWidth(24), WithHeight(25))

	n := c.Render(nil)
	if n.Item == nil {
		t.Fatal("Item = nil, want explicit flex item")
	}
	if n.Item.Width != 24 || n.Item.Height != 25 {
		t.Fatalf("Item size = %.0fx%.0f, want 24x25", n.Item.Width, n.Item.Height)
	}
	props, ok := n.Props.(*ui.ImageProps)
	if !ok {
		t.Fatalf("Props = %T, want *ui.ImageProps", n.Props)
	}
	if props.ImgWidth != 512 || props.ImgHeight != 512 {
		t.Fatalf("Image source size = %dx%d, want 512x512", props.ImgWidth, props.ImgHeight)
	}
}

func TestComponentRenderUsesLoadedSizeAsFlexItem(t *testing.T) {
	t.Parallel()
	c := NewWithProvider("icon", componentFakeProvider{pixels: []byte{255, 0, 0, 255}, width: 13, height: 17})

	n := c.Render(nil)
	if n.Item == nil {
		t.Fatal("Item = nil, want intrinsic flex item")
	}
	if n.Item.Width != 13 || n.Item.Height != 17 {
		t.Fatalf("Item size = %.0fx%.0f, want 13x17", n.Item.Width, n.Item.Height)
	}
}
