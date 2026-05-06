package components

import (
	"testing"
)

func TestComputeLayout_NilRoot(t *testing.T) {
	result, err := ComputeLayout(nil, 800, 600)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if len(result.Nodes) != 0 {
		t.Fatalf("nodes = %d, want 0", len(result.Nodes))
	}
}

func TestComputeLayout_WithChildren(t *testing.T) {
	root := NewNode("root", "root", nil)
	a := NewNode("a", "div", &mockComponent{})
	b := NewNode("b", "div", &mockComponent{})
	root.AddChild(a)
	root.AddChild(b)

	result, err := ComputeLayout(root, 800, 600)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if len(result.Nodes) != 2 {
		t.Fatalf("nodes = %d, want 2", len(result.Nodes))
	}
	if len(result.Boxes) != 2 {
		t.Fatalf("boxes = %d, want 2", len(result.Boxes))
	}
	// Check that boxes are set on nodes
	if a.Box() != result.Boxes[0] {
		t.Fatalf("node A box = %+v, want %+v", a.Box(), result.Boxes[0])
	}
	if b.Box() != result.Boxes[1] {
		t.Fatalf("node B box = %+v, want %+v", b.Box(), result.Boxes[1])
	}
}

func TestCollectFlexItems_NilRoot(t *testing.T) {
	items, nodes := collectFlexItems(nil)
	if items != nil {
		t.Fatal("expected nil items")
	}
	if nodes != nil {
		t.Fatal("expected nil nodes")
	}
}

func TestCollectFlexItems_NilChild(t *testing.T) {
	root := NewNode("root", "root", nil)
	root.Children = append(root.Children, nil)
	items, nodes := collectFlexItems(root)
	if len(items) != 0 {
		t.Fatalf("items = %d, want 0", len(items))
	}
	if len(nodes) != 0 {
		t.Fatalf("nodes = %d, want 0", len(nodes))
	}
}

func TestCollectFlexItems_NilComponent(t *testing.T) {
	root := NewNode("root", "root", nil)
	child := NewNode("child", "div", nil)
	root.AddChild(child)
	items, nodes := collectFlexItems(root)
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if len(nodes) != 1 {
		t.Fatalf("nodes = %d, want 1", len(nodes))
	}
}
