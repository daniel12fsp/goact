package ui

import (
	"context"
	"testing"

	"toolkit/flex"
	"toolkit/layout"
)

type sizedComponent struct{}

func (sizedComponent) Render(any) *Node {
	return Col(ItemWidth(360), ItemHeight(178))
}

func TestConvertPreservesFlexItemMetadataAfterResolve(t *testing.T) {
	t.Parallel()

	root := Col(
		JustifyContent(JustifyCenter),
		AlignItems(AlignCenter),
		sizedComponent{},
	)

	tree, _ := Convert(root, context.Background(), nil)
	if len(tree.Root.Children) != 1 {
		t.Fatalf("root children = %d, want 1", len(tree.Root.Children))
	}

	item := flex.ItemFor(&tree.Root.Children[0])
	if item.Width != 360 || item.Height != 178 {
		t.Fatalf("child flex item = %+v, want width=360 height=178", item)
	}

	positioned, _ := layout.LayoutNode(&tree.Root, flex.Rect{Width: 640, Height: 480})
	if len(positioned) < 2 {
		t.Fatalf("positioned nodes = %d, want >= 2", len(positioned))
	}
	got := positioned[1].Rect
	want := flex.Rect{X: 140, Y: 151, Width: 360, Height: 178}
	if got != want {
		t.Fatalf("child rect = %+v, want %+v", got, want)
	}
}
