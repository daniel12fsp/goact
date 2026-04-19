package components

import (
	"context"
	"testing"
)

func TestEventDispatch_LookupAndHandle(t *testing.T) {
	d := NewDispatcher()
	m := &mockComponent{handleReturn: true}
	n := NewNode("n", "div", m)
	n.Window = 10
	d.IndexTree(n)

	handled := d.Dispatch(context.Background(), Event{Type: EventButtonPress, Target: 10})
	if !handled {
		t.Fatal("expected handled event")
	}
}

func TestBubbling_PropagatesToParentWhenChildReturnsFalse(t *testing.T) {
	d := NewDispatcher()

	parentComp := &mockComponent{handleReturn: true}
	childComp := &mockComponent{handleReturn: false}
	parent := NewNode("p", "div", parentComp)
	child := NewNode("c", "div", childComp)
	parent.AddChild(child)
	parent.Window = 1
	child.Window = 2
	d.IndexTree(parent)

	handled := d.Dispatch(context.Background(), Event{Type: EventButtonPress, Target: 2})
	if !handled {
		t.Fatal("expected handled via parent bubbling")
	}
	if parentComp.handleCalls != 1 {
		t.Fatalf("expected parent handle calls 1, got %d", parentComp.handleCalls)
	}
}
