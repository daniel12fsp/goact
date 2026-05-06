package components

import (
	"context"
	"testing"
)

func TestIndexTree_NilRoot(t *testing.T) {
	d := NewDispatcher()
	d.IndexTree(nil)
	// Should not panic
}

func TestIndexTree_NoWindow(t *testing.T) {
	d := NewDispatcher()
	n := NewNode("n", "div", nil)
	n.Window = 0
	d.IndexTree(n)
	if len(d.byWin) != 0 {
		t.Fatalf("byWin = %d, want 0", len(d.byWin))
	}
}

func TestDispatch_NoMatchingWindow(t *testing.T) {
	d := NewDispatcher()
	handled := d.Dispatch(context.Background(), Event{Type: EventButtonPress, Target: 99})
	if handled {
		t.Fatal("expected false for unknown window")
	}
}

func TestDispatch_ComponentReturnsFalse(t *testing.T) {
	d := NewDispatcher()
	m := &mockComponent{handleReturn: false}
	n := NewNode("n", "div", m)
	n.Window = 10
	d.IndexTree(n)

	handled := d.Dispatch(context.Background(), Event{Type: EventButtonPress, Target: 10})
	if handled {
		t.Fatal("expected false when component returns false")
	}
}

func TestDispatch_NilComponent(t *testing.T) {
	d := NewDispatcher()
	n := NewNode("n", "div", nil)
	n.Window = 10
	d.IndexTree(n)

	handled := d.Dispatch(context.Background(), Event{Type: EventButtonPress, Target: 10})
	if handled {
		t.Fatal("expected false for nil component")
	}
}

func TestDispatch_BubblesThroughNilComponents(t *testing.T) {
	d := NewDispatcher()

	parentComp := &mockComponent{handleReturn: true}
	grandparent := NewNode("gp", "div", parentComp)
	parent := NewNode("p", "div", nil) // nil component
	child := NewNode("c", "div", nil)  // nil component
	grandparent.AddChild(parent)
	parent.AddChild(child)

	grandparent.Window = 1
	child.Window = 3
	d.IndexTree(grandparent)

	// Bubbling skips nil components and reaches grandparent
	handled := d.Dispatch(context.Background(), Event{Type: EventButtonPress, Target: 3})
	if !handled {
		t.Fatal("expected handled via grandparent bubbling")
	}
}
