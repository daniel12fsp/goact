package layout

import (
	"testing"

	"toolkit/flex"
	"toolkit/render"
	"toolkit/styles"
)

func TestHitRegionFocusAutoFromFocusedStyle(t *testing.T) {
	t.Parallel()

	node := render.RenderNode{
		Kind:         render.KindView,
		FocusedStyle: styles.ID("focus-style"),
	}
	root := flex.Row(&node)
	flex.WithContainer(root, flex.WithSize(100, 40))
	flex.WithItem(&root.Children[0], flex.WithItemWidth(100))

	_, regions := LayoutNode(root, flex.Rect{Width: 100, Height: 40})

	if len(regions) != 1 {
		t.Fatalf("regions = %d, want 1", len(regions))
	}
	if !regions[0].Focusable {
		t.Fatal("focused style should make FocusAuto region focusable")
	}
	if regions[0].FocusabilitySource != "styles.focus" {
		t.Fatalf("source = %q, want styles.focus", regions[0].FocusabilitySource)
	}
}

func TestHitRegionFocusDisabledOverridesFocusedStyle(t *testing.T) {
	t.Parallel()

	node := render.RenderNode{
		Kind:         render.KindView,
		FocusedStyle: styles.ID("focus-style"),
		FocusMode:    render.FocusDisabled,
	}
	root := flex.Row(&node)
	flex.WithContainer(root, flex.WithSize(100, 40))
	flex.WithItem(&root.Children[0], flex.WithItemWidth(100))

	_, regions := LayoutNode(root, flex.Rect{Width: 100, Height: 40})

	if len(regions) != 0 {
		t.Fatalf("regions = %d, want 0", len(regions))
	}
}

func TestHitRegionFocusEnabledWithoutStyle(t *testing.T) {
	t.Parallel()

	node := render.RenderNode{
		Kind:      render.KindView,
		FocusMode: render.FocusEnabled,
	}
	root := flex.Row(&node)
	flex.WithContainer(root, flex.WithSize(100, 40))
	flex.WithItem(&root.Children[0], flex.WithItemWidth(100))

	_, regions := LayoutNode(root, flex.Rect{Width: 100, Height: 40})

	if len(regions) != 1 {
		t.Fatalf("regions = %d, want 1", len(regions))
	}
	if regions[0].FocusabilitySource != "FocusEnabled" {
		t.Fatalf("source = %q, want FocusEnabled", regions[0].FocusabilitySource)
	}
}
