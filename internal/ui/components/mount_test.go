package components

import "testing"

func TestMountRecursive_CreatesCorrectWindowHierarchy(t *testing.T) {
	backend := newFakeBackend()
	reg := NewRegistry()

	root := NewNode("root", "root", &mockComponent{})
	childA := NewNode("child.a", "div", &mockComponent{})
	childB := NewNode("child.b", "div", &mockComponent{})
	grand := NewNode("child.a.0", "div", &mockComponent{})
	childA.AddChild(grand)
	root.AddChild(childA)
	root.AddChild(childB)

	if err := MountTree(backend, root, 0, reg); err != nil {
		t.Fatalf("MountTree() error: %v", err)
	}

	if reg.Len() != 4 {
		t.Fatalf("expected 4 registered components, got %d", reg.Len())
	}

	if backend.parentOf[root.Window] != 0 {
		t.Fatalf("expected root parent 0, got %d", backend.parentOf[root.Window])
	}
	if backend.parentOf[childA.Window] != root.Window {
		t.Fatalf("expected childA parent root")
	}
	if backend.parentOf[childB.Window] != root.Window {
		t.Fatalf("expected childB parent root")
	}
	if backend.parentOf[grand.Window] != childA.Window {
		t.Fatalf("expected grandchild parent childA")
	}
}

func TestUnmount_DestroysWindowsAndCleansRegistry(t *testing.T) {
	backend := newFakeBackend()
	reg := NewRegistry()
	root := NewNode("root", "root", &mockComponent{})
	child := NewNode("child", "div", &mockComponent{})
	root.AddChild(child)

	if err := MountTree(backend, root, 0, reg); err != nil {
		t.Fatalf("MountTree() error: %v", err)
	}
	if err := UnmountTree(backend, root, reg); err != nil {
		t.Fatalf("UnmountTree() error: %v", err)
	}

	if reg.Len() != 0 {
		t.Fatalf("expected empty registry, got %d", reg.Len())
	}
	if len(backend.destroyed) != 2 {
		t.Fatalf("expected 2 destroyed windows, got %d", len(backend.destroyed))
	}
}
