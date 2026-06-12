package ui

import (
	"context"
	"testing"

	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
)

type sizedComponent struct{}

func (sizedComponent) IsNodeChild() {}
func (sizedComponent) Render(ComponentProps) *Node {
	return Col([]Option{ItemWidth(360), ItemHeight(178)})
}

func TestConvertFlexContainerFocusProps(t *testing.T) {
	t.Parallel()

	root := Col([]Option{
		WithInstanceKey("pane-left"),
		WithTabIndex(2),
		WithAutoFocus(),
		WithFocused(NewStyle(Background(RGB(1, 2, 3)))),
		WithFocusVisible(NewStyle(Border(RGB(4, 5, 6), 1))),
	})

	tree, _ := Convert(root, context.Background(), nil, nil)
	if tree.Root.InstanceKey != "pane-left" {
		t.Fatalf("InstanceKey = %q, want pane-left", tree.Root.InstanceKey)
	}
	if tree.Root.TabIndex != 2 {
		t.Fatalf("TabIndex = %d, want 2", tree.Root.TabIndex)
	}
	if !tree.Root.AutoFocus {
		t.Fatal("AutoFocus should propagate to flex container render node")
	}
	if tree.Root.NodeStatus&render.StatusFocused != 0 {
		t.Fatal("AutoFocus should not set focused status before pipeline focus state")
	}
	if tree.Root.FocusedStyle == "" {
		t.Fatal("FocusedStyle should be registered on flex container")
	}
	if tree.Root.FocusVisibleStyle == "" {
		t.Fatal("FocusVisibleStyle should be registered on flex container")
	}

	_, regions := layout.LayoutNode(&tree.Root, flex.Rect{Width: 100, Height: 40})
	if len(regions) != 1 {
		t.Fatalf("regions = %d, want 1", len(regions))
	}
	if !regions[0].Focusable || !regions[0].AutoFocus || regions[0].TabIndex != 2 {
		t.Fatalf("region focus metadata = focusable:%v auto:%v tab:%d", regions[0].Focusable, regions[0].AutoFocus, regions[0].TabIndex)
	}
}

func TestConvertTintsImagePixelsFromForeground(t *testing.T) {
	t.Parallel()

	root := Image("icon.svg",
		WithStyle(NewStyle(Foreground(RGBA(10, 20, 30, 128)))),
	)
	loader := func(string) ([]byte, int, int, error) {
		return []byte{
			255, 255, 255, 255,
			255, 255, 255, 128,
			0, 0, 0, 0,
		}, 3, 1, nil
	}

	tree, _ := Convert(root, context.Background(), loader, nil)
	got := tree.Root.ImagePixels
	want := []byte{
		10, 20, 30, 128,
		10, 20, 30, 64,
		0, 0, 0, 0,
	}
	if len(got) != len(want) {
		t.Fatalf("ImagePixels len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ImagePixels[%d] = %d, want %d; got=%v", i, got[i], want[i], got)
		}
	}
}

func TestConvertPreservesFlexItemMetadataAfterResolve(t *testing.T) {
	t.Parallel()

	root := Col([]Option{
		JustifyContent(flex.JustifyCenter),
		AlignItems(flex.AlignItemsCenter),
	}, sizedComponent{})

	tree, _ := Convert(root, context.Background(), nil, nil)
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
