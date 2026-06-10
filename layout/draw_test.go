package layout

import (
	"testing"

	"toolkit/flex"
	"toolkit/render"
)

// --- Draw op tests ---

type testInputProps struct {
	Placeholder string
}

func (testInputProps) RenderInputProps() {}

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

func TestDrawOp_BorderOpsCarryOuterRect(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{Kind: render.KindView, Style: "rounded"},
			Rect: flex.Rect{X: 3, Y: 4, Width: 20, Height: 10},
			Z:    0,
		},
	}
	ops := BuildDrawOps(nodes)
	borderOps := filterOps(ops, DrawOpBorder)
	if len(borderOps) != 4 {
		t.Fatalf("expected 4 border ops, got %d", len(borderOps))
	}
	for _, op := range borderOps {
		bd, ok := op.Data.(BorderDesc)
		if !ok {
			t.Fatalf("border op Data = %T, want BorderDesc", op.Data)
		}
		if bd.Outer != nodes[0].Rect {
			t.Fatalf("BorderDesc.Outer = %+v, want %+v", bd.Outer, nodes[0].Rect)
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
				Kind:        render.KindImage,
				Style:       "photo",
				ImagePixels: []byte{0, 0, 0, 0}, // minimal pixel data
				ImageWidth:  1,
				ImageHeight: 1,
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

func TestDrawOp_CarriesInstanceKey(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:        render.KindView,
				Style:       "card",
				InstanceKey: "my-view",
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 100, Height: 50},
			Z:    0,
		},
		{
			Node: render.RenderNode{
				Kind:        render.KindText,
				Style:       "body",
				InstanceKey: "my-text",
				Text:        "hello",
			},
			Rect: flex.Rect{X: 10, Y: 10, Width: 80, Height: 20},
			Z:    1,
		},
		{
			Node: render.RenderNode{
				Kind:        render.KindImage,
				Style:       "photo",
				InstanceKey: "my-image",
				ImageSource: "photo.png",
				ImagePixels: []byte{0, 0, 0, 0},
				ImageWidth:  1,
				ImageHeight: 1,
			},
			Rect: flex.Rect{X: 10, Y: 40, Width: 32, Height: 32},
			Z:    2,
		},
	}
	ops := BuildDrawOps(nodes)

	// Check InstanceKey carried on rect ops (from the view node).
	viewKeys := collectInstanceKeys(ops, DrawOpRect)
	if !contains(viewKeys, "my-view") {
		t.Errorf("rect ops missing instance key 'my-view', got %v", viewKeys)
	}

	// Check InstanceKey carried on text ops (from the text node).
	textKeys := collectInstanceKeys(ops, DrawOpText)
	if !contains(textKeys, "my-text") {
		t.Errorf("text ops missing instance key 'my-text', got %v", textKeys)
	}

	// Check InstanceKey carried on image ops (from the image node).
	imageKeys := collectInstanceKeys(ops, DrawOpImage)
	if !contains(imageKeys, "my-image") {
		t.Errorf("image ops missing instance key 'my-image', got %v", imageKeys)
	}
}

func TestDrawOp_CarriesTextContent(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:  render.KindText,
				Style: "body",
				Text:  "Hello, World!",
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 200, Height: 20},
			Z:    0,
		},
	}
	ops := BuildDrawOps(nodes)

	textOps := filterOps(ops, DrawOpText)
	if len(textOps) == 0 {
		t.Fatal("expected at least one DrawOpText")
	}

	// Text content should be carried in the Data field.
	data, ok := textOps[0].Data.(string)
	if !ok {
		t.Fatalf("Data field is %T, want string", textOps[0].Data)
	}
	if data != "Hello, World!" {
		t.Errorf("text content = %q, want %q", data, "Hello, World!")
	}
}

func TestDrawOp_CarriesImageSource(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:        render.KindImage,
				Style:       "photo",
				ImageSource: "icon.png",
				ImagePixels: []byte{1, 2, 3, 4},
				ImageWidth:  1,
				ImageHeight: 1,
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 64, Height: 64},
			Z:    0,
		},
	}
	ops := BuildDrawOps(nodes)

	imageOps := filterOps(ops, DrawOpImage)
	if len(imageOps) == 0 {
		t.Fatal("expected at least one DrawOpImage")
	}

	// Image data should be carried as ImageData in the Data field.
	imgData, ok := imageOps[0].Data.(ImageData)
	if !ok {
		t.Fatalf("Data field is %T, want ImageData", imageOps[0].Data)
	}
	if imgData.Width != 1 || imgData.Height != 1 {
		t.Errorf("image dimensions = (%d, %d), want (1, 1)", imgData.Width, imgData.Height)
	}
	if len(imgData.Pixels) != 4 {
		t.Errorf("pixels length = %d, want 4", len(imgData.Pixels))
	}
}

func TestDrawOp_CarriesPayload(t *testing.T) {
	type myPayload struct {
		ID   int
		Name string
	}
	payload := myPayload{ID: 42, Name: "test"}

	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:    render.KindView,
				Style:   "box",
				Payload: payload,
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 50, Height: 50},
			Z:    0,
		},
	}
	ops := BuildDrawOps(nodes)

	// Find the rect op (background) and check payload
	rectOps := filterOps(ops, DrawOpRect)
	if len(rectOps) == 0 {
		t.Fatal("expected at least one DrawOpRect")
	}

	got, ok := rectOps[0].Payload.(myPayload)
	if !ok {
		t.Fatalf("Payload field is %T, want myPayload", rectOps[0].Payload)
	}
	if got.ID != 42 || got.Name != "test" {
		t.Errorf("payload = %+v, want {42 test}", got)
	}
}

func TestDrawOp_CarriesPressedStyle(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:         render.KindView,
				Style:        "base",
				PressedStyle: "pressed",
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 50, Height: 50},
			Z:    0,
		},
	}
	ops := BuildDrawOps(nodes)

	rectOps := filterOps(ops, DrawOpRect)
	if len(rectOps) == 0 {
		t.Fatal("expected at least one DrawOpRect")
	}
	if rectOps[0].StylePressed != "pressed" {
		t.Errorf("StylePressed = %q, want pressed", rectOps[0].StylePressed)
	}
}

func TestDrawOp_CarriesInputFieldData(t *testing.T) {
	props := testInputProps{Placeholder: "Enter name"}

	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:           render.KindView, // any kind with InputProps set
				Style:          "input",
				Text:           "hello",
				CursorPos:      3,
				SelectionStart: 1,
				SelectionEnd:   4,
				Placeholder:    "Enter name",
				NodeStatus:     render.StatusFocused,
				InputProps:     props,
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
			Z:    0,
		},
	}
	ops := BuildDrawOps(nodes)

	// Input props trigger a text draw op with InputFieldData as Data.
	textOps := filterOps(ops, DrawOpText)
	if len(textOps) == 0 {
		t.Fatal("expected at least one DrawOpText from input props")
	}

	got, ok := textOps[0].Data.(InputFieldData)
	if !ok {
		t.Fatalf("Data field is %T, want layout.InputFieldData", textOps[0].Data)
	}
	if got.Text != "hello" {
		t.Errorf("Text = %q, want hello", got.Text)
	}
	if got.CursorPos != 3 {
		t.Errorf("CursorPos = %d, want 3", got.CursorPos)
	}
	if got.SelectionStart != 1 || got.SelectionEnd != 4 {
		t.Errorf("Selection = (%d,%d), want (1,4)", got.SelectionStart, got.SelectionEnd)
	}
	if got.Placeholder != "Enter name" {
		t.Errorf("Placeholder = %q, want Enter name", got.Placeholder)
	}
	if !got.HasFocus {
		t.Error("HasFocus = false, want true")
	}
}

func TestDrawOp_FocusedBorderOverlaysAfterChildren(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:         flex.KindCol,
				Style:        "pane",
				FocusedStyle: "pane-focused",
				NodeStatus:   render.StatusFocused,
				InstanceKey:  "pane:left",
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 100, Height: 50},
			Z:    0,
		},
		{
			Node: render.RenderNode{Kind: flex.KindRow, Style: "row", InstanceKey: "row:1"},
			Rect: flex.Rect{X: 0, Y: 0, Width: 100, Height: 20},
			Z:    1,
		},
	}
	ops := BuildDrawOps(nodes)
	if len(ops) == 0 {
		t.Fatal("expected draw ops")
	}
	last := ops[len(ops)-1]
	if last.Kind != DrawOpBorder || last.InstanceKey != "pane:left" {
		t.Fatalf("last op = kind %v key %q, want focused pane border overlay", last.Kind, last.InstanceKey)
	}
	if last.NodeStatus&render.StatusFocused == 0 {
		t.Fatal("focused overlay missing focused status")
	}
}

func TestDrawOp_InstanceKeyOnBorderOps(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:        render.KindView,
				Style:       "box",
				InstanceKey: "bordered",
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 100, Height: 50},
			Z:    0,
		},
	}
	ops := BuildDrawOps(nodes)

	borderOps := filterOps(ops, DrawOpBorder)
	if len(borderOps) < 4 {
		t.Fatalf("expected at least 4 border ops, got %d", len(borderOps))
	}

	for _, op := range borderOps {
		if op.InstanceKey != "bordered" {
			t.Errorf("border op InstanceKey = %q, want %q", op.InstanceKey, "bordered")
		}
	}
}

func TestDrawOp_InstanceKeyOnClipOps(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:        render.KindStack,
				InstanceKey: "stack-container",
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 200, Height: 200},
			Z:    0,
		},
	}
	ops := BuildDrawOps(nodes)

	clipOps := filterOps(ops, DrawOpClip)
	if len(clipOps) != 1 {
		t.Fatalf("expected 1 DrawOpClip, got %d", len(clipOps))
	}
	if clipOps[0].InstanceKey != "stack-container" {
		t.Errorf("clip op InstanceKey = %q, want %q", clipOps[0].InstanceKey, "stack-container")
	}
}

func TestDrawOp_PaintOrderOverlappingItems(t *testing.T) {
	// Two overlapping flex items at the same Z with different PaintOrder.
	// PaintOrder 0 should emit first (paint behind), PaintOrder 1 on top.
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:  render.KindView,
				Style: "top",
			},
			Rect:       flex.Rect{X: 0, Y: 0, Width: 100, Height: 100},
			Z:          1,
			PaintOrder: 1, // should paint on top
		},
		{
			Node: render.RenderNode{
				Kind:  render.KindView,
				Style: "bottom",
			},
			Rect:       flex.Rect{X: 0, Y: 0, Width: 100, Height: 100},
			Z:          1,
			PaintOrder: 0, // should paint behind
		},
	}

	ops := BuildDrawOps(nodes)
	rectOps := filterOps(ops, DrawOpRect)

	if len(rectOps) < 2 {
		t.Fatalf("expected at least 2 DrawRect ops, got %d", len(rectOps))
	}

	// The node with PaintOrder 0 (bottom) should emit first.
	if rectOps[0].Style != "bottom" {
		t.Errorf("first rect op style = %q, want %q (PaintOrder 0 paints behind)", rectOps[0].Style, "bottom")
	}
	if rectOps[1].Style != "top" {
		t.Errorf("second rect op style = %q, want %q (PaintOrder 1 paints on top)", rectOps[1].Style, "top")
	}
}

func TestDrawOp_PaintOrderSameOrderPreservesSource(t *testing.T) {
	// Items with same PaintOrder and same Z should preserve source (input) order.
	nodes := []PositionedNode{
		{
			Node:       render.RenderNode{Kind: render.KindView, Style: "a"},
			Rect:       flex.Rect{X: 0, Y: 0, Width: 50, Height: 50},
			Z:          1,
			PaintOrder: 0,
		},
		{
			Node:       render.RenderNode{Kind: render.KindView, Style: "b"},
			Rect:       flex.Rect{X: 50, Y: 0, Width: 50, Height: 50},
			Z:          1,
			PaintOrder: 0,
		},
	}

	ops := BuildDrawOps(nodes)
	rectOps := filterOps(ops, DrawOpRect)

	if len(rectOps) < 2 {
		t.Fatalf("expected at least 2 DrawRect ops, got %d", len(rectOps))
	}
	// Source order preserved: a before b.
	if rectOps[0].Style != "a" {
		t.Errorf("first rect op style = %q, want %q", rectOps[0].Style, "a")
	}
	if rectOps[1].Style != "b" {
		t.Errorf("second rect op style = %q, want %q", rectOps[1].Style, "b")
	}
}

func TestDrawOp_PaintOrderDifferentZ(t *testing.T) {
	// Items at different Z: lower Z paints behind regardless of PaintOrder.
	nodes := []PositionedNode{
		{
			Node:       render.RenderNode{Kind: render.KindView, Style: "deeper"},
			Rect:       flex.Rect{X: 0, Y: 0, Width: 100, Height: 100},
			Z:          2,
			PaintOrder: 0,
		},
		{
			Node:       render.RenderNode{Kind: render.KindView, Style: "shallower"},
			Rect:       flex.Rect{X: 0, Y: 0, Width: 100, Height: 100},
			Z:          1,
			PaintOrder: 5,
		},
	}

	ops := BuildDrawOps(nodes)
	rectOps := filterOps(ops, DrawOpRect)

	if len(rectOps) < 2 {
		t.Fatalf("expected at least 2 DrawRect ops, got %d", len(rectOps))
	}
	// Z=1 paints before Z=2, so shallower (Z=1, PaintOrder=5) emits first.
	if rectOps[0].Style != "shallower" {
		t.Errorf("first rect op style = %q, want %q (Z=1 before Z=2)", rectOps[0].Style, "shallower")
	}
	if rectOps[1].Style != "deeper" {
		t.Errorf("second rect op style = %q, want %q", rectOps[1].Style, "deeper")
	}
}

func TestDrawOp_PaintOrderOnTextAndBorderOps(t *testing.T) {
	// Paint order must apply to all op types, not just rect.
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:  render.KindText,
				Style: "order1",
				Text:  "second",
			},
			Rect:       flex.Rect{X: 0, Y: 0, Width: 100, Height: 20},
			Z:          1,
			PaintOrder: 1,
		},
		{
			Node: render.RenderNode{
				Kind:  render.KindText,
				Style: "order0",
				Text:  "first",
			},
			Rect:       flex.Rect{X: 0, Y: 0, Width: 100, Height: 20},
			Z:          1,
			PaintOrder: 0,
		},
	}

	ops := BuildDrawOps(nodes)
	textOps := filterOps(ops, DrawOpText)

	if len(textOps) < 2 {
		t.Fatalf("expected at least 2 DrawOpText ops, got %d", len(textOps))
	}
	// PaintOrder 0 emits first.
	if textOps[0].Style != "order0" {
		t.Errorf("first text op style = %q, want %q", textOps[0].Style, "order0")
	}
	if textOps[1].Style != "order1" {
		t.Errorf("second text op style = %q, want %q", textOps[1].Style, "order1")
	}

	// Also verify text content is correctly carried.
	if textOps[0].Data.(string) != "first" {
		t.Errorf("first text op data = %v, want %q", textOps[0].Data, "first")
	}
	if textOps[1].Data.(string) != "second" {
		t.Errorf("second text op data = %v, want %q", textOps[1].Data, "second")
	}
}

func TestDrawOp_PaintOrderOnBorderOps(t *testing.T) {
	// Border ops should also follow paint order.
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:  render.KindView,
				Style: "b-bottom",
			},
			Rect:       flex.Rect{X: 0, Y: 0, Width: 100, Height: 100},
			Z:          0,
			PaintOrder: 3,
		},
		{
			Node: render.RenderNode{
				Kind:  render.KindView,
				Style: "b-top",
			},
			Rect:       flex.Rect{X: 0, Y: 0, Width: 100, Height: 100},
			Z:          0,
			PaintOrder: 1,
		},
	}

	ops := BuildDrawOps(nodes)
	borderOps := filterOps(ops, DrawOpBorder)

	// Each node emits 4 border ops. First 4 should be from PaintOrder=1 node.
	if len(borderOps) < 8 {
		t.Fatalf("expected at least 8 border ops, got %d", len(borderOps))
	}
	// First border op should be from b-top (PaintOrder 1 < 3).
	if borderOps[0].Style != "b-top" {
		t.Errorf("first border op style = %q, want %q (PaintOrder 1 before 3)", borderOps[0].Style, "b-top")
	}
	// After 4 border ops, next is from b-bottom.
	if borderOps[4].Style != "b-bottom" {
		t.Errorf("5th border op style = %q, want %q", borderOps[4].Style, "b-bottom")
	}
}

func TestDrawOp_PayloadOnTextAndImageOps(t *testing.T) {
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:    render.KindText,
				Text:    "labeled",
				Payload: "text-payload",
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 50, Height: 20},
			Z:    0,
		},
		{
			Node: render.RenderNode{
				Kind:        render.KindImage,
				ImageSource: "img.png",
				Payload:     "image-payload",
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 32, Height: 32},
			Z:    1,
		},
	}
	ops := BuildDrawOps(nodes)

	textOps := filterOps(ops, DrawOpText)
	if len(textOps) > 0 {
		if got, ok := textOps[0].Payload.(string); !ok || got != "text-payload" {
			t.Errorf("text op payload = %v, want 'text-payload'", textOps[0].Payload)
		}
	}

	imageOps := filterOps(ops, DrawOpImage)
	if len(imageOps) > 0 {
		if got, ok := imageOps[0].Payload.(string); !ok || got != "image-payload" {
			t.Errorf("image op payload = %v, want 'image-payload'", imageOps[0].Payload)
		}
	}
}

func collectInstanceKeys(ops []DrawOp, kind DrawOpKind) []string {
	var keys []string
	for _, op := range ops {
		if op.Kind == kind {
			keys = append(keys, string(op.InstanceKey))
		}
	}
	return keys
}

func contains(keys []string, target string) bool {
	for _, k := range keys {
		if k == target {
			return true
		}
	}
	return false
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
