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

	// Image source should be carried in the Data field.
	data, ok := imageOps[0].Data.(string)
	if !ok {
		t.Fatalf("Data field is %T, want string", imageOps[0].Data)
	}
	if data != "icon.png" {
		t.Errorf("image source = %q, want %q", data, "icon.png")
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

func TestDrawOp_CarriesInputProps(t *testing.T) {
	type testInputProps struct {
		Placeholder string
		MaxLength   int
	}
	props := testInputProps{Placeholder: "Enter name", MaxLength: 50}

	nodes := []PositionedNode{
		{
			Node: render.RenderNode{
				Kind:       render.KindView, // any kind with InputProps set
				Style:      "input",
				InputProps: props,
			},
			Rect: flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
			Z:    0,
		},
	}
	ops := BuildDrawOps(nodes)

	// Input props trigger a text draw op with the props as Data.
	textOps := filterOps(ops, DrawOpText)
	if len(textOps) == 0 {
		t.Fatal("expected at least one DrawOpText from input props")
	}

	got, ok := textOps[0].Data.(testInputProps)
	if !ok {
		t.Fatalf("Data field is %T, want testInputProps", textOps[0].Data)
	}
	if got.Placeholder != "Enter name" || got.MaxLength != 50 {
		t.Errorf("input props = %+v, want {Enter name 50}", got)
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
