package flex

import (
	"fmt"
	"strings"
	"testing"

	"toolkit/render"
)

func TestRow_Kind(t *testing.T) {
	n := Row()
	if n.Kind != KindRow {
		t.Errorf("Row().Kind = %v, want %v", n.Kind, KindRow)
	}
}

func TestCol_Kind(t *testing.T) {
	n := Col()
	if n.Kind != KindCol {
		t.Errorf("Col().Kind = %v, want %v", n.Kind, KindCol)
	}
}

func TestRow_Children(t *testing.T) {
	c1 := &render.RenderNode{Kind: render.KindView}
	c2 := &render.RenderNode{Kind: render.KindText}
	n := Row(c1, c2)

	if len(n.Children) != 2 {
		t.Fatalf("Row().Children len = %d, want 2", len(n.Children))
	}
	if n.Children[0].Kind != render.KindView {
		t.Errorf("Child 0 kind = %v, want %v", n.Children[0].Kind, render.KindView)
	}
	if n.Children[1].Kind != render.KindText {
		t.Errorf("Child 1 kind = %v, want %v", n.Children[1].Kind, render.KindText)
	}
}

func TestCol_Children(t *testing.T) {
	c1 := &render.RenderNode{Kind: render.KindStack}
	n := Col(c1)

	if len(n.Children) != 1 {
		t.Fatalf("Col().Children len = %d, want 1", len(n.Children))
	}
	if n.Children[0].Kind != render.KindStack {
		t.Errorf("Child 0 kind = %v, want %v", n.Children[0].Kind, render.KindStack)
	}
}

func TestNilChildFiltering_Row(t *testing.T) {
	c1 := &render.RenderNode{Kind: render.KindView}
	n := Row(c1, nil, nil, c1)

	if len(n.Children) != 2 {
		t.Errorf("Row() with nil children len = %d, want 2", len(n.Children))
	}
}

func TestNilChildFiltering_Col(t *testing.T) {
	n := Col(nil, nil)
	if n.Children != nil {
		t.Errorf("Col() with all nil children: got %v, want nil", n.Children)
	}
}

func TestNilChildFiltering_AllNil(t *testing.T) {
	r := Row(nil, nil, nil)
	if r.Children != nil {
		t.Errorf("Row() with all nil children: got %v, want nil", r.Children)
	}

	c := Col(nil)
	if c.Children != nil {
		t.Errorf("Col() with all nil children: got %v, want nil", c.Children)
	}
}

func TestContainerMetadata(t *testing.T) {
	n := &render.RenderNode{}
	WithContainer(n, WithGap(10), WithDirection(DirectionColumn))

	c := ContainerFor(n)
	if c.Gap != 10 {
		t.Errorf("ContainerFor().Gap = %v, want 10", c.Gap)
	}
	if c.Direction != DirectionColumn {
		t.Errorf("ContainerFor().Direction = %v, want DirectionColumn", c.Direction)
	}
}

func TestContainerMetadata_Defaults(t *testing.T) {
	n := &render.RenderNode{}
	WithContainer(n)

	c := ContainerFor(n)
	if c.Direction != DirectionRow {
		t.Errorf("ContainerFor().Direction = %v, want DirectionRow (default)", c.Direction)
	}
	if c.AlignItems != AlignItemsStretch {
		t.Errorf("ContainerFor().AlignItems = %v, want AlignItemsStretch (default)", c.AlignItems)
	}
}

func TestContainerMetadata_MultipleOptions(t *testing.T) {
	n := &render.RenderNode{}
	WithContainer(n,
		WithWrap(WrapWrap),
		WithJustifyContent(JustifyCenter),
		WithAlignItems(AlignItemsFlexEnd),
		WithSize(300, 200),
		WithGap(8),
	)

	c := ContainerFor(n)
	if c.Wrap != WrapWrap {
		t.Errorf("Wrap = %v, want WrapWrap", c.Wrap)
	}
	if c.JustifyContent != JustifyCenter {
		t.Errorf("JustifyContent = %v, want JustifyCenter", c.JustifyContent)
	}
	if c.AlignItems != AlignItemsFlexEnd {
		t.Errorf("AlignItems = %v, want AlignItemsFlexEnd", c.AlignItems)
	}
	if c.Width != 300 {
		t.Errorf("Width = %v, want 300", c.Width)
	}
	if c.Height != 200 {
		t.Errorf("Height = %v, want 200", c.Height)
	}
	if c.Gap != 8 {
		t.Errorf("Gap = %v, want 8", c.Gap)
	}
}

func TestItemMetadata(t *testing.T) {
	n := &render.RenderNode{}
	flexEnd := AlignSelfFlexEnd
	WithItem(n,
		WithItemWidth(100),
		WithItemHeight(50),
		WithItemGrow(1),
		WithItemShrink(0.5),
		WithItemAlignSelf(flexEnd),
	)

	it := ItemFor(n)
	if it.Width != 100 {
		t.Errorf("ItemFor().Width = %v, want 100", it.Width)
	}
	if it.Height != 50 {
		t.Errorf("ItemFor().Height = %v, want 50", it.Height)
	}
	if it.Grow != 1 {
		t.Errorf("ItemFor().Grow = %v, want 1", it.Grow)
	}
	if it.Shrink != 0.5 {
		t.Errorf("ItemFor().Shrink = %v, want 0.5", it.Shrink)
	}
	if it.AlignSelf == nil {
		t.Fatal("ItemFor().AlignSelf = nil, want non-nil")
	}
	if *it.AlignSelf != flexEnd {
		t.Errorf("ItemFor().AlignSelf = %v, want %v", *it.AlignSelf, flexEnd)
	}
}

func TestItemMetadata_Defaults(t *testing.T) {
	n := &render.RenderNode{}
	WithItem(n)

	it := ItemFor(n)
	if it.Width != 0 {
		t.Errorf("ItemFor().Width = %v, want 0", it.Width)
	}
	if it.Grow != 0 {
		t.Errorf("ItemFor().Grow = %v, want 0", it.Grow)
	}
	if it.AlignSelf != nil {
		t.Errorf("ItemFor().AlignSelf = %v, want nil", it.AlignSelf)
	}
}

func TestItemMetadata_MinMax(t *testing.T) {
	n := &render.RenderNode{}
	WithItem(n,
		WithItemMinWidth(50),
		WithItemMaxWidth(200),
		WithItemMinHeight(30),
		WithItemMaxHeight(150),
	)

	it := ItemFor(n)
	if it.MinWidth != 50 {
		t.Errorf("MinWidth = %v, want 50", it.MinWidth)
	}
	if it.MaxWidth != 200 {
		t.Errorf("MaxWidth = %v, want 200", it.MaxWidth)
	}
	if it.MinHeight != 30 {
		t.Errorf("MinHeight = %v, want 30", it.MinHeight)
	}
	if it.MaxHeight != 150 {
		t.Errorf("MaxHeight = %v, want 150", it.MaxHeight)
	}
}

func TestMetadata_Independence(t *testing.T) {
	a, b := &render.RenderNode{}, &render.RenderNode{}
	WithContainer(a, WithGap(5))
	WithItem(b, WithItemGrow(2))

	ca := ContainerFor(a)
	if ca.Gap != 5 {
		t.Errorf("Container A Gap = %v, want 5", ca.Gap)
	}
	ib := ItemFor(b)
	if ib.Grow != 2 {
		t.Errorf("Item B Grow = %v, want 2", ib.Grow)
	}

	// A should have no item, B no container.
	ia := ItemFor(a)
	if ia.Grow != 0 {
		t.Errorf("Item A Grow = %v, want 0 (unset)", ia.Grow)
	}
	cb := ContainerFor(b)
	if cb.Gap != 0 {
		t.Errorf("Container B Gap = %v, want 0 (unset)", cb.Gap)
	}
}

func TestRow_DoesNotSetContainerMetadata(t *testing.T) {
	n := Row()
	c := ContainerFor(n)
	if c.Direction != 0 {
		t.Errorf("Row() set container metadata unexpectedly: %+v", c)
	}
}

func TestCol_DoesNotSetContainerMetadata(t *testing.T) {
	n := Col()
	c := ContainerFor(n)
	if c.Direction != 0 {
		t.Errorf("Col() set container metadata unexpectedly: %+v", c)
	}
}

func TestMust_ReturnsNode(t *testing.T) {
	n := &render.RenderNode{Kind: render.KindView}
	result := Must(n, nil)
	if result != n {
		t.Errorf("Must(n, nil) = %v, want %v", result, n)
	}
}

func TestMust_PanicsOnError(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Must did not panic on error")
		}
		err, ok := r.(error)
		if !ok {
			t.Fatalf("Must panic value = %T(%v), want error", r, r)
		}
		if err.Error() != "test error" {
			t.Errorf("Must panic error = %q, want %q", err.Error(), "test error")
		}
	}()
	Must(nil, fmt.Errorf("test error"))
}

func TestMust_PanicsOnAggregatedError(t *testing.T) {
	agg := &AggregatedError{}
	agg.Add("root", "flex-direction", "sideways", "invalid direction token")

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Must did not panic on AggregatedError")
		}
		err, ok := r.(error)
		if !ok {
			t.Fatalf("Must panic value = %T(%v), want error", r, r)
		}
		if !strings.Contains(err.Error(), "sideways") {
			t.Errorf("Must panic error should mention 'sideways', got: %s", err.Error())
		}
	}()
	Must(nil, agg)
}
