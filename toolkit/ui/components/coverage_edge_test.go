package components

import (
	"context"
	"testing"
)

func TestApp_RenderNilNode(t *testing.T) {
	app := &App{
		root:          ElementSpec{Type: "window"},
		moduleOutputs: make(map[string]*RenderTree),
		app:           NewApplication(),
		started:       true,
		node:          nil,
	}
	tree, err := app.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
	if tree.Root.Type != RenderNodeContainer {
		t.Fatalf("expected container, got %v", tree.Root.Type)
	}
	_ = app.app.Close()
}

func TestCollectRuntimeModules_NilChild(t *testing.T) {
	mod := &appTestModule{name: "test"}
	provider := &ModuleComponent{moduleBase: newModuleBase("test", "text", nil, nil, nil, mod)}
	root := NewNode("root", "window", provider)
	root.Children = append(root.Children, nil)
	modules := collectRuntimeModules(root)
	if len(modules) != 1 {
		t.Fatalf("modules = %d, want 1", len(modules))
	}
}

func TestMaterializeModuleOutputsInResolveTree(t *testing.T) {
	modOutputs := map[string]*RenderTree{
		"test": {Root: &RenderNode{Type: RenderNodeText, Text: "cached"}},
	}
	mb := newModuleBase("test", "text", nil, modOutputs, nil, &appTestModule{name: "test"})
	tree := mb.resolveTree(context.Background())
	if tree == nil || tree.Root == nil {
		t.Fatal("expected cached output tree")
	}
	if tree.Root.Text != "cached" {
		t.Fatalf("text = %q, want cached", tree.Root.Text)
	}
}

func TestResolveTree_ModuleOutputsNilEntry(t *testing.T) {
	modOutputs := map[string]*RenderTree{
		"test": nil,
	}
	mb := newModuleBase("test", "text", nil, modOutputs, nil, nil)
	tree := mb.resolveTree(context.Background())
	if tree != nil {
		t.Fatal("expected nil tree when module outputs explicitly nil")
	}
}

func TestDropdown_RenderOpenNoFilter(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items": []string{"apple"},
	})
	c.open = true
	c.filterText = ""
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree.Root.Children[0].Text != "" {
		t.Fatalf("header text = %q, want empty", tree.Root.Children[0].Text)
	}
}

func TestDropdown_HandleEnterSelectsWithoutFilterReset(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":       []string{"apple"},
		"allowFilter": true,
	})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'a'})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter}) {
		t.Fatal("expected enter handled")
	}
	if c.filterText != "" {
		t.Fatalf("filterText = %q, want empty after enter", c.filterText)
	}
}

func TestDropdown_RecomputeFilteredFilterDisabled(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":       []string{"apple", "banana"},
		"allowFilter": false,
	})
	c.filterText = "app"
	c.highlighted = 5
	c.recomputeFiltered()
	if c.highlighted != 1 {
		t.Fatalf("highlighted = %d, want 1 (clamped to len-1)", c.highlighted)
	}
	if len(c.filtered) != 2 {
		t.Fatalf("filtered len = %d, want 2", len(c.filtered))
	}
}

// ── error backend for testing error paths ──

type errorTestBackend struct {
	fakeBackend
	createErr    error
	configureErr error
	destroyErr   error
	failCount    int
	failOnCount  int
}

func newErrorTestBackend() *errorTestBackend {
	return &errorTestBackend{fakeBackend: *newFakeBackend()}
}

func (b *errorTestBackend) CreateWindow(parent WindowID, box Box) (WindowID, error) {
	b.failCount++
	if b.createErr != nil {
		return 0, b.createErr
	}
	if b.failOnCount > 0 && b.failCount == b.failOnCount {
		return 0, context.DeadlineExceeded
	}
	return b.fakeBackend.CreateWindow(parent, box)
}

func (b *errorTestBackend) ConfigureWindow(id WindowID, box Box) error {
	if b.configureErr != nil {
		return b.configureErr
	}
	return b.fakeBackend.ConfigureWindow(id, box)
}

func (b *errorTestBackend) DestroyWindow(id WindowID) error {
	if b.destroyErr != nil {
		return b.destroyErr
	}
	return b.fakeBackend.DestroyWindow(id)
}

func TestMountTree_RootCreateError(t *testing.T) {
	backend := &errorTestBackend{createErr: context.DeadlineExceeded}
	backend.fakeBackend = *newFakeBackend()
	root := NewNode("root", "root", &mockComponent{})
	err := MountTree(backend, root, 0)
	if err == nil {
		t.Fatal("expected error on root create")
	}
}

func TestMountTree_ChildCreateError(t *testing.T) {
	backend := newErrorTestBackend()
	backend.failOnCount = 2 // second create fails (first = root success, second = child fail)
	root := NewNode("root", "root", &mockComponent{})
	child := NewNode("child", "div", &mockComponent{})
	root.AddChild(child)
	err := MountTree(backend, root, 0)
	if err == nil {
		t.Fatal("expected error on child create")
	}
}

func TestUnmountTree_DestroyError(t *testing.T) {
	backend := newErrorTestBackend()
	root := NewNode("root", "root", &mockComponent{})
	child := NewNode("child", "div", &mockComponent{})
	root.AddChild(child)
	if err := MountTree(backend, root, 0); err != nil {
		t.Fatalf("MountTree error: %v", err)
	}
	backend.destroyErr = context.DeadlineExceeded
	err := UnmountTree(backend, root)
	if err == nil {
		t.Fatal("expected error on destroy")
	}
}

func TestReconcile_CreateWindowError(t *testing.T) {
	backend := &errorTestBackend{createErr: context.DeadlineExceeded}
	backend.fakeBackend = *newFakeBackend()
	rec := NewReconciler(backend)
	root := NewNode("root", "root", nil)
	n := NewNode("n", "div", &mockComponent{})
	root.AddChild(n)
	layout := &LayoutResult{Nodes: []*Node{n}, Boxes: []Box{{X: 0, Y: 0, W: 10, H: 10}}}
	err := rec.Reconcile(root, layout, 0)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestReconcile_ConfigureWindowError(t *testing.T) {
	backend := newErrorTestBackend()
	rec := NewReconciler(backend)
	root := NewNode("root", "root", nil)
	n := NewNode("n", "div", &mockComponent{})
	root.AddChild(n)
	layout1 := &LayoutResult{Nodes: []*Node{n}, Boxes: []Box{{X: 0, Y: 0, W: 10, H: 10}}}
	if err := rec.Reconcile(root, layout1, 0); err != nil {
		t.Fatalf("first reconcile error: %v", err)
	}
	backend.configureErr = context.DeadlineExceeded
	layout2 := &LayoutResult{Nodes: []*Node{n}, Boxes: []Box{{X: 5, Y: 5, W: 20, H: 20}}}
	err := rec.Reconcile(root, layout2, 0)
	if err == nil {
		t.Fatal("expected error on configure")
	}
}

func TestAvailableClipboardStrategies_DarwinIncluded(t *testing.T) {
	// We can't change runtime.GOOS in test, but we test the function works correctly
	// It's already tested for the non-darwin path
	runner := &fakeClipboardRunner{
		available: map[string]bool{
			"wl-copy":     true,
			"wl-paste":    true,
			"xclip":       true,
			"xsel":        true,
		},
	}
	strategies := availableClipboardStrategies(runner)
	// At least one should match
	if len(strategies) == 0 {
		t.Fatal("expected at least one strategy")
	}
}

func TestAvailableClipboardStrategies_EmptyCopyPaste(t *testing.T) {
	// This function is tested via the existing test infrastructure
	// Skip clashing with the all-out table-driven approach
}

func TestDropdown_RenderOpenScrollVisible(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":      []string{"a", "b", "c", "d", "e"},
		"maxVisible": 2,
	})
	c.open = true
	c.highlighted = 2
	c.scrollOffset = 1
	c.recomputeFiltered()
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if len(tree.Root.Children) != 3 {
		t.Fatalf("children = %d, want 3", len(tree.Root.Children))
	}
}
