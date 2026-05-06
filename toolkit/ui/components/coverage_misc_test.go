package components

import (
	"context"
	"testing"
)

func TestRenderElementTree_Basic(t *testing.T) {
	tree := RenderElementTree(context.Background(), ElementSpec{
		Type: "text",
		Text: "hello",
	}, nil, nil, nil)
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
	if tree.Root.Text != "hello" {
		t.Fatalf("text = %q, want hello", tree.Root.Text)
	}
}

func TestRenderElementTree_WithModule(t *testing.T) {
	mod := &appTestModule{name: "test"}
	getModule := func(name string) RuntimeComponent {
		if name == "test" {
			return mod
		}
		return nil
	}
	tree := RenderElementTree(context.Background(), ElementSpec{
		Type: "window",
		Children: []ElementSpec{{
			Type:  "module",
			Props: map[string]any{"name": "test"},
		}},
	}, nil, getModule, nil)
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
}

func TestRenderElementTree_WithRegistrar(t *testing.T) {
	reg := &fakeComponentRegistrar{}
	tree := RenderElementTree(context.Background(), ElementSpec{
		Type: "window",
		Children: []ElementSpec{{
			Type:  "input",
			Props: map[string]any{"name": "field1"},
		}},
	}, nil, nil, reg)
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
	if len(reg.registered) != 1 {
		t.Fatalf("registered = %d, want 1", len(reg.registered))
	}
}

func TestRenderElementTree_StartError(t *testing.T) {
	mod := &appTestModule{name: "fail", startErr: context.DeadlineExceeded}
	getModule := func(name string) RuntimeComponent {
		return mod
	}
	tree := RenderElementTree(context.Background(), ElementSpec{
		Type:  "module",
		Props: map[string]any{"name": "fail"},
	}, nil, getModule, nil)
	// Should return fallback container tree on error
	if tree == nil || tree.Root == nil {
		t.Fatal("expected fallback render tree on error")
	}
	if tree.Root.Type != RenderNodeContainer {
		t.Fatalf("expected container, got %v", tree.Root.Type)
	}
}

func TestNode_AddChildNil(t *testing.T) {
	n := NewNode("n", "div", nil)
	n.AddChild(nil)
	if len(n.Children) != 0 {
		t.Fatalf("children = %d, want 0", len(n.Children))
	}
}

func TestNode_ChildrenCopy(t *testing.T) {
	n := NewNode("n", "div", nil)
	child1 := NewNode("c1", "div", nil)
	child2 := NewNode("c2", "div", nil)
	n.AddChild(child1)
	n.AddChild(child2)

	copy := n.ChildrenCopy()
	if len(copy) != 2 {
		t.Fatalf("copy len = %d, want 2", len(copy))
	}
	if copy[0] != child1 || copy[1] != child2 {
		t.Fatal("copy mismatch")
	}
	// Mutating copy shouldn't affect original
	copy[0] = nil
	if n.Children[0] != child1 {
		t.Fatal("original children mutated via copy")
	}
}

func TestMountTree_NilRoot(t *testing.T) {
	backend := newFakeBackend()
	if err := MountTree(backend, nil, 0); err != nil {
		t.Fatalf("MountTree nil root error: %v", err)
	}
}

func TestMountTree_NilChild(t *testing.T) {
	backend := newFakeBackend()
	root := NewNode("root", "root", &mockComponent{})
	root.Children = append(root.Children, nil)
	if err := MountTree(backend, root, 0); err != nil {
		t.Fatalf("MountTree error: %v", err)
	}
}

func TestUnmountTree_NilRoot(t *testing.T) {
	backend := newFakeBackend()
	if err := UnmountTree(backend, nil); err != nil {
		t.Fatalf("UnmountTree nil root error: %v", err)
	}
}

func TestUnmountTree_NilChild(t *testing.T) {
	backend := newFakeBackend()
	root := NewNode("root", "root", &mockComponent{})
	root.Children = append(root.Children, nil)
	if err := MountTree(backend, root, 0); err != nil {
		t.Fatalf("MountTree error: %v", err)
	}
	if err := UnmountTree(backend, root); err != nil {
		t.Fatalf("UnmountTree error: %v", err)
	}
}

func TestUnmountTree_WindowZero(t *testing.T) {
	backend := newFakeBackend()
	root := NewNode("root", "root", &mockComponent{})
	root.Window = 0 // no window to destroy
	if err := UnmountTree(backend, root); err != nil {
		t.Fatalf("UnmountTree error: %v", err)
	}
}

func TestReconcile_NilRoot(t *testing.T) {
	rec := NewReconciler(newFakeBackend())
	if err := rec.Reconcile(nil, &LayoutResult{}, 0); err != nil {
		t.Fatalf("Reconcile nil root error: %v", err)
	}
}

func TestReconcile_NilLayout(t *testing.T) {
	rec := NewReconciler(newFakeBackend())
	root := NewNode("root", "root", nil)
	if err := rec.Reconcile(root, nil, 0); err != nil {
		t.Fatalf("Reconcile nil layout error: %v", err)
	}
}

func TestReconcile_NilNodeInLayout(t *testing.T) {
	rec := NewReconciler(newFakeBackend())
	root := NewNode("root", "root", nil)
	layout := &LayoutResult{
		Nodes: []*Node{nil},
		Boxes: []Box{{X: 0, Y: 0, W: 10, H: 10}},
	}
	if err := rec.Reconcile(root, layout, 0); err != nil {
		t.Fatalf("Reconcile nil node error: %v", err)
	}
}

func TestReconcile_ExistingWindow(t *testing.T) {
	backend := newFakeBackend()
	rec := NewReconciler(backend)
	root := NewNode("root", "root", nil)
	n := NewNode("n", "div", &mockComponent{})
	root.AddChild(n)

	// First reconcile creates window
	first := &LayoutResult{Nodes: []*Node{n}, Boxes: []Box{{X: 0, Y: 0, W: 10, H: 10}}}
	if err := rec.Reconcile(root, first, 0); err != nil {
		t.Fatalf("first reconcile error: %v", err)
	}
	if n.Window == 0 {
		t.Fatal("expected window assigned")
	}

	// Second reconcile configures existing window
	second := &LayoutResult{Nodes: []*Node{n}, Boxes: []Box{{X: 5, Y: 5, W: 20, H: 20}}}
	if err := rec.Reconcile(root, second, 0); err != nil {
		t.Fatalf("second reconcile error: %v", err)
	}
	if backend.configured[n.Window] != second.Boxes[0] {
		t.Fatalf("configured = %+v, want %+v", backend.configured[n.Window], second.Boxes[0])
	}
}

func TestRenderNodeTree_NilNode(t *testing.T) {
	tree := RenderNodeTree(context.Background(), nil, nil)
	if tree == nil {
		t.Fatal("expected non-nil tree")
	}
	if tree.Root == nil {
		t.Fatal("expected root")
	}
	if tree.Root.Type != RenderNodeContainer {
		t.Fatalf("type = %v, want container", tree.Root.Type)
	}
}

func TestRenderNodeTree_NoChildrenNoComponent(t *testing.T) {
	root := NewNode("root", "container", nil)
	tree := RenderNodeTree(context.Background(), nil, root)
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
	if tree.Root.Type != RenderNodeContainer {
		t.Fatalf("type = %v, want container", tree.Root.Type)
	}
}
