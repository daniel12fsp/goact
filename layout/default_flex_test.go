package layout

import (
	"testing"

	"toolkit/flex"
	"toolkit/render"
)

func TestLayoutNodeDefaultsColumnDirectionForFlexCol(t *testing.T) {
	a := &render.RenderNode{Kind: render.KindText, Text: "a"}
	b := &render.RenderNode{Kind: render.KindText, Text: "b"}
	flex.WithItem(a, flex.WithItemWidth(10), flex.WithItemHeight(7))
	flex.WithItem(b, flex.WithItemWidth(10), flex.WithItemHeight(11))
	root := flex.Col(a, b) // no explicit WithContainer: layout must still use column direction.

	nodes, _ := LayoutNode(root, flex.Rect{Width: 100, Height: 50})
	if len(nodes) < 3 {
		t.Fatalf("nodes = %d, want root + two children", len(nodes))
	}

	first := nodes[1].Rect
	second := nodes[2].Rect
	if first.Y != 0 || first.Height != 7 {
		t.Fatalf("first child rect = %+v, want y=0 height=7", first)
	}
	if second.Y != 7 || second.Height != 11 {
		t.Fatalf("second child rect = %+v, want y=7 height=11", second)
	}
}

func TestBuildDrawOpsEmitsTextForCustomTextBearingNode(t *testing.T) {
	customKind := render.Kind(250)
	ops := BuildDrawOps([]PositionedNode{{
		Node: render.RenderNode{Kind: customKind, Text: "OK", Style: "btn"},
		Rect: flex.Rect{X: 1, Y: 2, Width: 20, Height: 10},
		Z:    3,
	}})

	var found *DrawOp
	for i := range ops {
		if ops[i].Kind == DrawOpText {
			found = &ops[i]
			break
		}
	}
	if found == nil {
		t.Fatal("expected DrawOpText for custom text-bearing node")
	}
	if found.Data != "OK" || found.Style != "btn" || found.Z != 3 {
		t.Fatalf("text op = %+v, want data=OK style=btn z=3", *found)
	}
}
