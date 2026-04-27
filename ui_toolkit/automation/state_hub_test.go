package automation

import (
	"context"
	"encoding/json"
	"testing"

	"ui_toolkit/ui/components"
)

type mockComponent struct {
	id       string
	compType string
	value    any
	focused  bool
	disabled bool
	visible  bool
	extra    map[string]any
}

func (m *mockComponent) ID() string { return m.id }
func (m *mockComponent) Render(_ context.Context) (*components.RenderTree, error) {
	return &components.RenderTree{}, nil
}
func (m *mockComponent) Start(_ context.Context, _ components.ModuleHost) error   { return nil }
func (m *mockComponent) Stop() error                                              { return nil }
func (m *mockComponent) HandleEvent(_ context.Context, _ components.UIEvent) bool { return false }
func (m *mockComponent) GetState() components.ComponentState {
	return components.ComponentState{
		ID:       m.id,
		Type:     m.compType,
		Value:    m.value,
		Focused:  m.focused,
		Disabled: m.disabled,
		Visible:  m.visible,
		Extra:    m.extra,
	}
}
func (m *mockComponent) SetState(_ context.Context, patch components.ComponentStatePatch) error {
	if patch.Value != nil {
		m.value = patch.Value
	}
	if patch.Disabled != nil {
		m.disabled = *patch.Disabled
	}
	return nil
}

func TestStateHub_ResetClearsFocused(t *testing.T) {
	sh := NewStateHub()
	comp := &mockComponent{id: "test1", compType: "mock", value: "hello", focused: true, visible: true}
	sh.Register("test1", comp)
	sh.SetFocused("test1")

	if sh.GetFocused() != "test1" {
		t.Fatal("expected focused before reset")
	}

	sh.ClearFocused()
	for _, c := range sh.GetAll() {
		_ = c.SetState(context.Background(), components.ComponentStatePatch{})
	}

	if sh.GetFocused() != "" {
		t.Fatal("expected focused to be cleared after reset")
	}
	state := comp.GetState()
	if state.Value != "hello" {
		t.Fatal("expected value to be unchanged after empty patch")
	}
}

func TestStateHub_ResetMultipleComponents(t *testing.T) {
	sh := NewStateHub()
	c1 := &mockComponent{id: "a", compType: "mock", value: "x", visible: true}
	c2 := &mockComponent{id: "b", compType: "mock", value: "y", focused: true, visible: true}
	sh.Register("a", c1)
	sh.Register("b", c2)
	sh.SetFocused("b")

	sh.ClearFocused()
	for _, c := range sh.GetAll() {
		_ = c.SetState(context.Background(), components.ComponentStatePatch{})
	}

	if sh.GetFocused() != "" {
		t.Fatal("focused should be cleared")
	}
	if c1.value != "x" || c2.value != "y" {
		t.Fatal("component values should be unchanged after empty patch")
	}
}

func TestStateHub_GetAllState_JSONMarshal(t *testing.T) {
	sh := NewStateHub()

	sh.Register("input1", &mockComponent{id: "input1", compType: "input", value: "hello", focused: true, visible: true})
	sh.Register("btn1", &mockComponent{id: "btn1", compType: "button", value: "Click", disabled: true, visible: true})
	sh.Register("hidden", &mockComponent{id: "hidden", compType: "container", visible: false, extra: map[string]any{"reason": "inactive"}})
	sh.SetFocused("input1")

	allState := sh.GetAllState()
	raw, err := json.Marshal(allState)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var decoded map[string]map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if _, ok := decoded["input1"]; !ok {
		t.Fatal("expected input1 in JSON")
	}
	if _, ok := decoded["btn1"]; !ok {
		t.Fatal("expected btn1 in JSON")
	}
	if _, ok := decoded["hidden"]; !ok {
		t.Fatal("expected hidden in JSON")
	}

	if id, _ := decoded["input1"]["id"].(string); id != "input1" {
		t.Fatalf("expected input1 id, got %v", id)
	}
	if typ, _ := decoded["input1"]["type"].(string); typ != "input" {
		t.Fatalf("expected input type, got %v", typ)
	}
	if focused, _ := decoded["input1"]["focused"].(bool); !focused {
		t.Fatal("expected input1 to be focused")
	}
	if disabled, _ := decoded["btn1"]["disabled"].(bool); !disabled {
		t.Fatal("expected btn1 to be disabled")
	}
}

func TestStateHub_GetAllState_JSONRoundTrip(t *testing.T) {
	sh := NewStateHub()
	sh.Register("search", &mockComponent{
		id:       "search",
		compType: "searchtower",
		value:    "query text",
		visible:  true,
		extra:    map[string]any{"highlighted": 2, "itemCount": 5},
	})

	allState := sh.GetAllState()
	raw, err := json.Marshal(allState)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded map[string]ComponentState
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	s, ok := decoded["search"]
	if !ok {
		t.Fatal("expected search key")
	}
	if s.Value != "query text" {
		t.Fatalf("expected value 'query text', got %v", s.Value)
	}
	if !s.Visible {
		t.Fatal("expected visible true")
	}
	if s.Extra == nil || s.Extra["itemCount"] != float64(5) {
		t.Fatalf("expected extra.itemCount=5, got %v", s.Extra)
	}
}
