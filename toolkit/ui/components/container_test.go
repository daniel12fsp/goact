package components

import (
	"context"
	"testing"
)

func TestContainerComponent_Trigger(t *testing.T) {
	c := NewContainerComponent("flex", map[string]any{})
	c.Trigger(context.Background(), nil)
}

func TestContainerComponent_ID(t *testing.T) {
	c := NewContainerComponent("flex", map[string]any{})
	if c.ID() != "" {
		t.Fatalf("expected empty ID, got %q", c.ID())
	}
}

func TestContainerComponent_GetState(t *testing.T) {
	c := NewContainerComponent("flex", map[string]any{})
	state := c.GetState()
	if state.Type != "container" {
		t.Fatalf("expected container type, got %q", state.Type)
	}
	if !state.Visible {
		t.Fatal("expected visible true")
	}
}

func TestContainerComponent_SetState(t *testing.T) {
	c := NewContainerComponent("flex", map[string]any{})
	err := c.SetState(context.Background(), ComponentStatePatch{})
	if err != nil {
		t.Fatalf("SetState error: %v", err)
	}
}

func TestContainerComponent_Render(t *testing.T) {
	c := NewContainerComponent("flex", map[string]any{})
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree root")
	}
	if tree.Root.Type != RenderNodeContainer {
		t.Fatalf("expected container type, got %v", tree.Root.Type)
	}
}

func TestContainerComponent_RenderWithStyle(t *testing.T) {
	c := NewContainerComponent("flex", map[string]any{
		"direction": "column",
		"justify":   "center",
		"align":     "flex-start",
		"gap":       8,
		"style": map[string]any{
			"padding":      4,
			"margin":       2,
			"borderRadius": 4,
			"background":   "#ff0000",
		},
	})
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree.Root.Style.Direction != "column" {
		t.Fatalf("direction = %q, want column", tree.Root.Style.Direction)
	}
	if tree.Root.Style.Justify != "center" {
		t.Fatalf("justify = %q, want center", tree.Root.Style.Justify)
	}
	if tree.Root.Style.Align != "flex-start" {
		t.Fatalf("align = %q, want flex-start", tree.Root.Style.Align)
	}
	if tree.Root.Style.Gap != 8 {
		t.Fatalf("gap = %d, want 8", tree.Root.Style.Gap)
	}
}

func TestContainerComponent_GetLayout(t *testing.T) {
	c := NewContainerComponent("flex", map[string]any{})
	_ = c.GetLayout()
}

func TestContainerComponent_Handle(t *testing.T) {
	c := NewContainerComponent("flex", map[string]any{})
	if c.Handle(context.Background(), Event{Type: EventButtonPress}) {
		t.Fatal("expected Handle to return false")
	}
}

func TestApplyContainerStyle_NilNode(t *testing.T) {
	applyContainerStyle(nil, "flex", map[string]any{"direction": "row"})
}

func TestApplyContainerStyle_NilProps(t *testing.T) {
	node := &RenderNode{Type: RenderNodeContainer}
	applyContainerStyle(node, "flex", nil)
}

func TestApplyContainerStyle_NonFlexKind(t *testing.T) {
	node := &RenderNode{Type: RenderNodeContainer}
	applyContainerStyle(node, "window", map[string]any{"style": map[string]any{"width": 200}})
	if node.Style.Width != 200 {
		t.Fatalf("width = %d, want 200", node.Style.Width)
	}
}

func TestApplyContainerStyle_StyleInPropsDirectly(t *testing.T) {
	node := &RenderNode{Type: RenderNodeContainer}
	applyContainerStyle(node, "flex", map[string]any{
		"direction": "column",
	})
	if node.Style.Direction != "column" {
		t.Fatalf("direction = %q, want column", node.Style.Direction)
	}
}

func TestApplyContainerStyle_DirectionInStyleMap(t *testing.T) {
	node := &RenderNode{Type: RenderNodeContainer}
	applyContainerStyle(node, "flex", map[string]any{
		"style": map[string]any{
			"direction": "row-reverse",
		},
	})
	if node.Style.Direction != "row-reverse" {
		t.Fatalf("direction = %q, want row-reverse", node.Style.Direction)
	}
}

func TestApplyContainerStyle_GapNotInt(t *testing.T) {
	node := &RenderNode{Type: RenderNodeContainer}
	applyContainerStyle(node, "flex", map[string]any{"gap": "not-an-int"})
	if node.Style.Gap != 0 {
		t.Fatalf("gap = %d, want 0", node.Style.Gap)
	}
}

func TestApplyContainerStyle_GapFromStyleMap(t *testing.T) {
	node := &RenderNode{Type: RenderNodeContainer}
	applyContainerStyle(node, "flex", map[string]any{
		"style": map[string]any{"gap": 12},
	})
	if node.Style.Gap != 12 {
		t.Fatalf("gap = %d, want 12", node.Style.Gap)
	}
}

func TestApplyContainerStyle_StyleNotMap(t *testing.T) {
	node := &RenderNode{Type: RenderNodeContainer}
	applyContainerStyle(node, "flex", map[string]any{"style": "not-a-map"})
	// Should not panic
}

func TestPropValueFromContainerProps_Nil(t *testing.T) {
	v := propValueFromContainerProps(nil, "key")
	if v != nil {
		t.Fatal("expected nil")
	}
}

func TestPropValueFromContainerProps_Direct(t *testing.T) {
	v := propValueFromContainerProps(map[string]any{"key": "value"}, "key")
	if v != "value" {
		t.Fatalf("value = %q, want value", v)
	}
}

func TestPropValueFromContainerProps_FromStyle(t *testing.T) {
	v := propValueFromContainerProps(map[string]any{"style": map[string]any{"key": "value"}}, "key")
	if v != "value" {
		t.Fatalf("value = %q, want value", v)
	}
}

func TestPropValueFromContainerProps_NoStyleKey(t *testing.T) {
	v := propValueFromContainerProps(map[string]any{"other": "x"}, "key")
	if v != nil {
		t.Fatal("expected nil when key not found")
	}
}

func TestPropValueFromContainerProps_StyleNotMap(t *testing.T) {
	v := propValueFromContainerProps(map[string]any{"style": "bad"}, "key")
	if v != nil {
		t.Fatal("expected nil when style is not a map")
	}
}

func TestStringProp_Direct(t *testing.T) {
	s, ok := stringProp(map[string]any{"key": "hello"}, "key")
	if !ok || s != "hello" {
		t.Fatalf("stringProp = (%q, %v), want (hello, true)", s, ok)
	}
}

func TestStringProp_FromStyle(t *testing.T) {
	s, ok := stringProp(map[string]any{"style": map[string]any{"key": "world"}}, "key")
	if !ok || s != "world" {
		t.Fatalf("stringProp = (%q, %v), want (world, true)", s, ok)
	}
}

func TestStringProp_NotString(t *testing.T) {
	s, ok := stringProp(map[string]any{"key": 42}, "key")
	if ok || s != "" {
		t.Fatalf("stringProp = (%q, %v), want (, false)", s, ok)
	}
}

func TestStringProp_NotFound(t *testing.T) {
	s, ok := stringProp(map[string]any{}, "key")
	if ok || s != "" {
		t.Fatalf("stringProp = (%q, %v), want (, false)", s, ok)
	}
}
