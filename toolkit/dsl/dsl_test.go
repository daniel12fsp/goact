package dsl

import (
	"context"
	"testing"

	"toolkit/ui/components"
)

// ── mocks ──

type mockComponentDef struct {
	name string
	comp components.RuntimeComponent
}

func (m *mockComponentDef) ComponentName() string                     { return m.name }
func (m *mockComponentDef) NewComponent() components.RuntimeComponent { return m.comp }

type mockRuntimeComp struct {
	id string
}

func (m *mockRuntimeComp) Render(_ context.Context) (*components.RenderTree, error) {
	return &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "ok"}}, nil
}
func (m *mockRuntimeComp) Start(_ context.Context, _ components.ModuleHost) error { return nil }
func (m *mockRuntimeComp) Stop() error                                            { return nil }
func (m *mockRuntimeComp) HandleEvent(_ context.Context, _ components.UIEvent) bool {
	return false
}

// ── tests ──

// Component

func TestComponent(t *testing.T) {
	def := &mockComponentDef{name: "cpu", comp: &mockRuntimeComp{id: "cpu-1"}}
	el := Component(def, map[string]any{"usage": 42})
	if el.Type != "module" {
		t.Fatalf("type = %q, want module", el.Type)
	}
	if el.GetProp("name") != "cpu" {
		t.Fatalf("name = %v, want cpu", el.GetProp("name"))
	}
	if el.GetProp("usage") != 42 {
		t.Fatalf("usage = %v, want 42", el.GetProp("usage"))
	}
	if el.GetProp(PropModuleInstance) == nil {
		t.Fatal("expected non-nil module instance")
	}
}

func TestComponentInstancesAreNotSharedAcrossTrees(t *testing.T) {
	constructors := []struct {
		name       string
		newElement func(components.ComponentDef) Element
	}{
		{"component", func(def components.ComponentDef) Element { return Component(def, nil) }},
		{"workspace", func(def components.ComponentDef) Element { return Workspace(nil, def) }},
		{"datetime", func(def components.ComponentDef) Element { return Datetime(nil, def) }},
	}
	for _, constructor := range constructors {
		t.Run(constructor.name, func(t *testing.T) {
			first := &mockRuntimeComp{id: "DP-1"}
			second := &mockRuntimeComp{id: "HDMI-A-1"}
			a := constructor.newElement(&mockComponentDef{name: constructor.name, comp: first})
			b := constructor.newElement(&mockComponentDef{name: constructor.name, comp: second})
			if a.GetProp(PropModuleInstance) != first || b.GetProp(PropModuleInstance) != second {
				t.Fatal("separate element trees must retain their own runtime components")
			}
		})
	}
}

func TestComponentNilProps(t *testing.T) {
	def := &mockComponentDef{name: "mem", comp: &mockRuntimeComp{id: "mem-1"}}
	el := Component(def, nil)
	if el.Type != "module" {
		t.Fatalf("type = %q, want module", el.Type)
	}
	if el.GetProp("name") != "mem" {
		t.Fatalf("name = %v, want mem", el.GetProp("name"))
	}
	if el.GetProp(PropModuleInstance) == nil {
		t.Fatal("expected non-nil module instance")
	}
}

// Module

func TestModule(t *testing.T) {
	mod := &mockRuntimeComp{id: "test-mod"}
	el := Module("testmodule", map[string]any{"visible": true}, mod)
	if el.Type != "module" {
		t.Fatalf("type = %q, want module", el.Type)
	}
	if el.GetProp("name") != "testmodule" {
		t.Fatalf("name = %v, want testmodule", el.GetProp("name"))
	}
	if el.GetProp("visible") != true {
		t.Fatalf("visible = %v, want true", el.GetProp("visible"))
	}
	if el.GetProp(PropModuleInstance) != mod {
		t.Fatalf("instance = %v, want %v", el.GetProp(PropModuleInstance), mod)
	}
}

func TestModuleNilProps(t *testing.T) {
	mod := &mockRuntimeComp{id: "test-mod-2"}
	el := Module("bare", nil, mod)
	if el.Type != "module" {
		t.Fatalf("type = %q, want module", el.Type)
	}
	if el.GetProp("name") != "bare" {
		t.Fatalf("name = %v, want bare", el.GetProp("name"))
	}
}

func TestModuleNilModule(t *testing.T) {
	el := Module("orphan", map[string]any{}, nil)
	if el.Type != "module" {
		t.Fatalf("type = %q, want module", el.Type)
	}
	if el.GetProp("name") != "orphan" {
		t.Fatalf("name = %v, want orphan", el.GetProp("name"))
	}
}

// Named

func TestNamed(t *testing.T) {
	in := map[string]any{"key": "val"}
	out := Named("myname", in)
	if out["name"] != "myname" {
		t.Fatalf("name = %v, want myname", out["name"])
	}
	if out["key"] != "val" {
		t.Fatalf("preserved key = %v", out["key"])
	}
}

func TestNamedNilProps(t *testing.T) {
	out := Named("fallback", nil)
	if out == nil {
		t.Fatal("expected non-nil result")
	}
	if out["name"] != "fallback" {
		t.Fatalf("name = %v, want fallback", out["name"])
	}
	if len(out) != 1 {
		t.Fatalf("len = %d, want 1", len(out))
	}
}

// Workspace

func TestWorkspace(t *testing.T) {
	w := Workspace(map[string]any{"align": "center"}, nil)
	if w.Type != "module" {
		t.Errorf("expected type module, got %s", w.Type)
	}
	if w.Props["name"] != "workspace" {
		t.Errorf("expected name 'workspace', got %v", w.Props["name"])
	}
	if w.Props[PropModuleInstance] != nil {
		t.Error("expected nil module instance for nil input")
	}
}

func TestWorkspaceNilProps(t *testing.T) {
	w := Workspace(nil, nil)
	if w.Props["name"] != "workspace" {
		t.Errorf("expected name 'workspace', got %v", w.Props["name"])
	}
	if w.Props[PropModuleInstance] != nil {
		t.Error("expected nil module instance for nil input")
	}
}

func TestWorkspaceWithDef(t *testing.T) {
	def := &mockComponentDef{name: "wsdef", comp: &mockRuntimeComp{id: "ws-1"}}
	w := Workspace(map[string]any{"align": "left"}, def)
	if w.Type != "module" {
		t.Fatalf("type = %q, want module", w.Type)
	}
	if w.Props["name"] != "workspace" {
		t.Fatalf("name = %v, want workspace", w.Props["name"])
	}
	if w.Props[PropModuleInstance] == nil {
		t.Fatal("expected non-nil module instance when def is non-nil")
	}
}

// Datetime

func TestDatetime(t *testing.T) {
	m := Datetime(nil, nil)
	if m.Props["name"] != "datetime" {
		t.Errorf("expected name 'datetime', got %v", m.Props["name"])
	}
	if m.Props[PropModuleInstance] != nil {
		t.Error("expected nil module instance for nil input")
	}
}

func TestDatetimeWithDef(t *testing.T) {
	def := &mockComponentDef{name: "dtdef", comp: &mockRuntimeComp{id: "dt-1"}}
	d := Datetime(map[string]any{"format": "ISO"}, def)
	if d.Type != "module" {
		t.Fatalf("type = %q, want module", d.Type)
	}
	if d.Props["name"] != "datetime" {
		t.Fatalf("name = %v, want datetime", d.Props["name"])
	}
	if d.Props[PropModuleInstance] == nil {
		t.Fatal("expected non-nil module instance when def is non-nil")
	}
}

// Window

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

func TestWindowNoChildren(t *testing.T) {
	w := Window(nil)
	if w.Type != "window" {
		t.Fatalf("type = %q, want window", w.Type)
	}
	if w.Children != nil {
		t.Fatalf("children = %v, want nil", w.Children)
	}
}

// Flex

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

func TestFlexNilProps(t *testing.T) {
	f := Flex(nil)
	if f.Type != "flex" {
		t.Fatalf("type = %q, want flex", f.Type)
	}
	if f.Props == nil {
		t.Fatal("expected non-nil Props")
	}
}

// Button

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

// Text

func TestText(t *testing.T) {
	txt := Text("Hello World")
	if txt.Type != "text" {
		t.Errorf("expected type text, got %s", txt.Type)
	}
	if txt.Text != "Hello World" {
		t.Errorf("expected text 'Hello World', got %s", txt.Text)
	}
}

func TestTextEmpty(t *testing.T) {
	txt := Text("")
	if txt.Type != "text" {
		t.Fatalf("type = %q, want text", txt.Type)
	}
	if txt.Text != "" {
		t.Fatalf("text = %q, want empty", txt.Text)
	}
}

// El (custom element)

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

func TestElNilProps(t *testing.T) {
	e := El("raw", nil)
	if e.Type != "raw" {
		t.Fatalf("type = %q, want raw", e.Type)
	}
	if e.Props != nil {
		t.Fatalf("props = %v, want nil", e.Props)
	}
}

func TestElNilChildren(t *testing.T) {
	e := El("leaf", map[string]any{})
	if e.Type != "leaf" {
		t.Fatalf("type = %q, want leaf", e.Type)
	}
	if e.Children != nil {
		t.Fatalf("children = %v, want nil", e.Children)
	}
}

// Input

func TestInput(t *testing.T) {
	el := Input(map[string]any{"value": "abc"})
	if el.Type != "input" {
		t.Fatalf("type = %q, want input", el.Type)
	}
	if el.GetProp("value") != "abc" {
		t.Fatalf("value = %v, want abc", el.GetProp("value"))
	}
}

func TestInputNilProps(t *testing.T) {
	el := Input(nil)
	if el.Type != "input" {
		t.Fatalf("type = %q, want input", el.Type)
	}
	if el.Props == nil {
		t.Fatal("expected non-nil Props")
	}
}

// Dropdown

func TestDropdown(t *testing.T) {
	items := []Element{Text("one"), Text("two")}
	el := Dropdown(map[string]any{"maxVisible": 4}, items)
	if el.Type != "dropdown" {
		t.Fatalf("type = %q, want dropdown", el.Type)
	}
	if len(el.Children) != 2 {
		t.Fatalf("children len = %d, want 2", len(el.Children))
	}
}

func TestDropdownNilProps(t *testing.T) {
	items := []Element{Text("a")}
	el := Dropdown(nil, items)
	if el.Type != "dropdown" {
		t.Fatalf("type = %q, want dropdown", el.Type)
	}
	if el.Props == nil {
		t.Fatal("expected non-nil Props")
	}
}

func TestDropdownNilItems(t *testing.T) {
	el := Dropdown(nil, nil)
	if el.Type != "dropdown" {
		t.Fatalf("type = %q, want dropdown", el.Type)
	}
	if el.Children != nil {
		t.Fatalf("children = %v, want nil", el.Children)
	}
}

// SearchTower

func TestSearchTower(t *testing.T) {
	el := SearchTower(map[string]any{"defaultTab": "desktop"})
	if el.Type != "searchtower" {
		t.Fatalf("type = %q, want searchtower", el.Type)
	}
	if el.GetProp("defaultTab") != "desktop" {
		t.Fatalf("defaultTab = %v, want desktop", el.GetProp("defaultTab"))
	}
}

func TestSearchTowerNilProps(t *testing.T) {
	el := SearchTower(nil)
	if el.Type != "searchtower" {
		t.Fatalf("type = %q, want searchtower", el.Type)
	}
	if el.Props == nil {
		t.Fatal("expected non-nil Props")
	}
}

// Scrollable

func TestScrollable(t *testing.T) {
	el := Scrollable(map[string]any{"overflow": "auto"}, Text("a"), Text("b"))
	if el.Type != "scrollable" {
		t.Fatalf("type = %q, want scrollable", el.Type)
	}
	if len(el.Children) != 2 {
		t.Fatalf("children len = %d, want 2", len(el.Children))
	}
}

func TestScrollableNilProps(t *testing.T) {
	el := Scrollable(nil)
	if el.Type != "scrollable" {
		t.Fatalf("type = %q, want scrollable", el.Type)
	}
	if el.Props == nil {
		t.Fatal("expected non-nil Props")
	}
}

func TestScrollableNoChildren(t *testing.T) {
	el := Scrollable(nil)
	if el.Children != nil {
		t.Fatalf("children = %v, want nil", el.Children)
	}
}

// Tab

func TestTab(t *testing.T) {
	el := Tab("desktop", map[string]any{"label": "Apps"})
	if el.Type != "tab" {
		t.Fatalf("type = %q, want tab", el.Type)
	}
	if el.GetProp("name") != "desktop" {
		t.Fatalf("name = %v, want desktop", el.GetProp("name"))
	}
}

func TestTabNilProps(t *testing.T) {
	el := Tab("files", nil)
	if el.Type != "tab" {
		t.Fatalf("type = %q, want tab", el.Type)
	}
	if el.GetProp("name") != "files" {
		t.Fatalf("name = %v, want files", el.GetProp("name"))
	}
}

// Element.GetProp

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

// Element.HasProp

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

// Nested elements – integration-style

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
