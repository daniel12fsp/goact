package dsl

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
	m := Workspace(map[string]any{"align": "center"}, nil)
	if m.Type != "module" {
		t.Errorf("expected type module, got %s", m.Type)
	}
	if m.Props["name"] != "workspace" {
		t.Errorf("expected name 'workspace', got %v", m.Props["name"])
	}
	if m.Props[PropModuleInstance] != nil {
		t.Error("expected nil module instance for nil input")
	}
}

func TestModuleNilProps(t *testing.T) {
	m := Datetime(nil, nil)
	if m.Props["name"] != "datetime" {
		t.Errorf("expected name 'datetime', got %v", m.Props["name"])
	}
	if m.Props[PropModuleInstance] != nil {
		t.Error("expected nil module instance for nil input")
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
		Props: map[string]any{"color": "#ff0000", "size": 10},
	}

	if e.GetProp("color") != "#ff0000" {
		t.Errorf("expected #ff0000, got %v", e.GetProp("color"))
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
			Workspace(nil, nil),
			Datetime(nil, nil),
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

func TestDSL_InputElement(t *testing.T) {
	el := Input(map[string]any{"value": "abc"})
	if el.Type != "input" {
		t.Fatalf("type = %q, want input", el.Type)
	}
	if el.GetProp("value") != "abc" {
		t.Fatalf("value = %v, want abc", el.GetProp("value"))
	}
}

func TestDSL_DropdownElement(t *testing.T) {
	items := []Element{Text("one"), Text("two")}
	el := Dropdown(map[string]any{"maxVisible": 4}, items)
	if el.Type != "dropdown" {
		t.Fatalf("type = %q, want dropdown", el.Type)
	}
	if len(el.Children) != 2 {
		t.Fatalf("children len = %d, want 2", len(el.Children))
	}
}

func TestDSL_SearchTowerElement(t *testing.T) {
	el := SearchTower(map[string]any{"defaultTab": "drun"})
	if el.Type != "searchtower" {
		t.Fatalf("type = %q, want searchtower", el.Type)
	}
	if el.GetProp("defaultTab") != "drun" {
		t.Fatalf("defaultTab = %v, want drun", el.GetProp("defaultTab"))
	}
}

func TestDSL_ScrollableElement(t *testing.T) {
	el := Scrollable(map[string]any{"overflow": "auto"}, Text("a"), Text("b"))
	if el.Type != "scrollable" {
		t.Fatalf("type = %q, want scrollable", el.Type)
	}
	if len(el.Children) != 2 {
		t.Fatalf("children len = %d, want 2", len(el.Children))
	}
}

func TestDSL_TabElement(t *testing.T) {
	el := Tab("drun", map[string]any{"label": "Apps"})
	if el.Type != "tab" {
		t.Fatalf("type = %q, want tab", el.Type)
	}
	if el.GetProp("name") != "drun" {
		t.Fatalf("name = %v, want drun", el.GetProp("name"))
	}
}
