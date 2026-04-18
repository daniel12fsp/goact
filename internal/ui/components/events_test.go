package components

import (
	"context"
	"sync"
	"testing"
)

func TestEventDispatch_LookupAndHandle(t *testing.T) {
	reg := NewRegistry()
	d := NewDispatcher(reg)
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
	reg := NewRegistry()
	d := NewDispatcher(reg)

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

func TestConcurrentEvents_RegistryRemainsConsistentUnderLoad(t *testing.T) {
	reg := NewRegistry()
	m := &mockComponent{handleReturn: true}
	reg.Register(99, m)

	d := NewDispatcher(reg)
	var wg sync.WaitGroup
	for i := 0; i < 500; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d.Dispatch(context.Background(), Event{Type: EventButtonPress, Target: 99})
		}()
	}
	wg.Wait()

	if reg.Len() != 1 {
		t.Fatalf("expected registry len 1, got %d", reg.Len())
	}
}
