package components

import (
	"context"
	"testing"
	"time"
)

func TestTextComponent_Render(t *testing.T) {
	c := NewTextComponent("hello")
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
	if tree.Root.Text != "hello" {
		t.Fatalf("text = %q, want hello", tree.Root.Text)
	}
	if tree.Root.Type != RenderNodeText {
		t.Fatalf("type = %v, want text", tree.Root.Type)
	}
}

func TestTextComponent_Trigger(t *testing.T) {
	c := NewTextComponent("hello")
	c.Trigger(context.Background(), nil)
}

func TestTextComponent_GetLayout(t *testing.T) {
	c := NewTextComponent("hello")
	_ = c.GetLayout()
}

func TestTextComponent_Handle(t *testing.T) {
	c := NewTextComponent("hello")
	if c.Handle(context.Background(), Event{Type: EventButtonPress}) {
		t.Fatal("expected Handle to return false")
	}
}

func TestButtonComponent_NewButtonComponent(t *testing.T) {
	c := NewButtonComponent("click me", map[string]any{"name": "btn1"})
	if c.text != "click me" {
		t.Fatalf("text = %q, want click me", c.text)
	}
	if c.props["name"] != "btn1" {
		t.Fatalf("props[name] = %q, want btn1", c.props["name"])
	}
}

func TestButtonComponent_NewButtonComponentNilProps(t *testing.T) {
	c := NewButtonComponent("click me", nil)
	if c.props == nil {
		t.Fatal("props should not be nil")
	}
}

func TestButtonComponent_Trigger(t *testing.T) {
	c := NewButtonComponent("click me", nil)
	c.Trigger(context.Background(), nil)
}

func TestButtonComponent_Render(t *testing.T) {
	c := NewButtonComponent("click me", map[string]any{"onClick": func() {}})
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
	if tree.Root.Text != "click me" {
		t.Fatalf("text = %q, want click me", tree.Root.Text)
	}
	if !tree.Root.Interactive {
		t.Fatal("expected interactive")
	}
}

func TestButtonComponent_RenderWithNilOnClick(t *testing.T) {
	c := NewButtonComponent("click me", map[string]any{"onClick": nil})
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree.Root.Interactive {
		t.Fatal("expected not interactive with nil onClick")
	}
}

func TestButtonComponent_RenderWithOnClickHandler(t *testing.T) {
	called := make(chan struct{}, 1)
	c := NewButtonComponent("click me", map[string]any{"onClick": func() {
		called <- struct{}{}
	}})
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if !tree.Root.Interactive {
		t.Fatal("expected interactive")
	}
	if tree.Root.EventPayload != "click me" {
		t.Fatalf("EventPayload = %q, want click me", tree.Root.EventPayload)
	}
	InvokeClickHandler("click me")
	select {
	case <-called:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("expected click handler called")
	}
}

func TestButtonComponent_GetLayout(t *testing.T) {
	c := NewButtonComponent("click me", nil)
	_ = c.GetLayout()
}

func TestButtonComponent_Handle(t *testing.T) {
	c := NewButtonComponent("click me", nil)
	if c.Handle(context.Background(), Event{Type: EventButtonPress}) {
		t.Fatal("expected Handle to return false")
	}
}

func TestButtonComponent_ID(t *testing.T) {
	c := NewButtonComponent("click me", map[string]any{"name": "btn1"})
	if c.ID() != "btn1" {
		t.Fatalf("ID = %q, want btn1", c.ID())
	}
}

func TestButtonComponent_ID_NoName(t *testing.T) {
	c := NewButtonComponent("click me", nil)
	if c.ID() != "" {
		t.Fatalf("ID = %q, want empty", c.ID())
	}
}

func TestButtonComponent_ID_NameNotString(t *testing.T) {
	c := NewButtonComponent("click me", map[string]any{"name": 42})
	if c.ID() != "" {
		t.Fatalf("ID = %q, want empty", c.ID())
	}
}

func TestButtonComponent_GetState(t *testing.T) {
	c := NewButtonComponent("click me", map[string]any{"name": "btn1"})
	state := c.GetState()
	if state.ID != "btn1" {
		t.Fatalf("ID = %q, want btn1", state.ID)
	}
	if state.Type != "button" {
		t.Fatalf("type = %q, want button", state.Type)
	}
	if state.Value != "click me" {
		t.Fatalf("value = %q, want click me", state.Value)
	}
}

func TestButtonComponent_SetState(t *testing.T) {
	c := NewButtonComponent("click me", nil)
	err := c.SetState(context.Background(), ComponentStatePatch{})
	if err != nil {
		t.Fatalf("SetState error: %v", err)
	}
}
