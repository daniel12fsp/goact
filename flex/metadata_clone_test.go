package flex

import (
	"testing"

	"toolkit/render"
)

func TestRowCopiesChildItemMetadataToStoredChildren(t *testing.T) {
	child := &render.RenderNode{Kind: render.KindText, Text: "x"}
	WithItem(child, WithItemWidth(42), WithItemHeight(13))

	row := Row(child)
	if len(row.Children) != 1 {
		t.Fatalf("row children = %d, want 1", len(row.Children))
	}

	it := ItemFor(&row.Children[0])
	if it.Width != 42 || it.Height != 13 {
		t.Fatalf("copied child item = %+v, want width=42 height=13", it)
	}
}

func TestRowCopiesNestedFlexMetadata(t *testing.T) {
	leaf := &render.RenderNode{Kind: render.KindText, Text: "x"}
	WithItem(leaf, WithItemWidth(10), WithItemHeight(5))
	col := Col(leaf)
	WithContainer(col, WithDirection(DirectionColumn), WithGap(3))

	row := Row(col)
	nested := &row.Children[0]
	c := ContainerFor(nested)
	if c.Direction != DirectionColumn || c.Gap != 3 {
		t.Fatalf("copied nested container = %+v, want column gap=3", c)
	}
	it := ItemFor(&nested.Children[0])
	if it.Width != 10 || it.Height != 5 {
		t.Fatalf("copied nested item = %+v, want width=10 height=5", it)
	}
}

func TestContainerMetadataSurvivesValueCopy(t *testing.T) {
	child := &render.RenderNode{Kind: render.KindText, Text: "x"}
	row := Row(child)
	WithContainer(row,
		WithDirection(DirectionRow),
		WithJustifyContent(JustifyCenter),
		WithAlignItems(AlignItemsCenter),
	)

	copied := *row
	c := ContainerFor(&copied)
	if c.Direction != DirectionRow || c.JustifyContent != JustifyCenter || c.AlignItems != AlignItemsCenter {
		t.Fatalf("copied container = %+v, want row centered", c)
	}
}
