package components

import (
	"context"
	"testing"
)

type triggerableRuntimeModule struct {
	triggerCalls int
	renderTree   *RenderTree
}

func (m *triggerableRuntimeModule) Render(_ context.Context) (*RenderTree, error) {
	if m.renderTree != nil {
		return m.renderTree, nil
	}
	return &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: "ok"}}, nil
}
func (m *triggerableRuntimeModule) Start(_ context.Context, _ ModuleHost) error { return nil }
func (m *triggerableRuntimeModule) Stop() error                                 { return nil }
func (m *triggerableRuntimeModule) HandleEvent(_ context.Context, _ UIEvent) bool { return false }
func (m *triggerableRuntimeModule) Trigger(_ context.Context, _ func()) {
	m.triggerCalls++
}

type statefulRuntimeModule struct {
	id        string
	value     string
	stateErr  error
}

func (m *statefulRuntimeModule) Render(_ context.Context) (*RenderTree, error) {
	return &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: m.value}}, nil
}
func (m *statefulRuntimeModule) Start(_ context.Context, _ ModuleHost) error { return nil }
func (m *statefulRuntimeModule) Stop() error                                 { return nil }
func (m *statefulRuntimeModule) HandleEvent(_ context.Context, _ UIEvent) bool { return false }
func (m *statefulRuntimeModule) ID() string { return m.id }
func (m *statefulRuntimeModule) GetState() ComponentState {
	return ComponentState{ID: m.id, Type: "test", Value: m.value, Visible: true}
}
func (m *statefulRuntimeModule) SetState(_ context.Context, patch ComponentStatePatch) error {
	if m.stateErr != nil {
		return m.stateErr
	}
	if patch.Value != nil {
		if v, ok := patch.Value.(string); ok {
			m.value = v
		}
	}
	return nil
}

func TestModuleBase_Trigger(t *testing.T) {
	mod := &triggerableRuntimeModule{}
	mb := newModuleBase("test", "text", nil, nil, nil, mod)

	called := false
	mb.Trigger(context.Background(), func() { called = true })
	if mod.triggerCalls != 1 {
		t.Fatalf("triggerCalls = %d, want 1", mod.triggerCalls)
	}
	if called {
		t.Fatal("requestUpdate should not be called when TriggerableRuntimeComponent handles it")
	}

	// Second trigger should be a no-op due to sync.Once
	mb.Trigger(context.Background(), func() { called = true })
	if mod.triggerCalls != 1 {
		t.Fatalf("triggerCalls = %d, want 1 (should be once)", mod.triggerCalls)
	}
}

func TestModuleBase_TriggerNilRequestUpdate(t *testing.T) {
	mod := &triggerableRuntimeModule{}
	mb := newModuleBase("test", "text", nil, nil, nil, mod)
	mb.Trigger(context.Background(), nil)
	// triggerOnce was consumed with nil, so subsequent triggers should still invoke TriggerableRuntimeComponent
}

func TestModuleBase_TriggerNonTriggerable(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "test"}
	mb := newModuleBase("test", "text", nil, nil, nil, mod)

	called := false
	mb.Trigger(context.Background(), func() { called = true })
	if !called {
		t.Fatal("expected requestUpdate called for non-triggerable module")
	}
}

func TestModuleBase_GetLayout(t *testing.T) {
	mb := newModuleBase("test", "text", nil, nil, nil, nil)
	_ = mb.GetLayout()
}

func TestModuleBase_Handle(t *testing.T) {
	mb := newModuleBase("test", "text", nil, nil, nil, nil)
	if mb.Handle(context.Background(), Event{Type: EventButtonPress}) {
		t.Fatal("expected Handle to return false")
	}
}

func TestModuleBase_Render(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "test"}
	mb := newModuleBase("test", "text", map[string]any{"onClick": func() {}}, nil, nil, mod)
	tree, err := mb.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
	if tree.Root.ModuleName != "test" {
		t.Fatalf("ModuleName = %q, want test", tree.Root.ModuleName)
	}
}

func TestModuleBase_RenderNilTree(t *testing.T) {
	// Use a module that renders nil tree
	mod := &nilRenderModule{}
	mb := newModuleBase("test", "text", nil, nil, nil, mod)
	result, err := mb.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if result != nil {
		t.Fatal("expected nil result when resolved tree is nil")
	}
}

type nilRenderModule struct{}

func (m *nilRenderModule) Render(_ context.Context) (*RenderTree, error) { return nil, nil }
func (m *nilRenderModule) Start(_ context.Context, _ ModuleHost) error  { return nil }
func (m *nilRenderModule) Stop() error                                  { return nil }
func (m *nilRenderModule) HandleEvent(_ context.Context, _ UIEvent) bool { return false }

func TestModuleBase_RenderWithModuleOutputs(t *testing.T) {
	modOutputs := map[string]*RenderTree{
		"test": {Root: &RenderNode{Type: RenderNodeText, Text: "from-output"}},
	}
	mod := &fakeRuntimeModuleForModules{name: "test"}
	mb := newModuleBase("test", "text", nil, modOutputs, nil, mod)
	tree, err := mb.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree.Root.Text != "from-output" {
		t.Fatalf("text = %q, want from-output", tree.Root.Text)
	}
}

func TestModuleBase_RenderWithNilModuleOutput(t *testing.T) {
	modOutputs := map[string]*RenderTree{
		"test": nil,
	}
	mod := &fakeRuntimeModuleForModules{name: "test"}
	mb := newModuleBase("test", "text", nil, modOutputs, nil, mod)
	result, err := mb.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if result != nil {
		t.Fatal("expected nil result when module output is nil")
	}
}

func TestModuleBase_RenderWithStyleOverrides(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "test", rendered: &RenderTree{Root: &RenderNode{Type: RenderNodeContainer}}}
	mb := newModuleBase("test", "text", map[string]any{
		"style": map[string]any{
			"borderRadius": 8,
			"background":   "#ff0000",
		},
	}, nil, nil, mod)
	tree, err := mb.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree.Root.Style.BorderRadius != 8 {
		t.Fatalf("borderRadius = %d, want 8", tree.Root.Style.BorderRadius)
	}
}

func TestModuleBase_ResolveTreeNoModuleNoOutputs(t *testing.T) {
	mb := newModuleBase("test", "text", nil, nil, nil, nil)
	tree := mb.resolveTree(context.Background())
	if tree != nil {
		t.Fatal("expected nil tree when no module and no outputs")
	}
}

func TestModuleBase_ResolveTreeWithGetModule(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "test"}
	getModule := func(name string) RuntimeComponent {
		if name == "test" {
			return mod
		}
		return nil
	}
	mb := newModuleBase("test", "text", nil, nil, getModule, nil)
	tree := mb.resolveTree(context.Background())
	if tree == nil || tree.Root == nil {
		t.Fatal("expected resolved tree")
	}
}

func TestModuleBase_ResolveRuntimeModuleDirect(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "test"}
	mb := newModuleBase("test", "text", nil, nil, nil, mod)
	got := mb.resolveRuntimeModule()
	if got == nil {
		t.Fatal("expected module resolved directly")
	}
}

func TestModuleBase_ResolveRuntimeModuleViaGetter(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "test"}
	getModule := func(name string) RuntimeComponent {
		return mod
	}
	mb := newModuleBase("test", "text", nil, nil, getModule, nil)
	got := mb.resolveRuntimeModule()
	if got == nil {
		t.Fatal("expected module resolved via getter")
	}
}

func TestModuleBase_ResolveRuntimeModuleNil(t *testing.T) {
	mb := newModuleBase("test", "text", nil, nil, nil, nil)
	got := mb.resolveRuntimeModule()
	if got != nil {
		t.Fatal("expected nil when no runtime module")
	}
}

func TestModuleBase_RuntimeModuleInfo(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "test"}
	mb := newModuleBase("test", "text", nil, nil, nil, mod)
	name, got := mb.runtimeModuleInfo()
	if name != "test" {
		t.Fatalf("name = %q, want test", name)
	}
	if got == nil {
		t.Fatal("expected non-nil module")
	}
}

func TestModuleBase_ID(t *testing.T) {
	mod := &statefulRuntimeModule{id: "my-module"}
	mb := newModuleBase("test", "text", nil, nil, nil, mod)
	if mb.ID() != "my-module" {
		t.Fatalf("ID = %q, want my-module", mb.ID())
	}
}

func TestModuleBase_ID_NoStateComponent(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "test"}
	mb := newModuleBase("test", "text", nil, nil, nil, mod)
	if mb.ID() != "test" {
		t.Fatalf("ID = %q, want test (fallback to name)", mb.ID())
	}
}

func TestModuleBase_GetState(t *testing.T) {
	mod := &statefulRuntimeModule{id: "my-module", value: "hello"}
	mb := newModuleBase("test", "text", nil, nil, nil, mod)
	state := mb.GetState()
	if state.ID != "my-module" {
		t.Fatalf("ID = %q, want my-module", state.ID)
	}
	if state.Value != "hello" {
		t.Fatalf("Value = %q, want hello", state.Value)
	}
}

func TestModuleBase_GetStateFallback(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "test"}
	mb := newModuleBase("test", "text", nil, nil, nil, mod)
	state := mb.GetState()
	if state.Type != "module" {
		t.Fatalf("type = %q, want module", state.Type)
	}
	if state.ID != "test" {
		t.Fatalf("ID = %q, want test", state.ID)
	}
}

func TestModuleBase_SetState(t *testing.T) {
	mod := &statefulRuntimeModule{id: "my-module", value: "old"}
	mb := newModuleBase("test", "text", nil, nil, nil, mod)
	err := mb.SetState(context.Background(), ComponentStatePatch{Value: "new"})
	if err != nil {
		t.Fatalf("SetState error: %v", err)
	}
	if mod.value != "new" {
		t.Fatalf("value = %q, want new", mod.value)
	}
}

func TestModuleBase_SetStateNonStateful(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "test"}
	mb := newModuleBase("test", "text", nil, nil, nil, mod)
	err := mb.SetState(context.Background(), ComponentStatePatch{Value: "x"})
	if err != nil {
		t.Fatalf("SetState error: %v", err)
	}
}

func TestComposeClickHandler_NilNode(t *testing.T) {
	composeClickHandler(nil, "payload", func() {})
}

func TestComposeClickHandler_WithExistingEventPayload(t *testing.T) {
	node := &RenderNode{Type: RenderNodeText, Text: "hello", EventPayload: "existing"}
	composeClickHandler(node, "extra", func() {})
	if node.EventPayload != "existing|extra" {
		t.Fatalf("EventPayload = %q, want existing|extra", node.EventPayload)
	}
	if !node.Interactive {
		t.Fatal("expected Interactive true")
	}
}

func TestComposeClickHandler_NoEventPayload(t *testing.T) {
	node := &RenderNode{Type: RenderNodeText, Text: "hello"}
	composeClickHandler(node, "payload", func() {})
	if node.EventPayload != "payload" {
		t.Fatalf("EventPayload = %q, want payload", node.EventPayload)
	}
	if !node.Interactive {
		t.Fatal("expected Interactive true")
	}
}

func TestComposeClickHandler_WithChildren(t *testing.T) {
	child := &RenderNode{Type: RenderNodeText, Text: "child"}
	node := &RenderNode{Type: RenderNodeContainer, Children: []*RenderNode{child}}
	composeClickHandler(node, "payload", func() {})
	if child.EventPayload != "payload" {
		t.Fatalf("child EventPayload = %q, want payload", child.EventPayload)
	}
	if !child.Interactive {
		t.Fatal("expected child Interactive true")
	}
}

func TestCloneRenderTree_Nil(t *testing.T) {
	result := cloneRenderTree(nil)
	if result != nil {
		t.Fatal("expected nil")
	}
}

func TestCloneRenderTree_NilRoot(t *testing.T) {
	tree := &RenderTree{Root: nil}
	result := cloneRenderTree(tree)
	if result.Root != nil {
		t.Fatal("expected nil root")
	}
}

func TestCloneRenderTree_WithChildren(t *testing.T) {
	tree := &RenderTree{Root: &RenderNode{
		Type: RenderNodeContainer,
		Children: []*RenderNode{
			{Type: RenderNodeText, Text: "child1"},
			{Type: RenderNodeText, Text: "child2"},
		},
	}}
	result := cloneRenderTree(tree)
	if len(result.Root.Children) != 2 {
		t.Fatalf("children = %d, want 2", len(result.Root.Children))
	}
	if result.Root.Children[0].Text != "child1" {
		t.Fatalf("child text = %q, want child1", result.Root.Children[0].Text)
	}
	// Verify it's a deep clone
	result.Root.Children[0].Text = "modified"
	if tree.Root.Children[0].Text != "child1" {
		t.Fatal("expected original unchanged after clone modification")
	}
}

func TestCloneNode_Nil(t *testing.T) {
	result := cloneNode(nil)
	if result != nil {
		t.Fatal("expected nil")
	}
}

func TestCloneNode_NoChildren(t *testing.T) {
	node := &RenderNode{Type: RenderNodeText, Text: "hello"}
	result := cloneNode(node)
	if result.Text != "hello" {
		t.Fatalf("text = %q, want hello", result.Text)
	}
	if result.Children != nil {
		t.Fatal("expected nil Children for leaf node")
	}
}

func TestModuleBase_RenderWithOnClick(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "test", rendered: &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: "text"}}}
	mb := newModuleBase("test", "text", map[string]any{"onClick": func() {}}, nil, nil, mod)
	tree, err := mb.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if !tree.Root.Interactive {
		t.Fatal("expected Interactive true with onClick")
	}
}
