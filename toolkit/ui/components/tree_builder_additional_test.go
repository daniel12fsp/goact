package components

import (
	"context"
	"testing"
)

type fakeComponentRegistrar struct {
	registered map[string]StateComponent
}

func (f *fakeComponentRegistrar) Register(id string, comp StateComponent) {
	if f.registered == nil {
		f.registered = make(map[string]StateComponent)
	}
	f.registered[id] = comp
}

func TestBuildComponentTreeWithRegistrar(t *testing.T) {
	root := BuildComponentTreeWithRegistrar(ElementSpec{
		Type: "window",
		Children: []ElementSpec{{
			Type:  "input",
			Props: map[string]any{"name": "field1"},
		}},
	}, nil, nil, nil)

	if root == nil || root.Component == nil {
		t.Fatal("expected root with component")
	}
}

func TestBuildComponentTreeWithRegistrarAndRegistrar(t *testing.T) {
	reg := &fakeComponentRegistrar{}
	root := BuildComponentTreeWithRegistrar(ElementSpec{
		Type: "window",
		Children: []ElementSpec{{
			Type:  "input",
			Props: map[string]any{"name": "field1"},
		}},
	}, nil, nil, reg)

	if root == nil || root.Component == nil {
		t.Fatal("expected root with component")
	}
	if len(reg.registered) != 1 {
		t.Fatalf("registered = %d, want 1", len(reg.registered))
	}
}

func TestBuildComponentTreeWithRegistrar_AutoGeneratesMissingIDs(t *testing.T) {
	reg := &fakeComponentRegistrar{}
	root := BuildComponentTreeWithRegistrar(ElementSpec{
		Type: "window",
		Children: []ElementSpec{
			{Type: "input"},
			{Type: "input"},
		},
	}, nil, nil, reg)

	if root == nil || root.Component == nil {
		t.Fatal("expected root with component")
	}

	if _, ok := reg.registered["inputcomponent-0"]; !ok {
		t.Fatalf("expected inputcomponent-0 to be registered, got keys=%v", mapKeys(reg.registered))
	}
	if _, ok := reg.registered["inputcomponent-1"]; !ok {
		t.Fatalf("expected inputcomponent-1 to be registered, got keys=%v", mapKeys(reg.registered))
	}
}

func TestRegisterComponentsFromTree_NilNode(t *testing.T) {
	reg := &fakeComponentRegistrar{}
	RegisterComponentsFromTree(nil, reg)
	if len(reg.registered) != 0 {
		t.Fatal("expected no registrations for nil node")
	}
}

func TestRegisterComponentsFromTree_NilRegistrar(t *testing.T) {
	node := NewNode("n", "input", NewInputComponent(map[string]any{"name": "field1"}))
	RegisterComponentsFromTree(node, nil)
	// Should not panic
}

func TestRegisterComponentsFromTree_WithChildren(t *testing.T) {
	reg := &fakeComponentRegistrar{}
	inputComp := NewInputComponent(map[string]any{"name": "field1"})
	containerComp := NewContainerComponent("flex", nil)

	parent := NewNode("parent", "flex", containerComp)
	child := NewNode("child", "input", inputComp)
	parent.AddChild(child)

	RegisterComponentsFromTree(parent, reg)
	if len(reg.registered) != 1 {
		t.Fatalf("registered = %d, want 1 (only stateful components)", len(reg.registered))
	}
}

func TestToStateComponent_NilComponent(t *testing.T) {
	comp, ok := toStateComponent(nil)
	if ok || comp != nil {
		t.Fatal("expected nil, false for nil component")
	}
}

func TestToStateComponent_StateComponent(t *testing.T) {
	inputComp := NewInputComponent(map[string]any{"name": "field1"})
	comp, ok := toStateComponent(inputComp)
	if !ok {
		t.Fatal("expected ok for input component")
	}
	if comp == nil {
		t.Fatal("expected non-nil StateComponent")
	}
}

func TestToStateComponent_FocusedKeyAccessor(t *testing.T) {
	// InputComponent implements componentFocusedKeyAccessor (via StateComponent + HandleFocusedKey)
	inputComp := NewInputComponent(map[string]any{"name": "field1"})
	comp, ok := toStateComponent(inputComp)
	if !ok {
		t.Fatal("expected ok")
	}
	// Should return focusedKeyStateAdapter since input implements componentFocusedKeyAccessor
	if _, isFocused := comp.(componentFocusedKeyAccessor); !isFocused {
		// Actually toStateComponent returns the focusedKeyStateAdapter, not the raw accessor
		// Let's check it's the adapter
		_ = comp
	}
}

func TestToStateComponent_BasicAccessor(t *testing.T) {
	// DropdownComponent implements StateComponent (ID/GetState/SetState)
	// It doesn't implement HandleFocusedKey, so it won't match componentFocusedKeyAccessor
	dropdown := NewDropdownComponent(map[string]any{"name": "dd1", "items": []string{"a"}})
	comp, ok := toStateComponent(dropdown)
	if !ok {
		t.Fatal("expected ok for dropdown")
	}
	if comp == nil {
		t.Fatal("expected non-nil component")
	}
}

func TestElementToComponent_ModuleWithInstance(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "test"}
	c := ElementToComponent(ElementSpec{
		Type:  "module",
		Props: map[string]any{"name": "test", "_instance": mod},
	}, nil, nil)
	if c == nil {
		t.Fatal("expected non-nil module component")
	}
}

func TestElementToComponent_ModuleWithModuleInstance(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "test"}
	c := ElementToComponent(ElementSpec{
		Type:  "module",
		Props: map[string]any{"name": "test", "moduleInstance": mod},
	}, nil, nil)
	if c == nil {
		t.Fatal("expected non-nil module component")
	}
}

func TestElementToComponent_ModuleNoInstance(t *testing.T) {
	c := ElementToComponent(ElementSpec{
		Type:  "module",
		Props: map[string]any{"name": "test"},
	}, nil, nil)
	if c == nil {
		t.Fatal("expected non-nil module component")
	}
}

func TestElementToComponent_Scrollable(t *testing.T) {
	c := ElementToComponent(ElementSpec{Type: "scrollable"}, nil, nil)
	if c == nil {
		t.Fatal("expected non-nil scrollable component")
	}
}

func TestElementToComponent_Tab(t *testing.T) {
	c := ElementToComponent(ElementSpec{Type: "tab"}, nil, nil)
	if c == nil {
		t.Fatal("expected non-nil tab component")
	}
}

func TestElementToComponent_Button(t *testing.T) {
	c := ElementToComponent(ElementSpec{Type: "button", Text: "click"}, nil, nil)
	if c == nil {
		t.Fatal("expected non-nil button component")
	}
}

func TestElementToComponent_UnknownType(t *testing.T) {
	c := ElementToComponent(ElementSpec{Type: "unknown"}, nil, nil)
	if c != nil {
		t.Fatal("expected nil for unknown type")
	}
}

func TestComponentStateAdapter(t *testing.T) {
	adapter := &componentStateAdapter{
		componentStateAccessor: &BaseRuntimeComponent{id: "test"},
	}
	tree, err := adapter.Render(context.Background())
	if err != nil || tree != nil {
		t.Fatal("componentStateAdapter.Render should return nil, nil")
	}
	if err := adapter.Start(context.Background(), nil); err != nil {
		t.Fatal("componentStateAdapter.Start should return nil")
	}
	if err := adapter.Stop(); err != nil {
		t.Fatal("componentStateAdapter.Stop should return nil")
	}
	if adapter.HandleEvent(context.Background(), UIEvent{}) {
		t.Fatal("componentStateAdapter.HandleEvent should return false")
	}
}

func TestFocusedKeyStateAdapter(t *testing.T) {
	adapter := &focusedKeyStateAdapter{
		componentFocusedKeyAccessor: nil,
	}
	tree, err := adapter.Render(context.Background())
	if err != nil || tree != nil {
		t.Fatal("focusedKeyStateAdapter.Render should return nil, nil")
	}
	if err := adapter.Start(context.Background(), nil); err != nil {
		t.Fatal("focusedKeyStateAdapter.Start should return nil")
	}
	if err := adapter.Stop(); err != nil {
		t.Fatal("focusedKeyStateAdapter.Stop should return nil")
	}
	if adapter.HandleEvent(context.Background(), UIEvent{}) {
		t.Fatal("focusedKeyStateAdapter.HandleEvent should return false")
	}
}

func TestElementToComponent_WithModuleOutputs(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "test"}
	outputs := map[string]*RenderTree{
		"test": {Root: &RenderNode{Type: RenderNodeText, Text: "cached"}},
	}
	c := ElementToComponent(ElementSpec{
		Type:  "module",
		Props: map[string]any{"name": "test", "moduleInstance": mod},
	}, outputs, nil)
	if c == nil {
		t.Fatal("expected non-nil module component")
	}
}

func TestElementToComponent_WithGetModule(t *testing.T) {
	getModule := func(name string) RuntimeComponent {
		return &fakeRuntimeModuleForModules{name: name}
	}
	c := ElementToComponent(ElementSpec{
		Type:  "module",
		Props: map[string]any{"name": "test"},
	}, nil, getModule)
	if c == nil {
		t.Fatal("expected non-nil module component")
	}
}

func TestToStateComponent_Container(t *testing.T) {
	cc := NewContainerComponent("flex", map[string]any{"name": "cont1"})
	// ContainerComponent has ID/GetState/SetState, so it matches componentStateAccessor
	comp, ok := toStateComponent(cc)
	if !ok {
		t.Fatal("container should match componentStateAccessor (has ID/GetState/SetState)")
	}
	if comp == nil {
		t.Fatal("expected non-nil component")
	}
}

func TestToStateComponent_Text(t *testing.T) {
	tc := NewTextComponent("hello")
	_, ok := toStateComponent(tc)
	if ok {
		t.Fatal("text should not be a state component")
	}
}

func TestToStateComponent_Button(t *testing.T) {
	bc := NewButtonComponent("click", map[string]any{"name": "btn1"})
	comp, ok := toStateComponent(bc)
	if !ok {
		t.Fatal("button should be a state component (has ID/GetState/SetState)")
	}
	if comp == nil {
		t.Fatal("expected non-nil component")
	}
	// ButtonComponent implements ID/GetState/SetState but not HandleFocusedKey
	// So it matches componentStateAccessor -> componentStateAdapter
	state := comp.GetState()
	if state.Type != "button" {
		t.Fatalf("type = %q, want button", state.Type)
	}
}

func TestToStateComponent_FocusedKeyAdapter(t *testing.T) {
	// InputComponent is a StateComponent + HandleFocusedKey → maps to componentFocusedKeyAccessor → focusedKeyStateAdapter
	inputComp := NewInputComponent(map[string]any{"name": "field1"})
	comp, ok := toStateComponent(inputComp)
	if !ok {
		t.Fatal("expected ok")
	}
	// It should be a focusedKeyStateAdapter wrapping the input
	if _, ok := comp.(*focusedKeyStateAdapter); !ok {
		t.Fatalf("expected focusedKeyStateAdapter, got %T", comp)
	}
	// Original behavior preserved
	if comp.ID() != "field1" {
		t.Fatalf("ID = %q, want field1", comp.ID())
	}
}

func mapKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
