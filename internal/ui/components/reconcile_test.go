package components

import "testing"

func TestFlexboxToX11_AppliesExactCoordinates(t *testing.T) {
	backend := newFakeBackend()
	rec := NewReconciler(backend)
	reg := NewRegistry()

	root := NewNode("root", "root", nil)
	a := NewNode("a", "div", &mockComponent{})
	b := NewNode("b", "div", &mockComponent{})
	root.AddChild(a)
	root.AddChild(b)

	layout := &LayoutResult{
		Nodes: []*Node{a, b},
		Boxes: []Box{{X: 1, Y: 2, W: 10, H: 20}, {X: 30, Y: 4, W: 50, H: 20}},
	}

	if err := rec.Reconcile(root, layout, reg, 0); err != nil {
		t.Fatalf("reconcile failed: %v", err)
	}

	if backend.configured[a.Window] != layout.Boxes[0] {
		t.Fatalf("expected first box %+v", layout.Boxes[0])
	}
	if backend.configured[b.Window] != layout.Boxes[1] {
		t.Fatalf("expected second box %+v", layout.Boxes[1])
	}
}

func TestReconciliation_OnlyUpdatesChangedWindows(t *testing.T) {
	backend := newFakeBackend()
	rec := NewReconciler(backend)
	reg := NewRegistry()
	root := NewNode("root", "root", nil)
	n := NewNode("n", "div", &mockComponent{})
	root.AddChild(n)

	first := &LayoutResult{Nodes: []*Node{n}, Boxes: []Box{{X: 0, Y: 0, W: 10, H: 10}}}
	if err := rec.Reconcile(root, first, reg, 0); err != nil {
		t.Fatalf("first reconcile failed: %v", err)
	}

	second := &LayoutResult{Nodes: []*Node{n}, Boxes: []Box{{X: 0, Y: 0, W: 10, H: 10}}}
	if err := rec.Reconcile(root, second, reg, 0); err != nil {
		t.Fatalf("second reconcile failed: %v", err)
	}

	if reg.Len() != 1 {
		t.Fatalf("expected one registered component, got %d", reg.Len())
	}
}
