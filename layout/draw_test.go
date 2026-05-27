package layout

import (
	"testing"

	"toolkit/flex"
	"toolkit/render"
)

// --- Draw op tests ---

func TestDrawOpBuilder_Empty(t *testing.T) {
	ops := BuildDrawOps(nil)
	if len(ops) != 0 {
		t.Errorf("expected 0 ops for nil, got %d", len(ops))
	}
	ops = BuildDrawOps([]PositionedNode{})
	if len(ops) != 0 {
		t.Errorf("expected 0 ops for empty, got %d", len(ops))
	}
}

func TestDrawOp_StyleBackgroundEmitsDrawRect(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:  render.KindView,
				Style: "card",
			},
			Rect: flex.Rect{X: 10, Y: 20, Width: 100, Height: 50},
			Z:    1,
		},
	}
	ops := BuildDrawOps(nodes)

	// Should emit at least a DrawRect for the background.
	rectOps := filterOps(ops, DrawOpRect)
	if len(rectOps) == 0 {
		t.Fatal("expected at least one DrawRect op for a node with a style")
	}

	op := rectOps[0]
	if op.Kind != DrawOpRect {
		t.Errorf("op.Kind = %v, want DrawOpRect", op.Kind)
	}
	if op.Style != "card" {
		t.Errorf("op.Style = %q, want %q", op.Style, "card")
	}
	if op.Rect.X != 10 || op.Rect.Y != 20 || op.Rect.Width != 100 || op.Rect.Height != 50 {
		t.Errorf("op.Rect = %+v, want {10 20 100 50}", op.Rect)
	}
	if op.Z != 1 {
		t.Errorf("op.Z = %d, want 1", op.Z)
	}
}

func TestDrawOp_BorderEmitsDrawOps(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:  render.KindView,
				Style: "bordered",
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 100, Height: 50},
			Z:    0,
		},
	}
	ops := BuildDrawOps(nodes)

	borderOps := filterOps(ops, DrawOpBorder)
	// Should have at least 4 border ops (top, right, bottom, left).
	if len(borderOps) < 4 {
		t.Errorf("expected at least 4 border ops, got %d", len(borderOps))
	}

	// All border ops should reference the node's style.
	for _, op := range borderOps {
		if op.Style != "bordered" {
			t.Errorf("border op style = %q, want %q", op.Style, "bordered")
		}
	}
}

func TestDrawOp_KindViewEmitsBorder(t *testing.T) {
	// A View-kind node should emit border ops.
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:  render.KindView,
				Style: "box",
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 50, Height: 50},
			Z:    0,
		},
	}
	ops := BuildDrawOps(nodes)
	borderOps := filterOps(ops, DrawOpBorder)
	if len(borderOps) < 4 {
		t.Errorf("View node: expected at least 4 border ops, got %d", len(borderOps))
	}
}

func TestDrawOp_KindTextEmitsTextOp(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:  render.KindText,
				Style: "body",
			},
			Rect: flex.Rect{X: 5, Y: 5, Width: 200, Height: 20},
			Z:    2,
		},
	}
	ops := BuildDrawOps(nodes)

	textOps := filterOps(ops, DrawOpText)
	if len(textOps) != 1 {
		t.Fatalf("expected 1 DrawOpText, got %d", len(textOps))
	}
	if textOps[0].Style != "body" {
		t.Errorf("text op style = %q, want %q", textOps[0].Style, "body")
	}
}

func TestDrawOp_KindImageEmitsImageOp(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:  render.KindImage,
				Style: "photo",
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 64, Height: 64},
			Z:    3,
		},
	}
	ops := BuildDrawOps(nodes)

	imageOps := filterOps(ops, DrawOpImage)
	if len(imageOps) != 1 {
		t.Fatalf("expected 1 DrawOpImage, got %d", len(imageOps))
	}
	if imageOps[0].Style != "photo" {
		t.Errorf("image op style = %q, want %q", imageOps[0].Style, "photo")
	}
}

func TestDrawOp_KindStackEmitsClip(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind: render.KindStack,
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 100, Height: 100},
			Z:    0,
		},
	}
	ops := BuildDrawOps(nodes)

	clipOps := filterOps(ops, DrawOpClip)
	if len(clipOps) != 1 {
		t.Fatalf("expected 1 DrawOpClip, got %d", len(clipOps))
	}
	if clipOps[0].Rect.Width != 100 || clipOps[0].Rect.Height != 100 {
		t.Errorf("clip rect = %+v, want {0 0 100 100}", clipOps[0].Rect)
	}
}

func TestDrawOp_MultipleNodesPreservesZOrder(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{Kind: render.KindView, Style: "a"},
			Rect: flex.Rect{X: 0, Y: 0, Width: 10, Height: 10},
			Z:    0,
		},
		{
			Node: render.RenderNode{Kind: render.KindView, Style: "b"},
			Rect: flex.Rect{X: 0, Y: 0, Width: 10, Height: 10},
			Z:    2,
		},
		{
			Node: render.RenderNode{Kind: render.KindView, Style: "c"},
			Rect: flex.Rect{X: 0, Y: 0, Width: 10, Height: 10},
			Z:    1,
		},
	}
	ops := BuildDrawOps(nodes)

	rectOps := filterOps(ops, DrawOpRect)
	if len(rectOps) < 3 {
		t.Fatalf("expected at least 3 rect ops, got %d", len(rectOps))
	}

	// Z values in the draw ops should match input Z values.
	zSeen := make(map[int]bool)
	for _, op := range rectOps {
		zSeen[op.Z] = true
	}
	for _, wantZ := range []int{0, 1, 2} {
		if !zSeen[wantZ] {
			t.Errorf("missing Z=%d in draw ops", wantZ)
		}
	}
}

func TestDrawOp_NodeWithoutStyleNoRectOp(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{Kind: render.KindText},
			Rect: flex.Rect{X: 0, Y: 0, Width: 50, Height: 20},
			Z:    0,
		},
	}
	ops := BuildDrawOps(nodes)

	rectOps := filterOps(ops, DrawOpRect)
	if len(rectOps) != 0 {
		t.Errorf("expected 0 DrawRect for node without style, got %d", len(rectOps))
	}
}

func filterOps(ops []DrawOp, kind DrawOpKind) []DrawOp {
	var out []DrawOp
	for _, op := range ops {
		if op.Kind == kind {
			out = append(out, op)
		}
	}
	return out
}
