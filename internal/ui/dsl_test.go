package ui

import (
	"testing"
)

func TestWindow(t *testing.T) {
	w := Window(map[string]any{"width": 800, "height": 600})
	if w.Type != "window" {
		t.Errorf("expected type window, got %s", w.Type)
	}
	if w.Props["width"] != 800 {
		t.Errorf("expected width 800, got %v", w.Props["width"])
	}
}

func TestWindowNilProps(t *testing.T) {
	w := Window(nil, Text("hello"))
	if w.Type != "window" {
		t.Errorf("expected type window, got %s", w.Type)
	}
	if len(w.Children) != 1 {
		t.Errorf("expected 1 child, got %d", len(w.Children))
	}
}

func TestFlex(t *testing.T) {
	f := Flex(map[string]any{"direction": "row", "wrap": true})
	if f.Type != "flex" {
		t.Errorf("expected type flex, got %s", f.Type)
	}
	if f.Props["direction"] != "row" {
		t.Errorf("expected direction row, got %v", f.Props["direction"])
	}
	if !f.Props["wrap"].(bool) {
		t.Errorf("expected wrap true")
	}
}

func TestFlexWithChildren(t *testing.T) {
	f := Flex(nil,
		Text("one"),
		Text("two"),
	)
	if len(f.Children) != 2 {
		t.Errorf("expected 2 children, got %d", len(f.Children))
	}
}

func TestButton(t *testing.T) {
	b := Button("Click Me", map[string]any{"onClick": func() {}})
	if b.Type != "button" {
		t.Errorf("expected type button, got %s", b.Type)
	}
	if b.Text != "Click Me" {
		t.Errorf("expected text 'Click Me', got %s", b.Text)
	}
}

func TestButtonNilProps(t *testing.T) {
	b := Button("Test", nil)
	if b.Props == nil {
		t.Error("expected non-nil Props")
	}
}

func TestText(t *testing.T) {
	txt := Text("Hello World")
	if txt.Type != "text" {
		t.Errorf("expected type text, got %s", txt.Type)
	}
	if txt.Text != "Hello World" {
		t.Errorf("expected text 'Hello World', got %s", txt.Text)
	}
}

func TestModule(t *testing.T) {
	m := Workspace(map[string]any{"align": "center"})
	if m.Type != "module" {
		t.Errorf("expected type module, got %s", m.Type)
	}
	if m.Props["name"] != "workspace" {
		t.Errorf("expected name 'workspace', got %v", m.Props["name"])
	}
	if m.Props[propComponentKind] != componentWorkspace {
		t.Errorf("expected component kind 'workspace', got %v", m.Props[propComponentKind])
	}
}

func TestModuleNilProps(t *testing.T) {
	m := Datetime(nil)
	if m.Props["name"] != "datetime" {
		t.Errorf("expected name 'datetime', got %v", m.Props["name"])
	}
	if m.Props[propComponentKind] != componentDatetime {
		t.Errorf("expected component kind 'datetime', got %v", m.Props[propComponentKind])
	}
}

func TestEl(t *testing.T) {
	e := El("custom", map[string]any{"key": "value"}, Text("child"))
	if e.Type != "custom" {
		t.Errorf("expected type custom, got %s", e.Type)
	}
	if e.Props["key"] != "value" {
		t.Errorf("expected key value, got %v", e.Props["key"])
	}
	if len(e.Children) != 1 {
		t.Errorf("expected 1 child, got %d", len(e.Children))
	}
}

func TestElementGetProp(t *testing.T) {
	e := Element{
		Type:  "test",
		Props: map[string]any{"color": "red", "size": 10},
	}

	if e.GetProp("color") != "red" {
		t.Errorf("expected red, got %v", e.GetProp("color"))
	}
	if e.GetProp("size") != 10 {
		t.Errorf("expected 10, got %v", e.GetProp("size"))
	}
	if e.GetProp("missing") != nil {
		t.Errorf("expected nil for missing prop")
	}
}

func TestElementGetPropNilProps(t *testing.T) {
	e := Element{Type: "test"}
	if e.GetProp("anything") != nil {
		t.Error("expected nil when Props is nil")
	}
}

func TestElementHasProp(t *testing.T) {
	e := Element{
		Type:  "test",
		Props: map[string]any{"exists": true},
	}

	if !e.HasProp("exists") {
		t.Error("expected HasProp to return true for existing prop")
	}
	if e.HasProp("missing") {
		t.Error("expected HasProp to return false for missing prop")
	}
}

func TestElementHasPropNilProps(t *testing.T) {
	e := Element{Type: "test"}
	if e.HasProp("anything") {
		t.Error("expected false when Props is nil")
	}
}

func TestNestedElements(t *testing.T) {
	w := Window(nil,
		Flex(map[string]any{"direction": "column"},
			Text("Header"),
			Button("Click", nil),
		),
		Flex(map[string]any{"direction": "row"},
			Workspace(nil),
			Datetime(nil),
		),
	)

	if len(w.Children) != 2 {
		t.Errorf("expected 2 children, got %d", len(w.Children))
	}

	flex1 := w.Children[0]
	if len(flex1.Children) != 2 {
		t.Errorf("expected 2 flex children, got %d", len(flex1.Children))
	}
}

func TestBarUIcontainsHelloText(t *testing.T) {
	ui := BarUI()
	found := findButtonElement(ui, "Click Me")
	if !found {
		t.Error("expected Button('Click Me') in BarUI")
	}
}

func findTextElement(el Element, text string) bool {
	if el.Type == "text" && el.Text == text {
		return true
	}
	for _, child := range el.Children {
		if findTextElement(child, text) {
			return true
		}
	}
	return false
}

func TestBarUIcontainsButton(t *testing.T) {
	ui := BarUI()
	found := findButtonElement(ui, "Click Me")
	if !found {
		t.Error("expected Button('Click Me') in BarUI")
	}
}

func findButtonElement(el Element, text string) bool {
	if el.Type == "button" && el.Text == text {
		return true
	}
	for _, child := range el.Children {
		if findButtonElement(child, text) {
			return true
		}
	}
	return false
}

func TestBarUIcontainsAllModules(t *testing.T) {
	ui := BarUI()
	expected := []string{"workspace", "cpu", "ram", "disk", "battery", "volume", "microphone", "datetime", "traybar"}
	for _, name := range expected {
		if !findModuleElement(ui, name) {
			t.Errorf("expected Module('%s') in BarUI", name)
		}
	}
}

func findModuleElement(el Element, name string) bool {
	if el.Type == "module" {
		if n, ok := el.Props["name"].(string); ok && n == name {
			return true
		}
	}
	for _, child := range el.Children {
		if findModuleElement(child, name) {
			return true
		}
	}
	return false
}
