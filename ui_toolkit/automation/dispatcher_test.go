package automation

import (
	"context"
	"testing"
)

func TestDispatcher_WithFluxDispatchFn(t *testing.T) {
	d := NewDispatcher()
	called := false
	d.SetDispatchFn(func(Action) { called = true })
	if err := d.Dispatch(context.Background(), Action{Type: ActionFocus, ComponentID: "x"}); err != nil {
		t.Fatalf("dispatch error: %v", err)
	}
	if !called {
		t.Fatal("expected dispatch function to be called")
	}
}

func TestDispatcher_NoDispatchFnIsNoop(t *testing.T) {
	d := NewDispatcher()
	if err := d.Dispatch(context.Background(), Action{Type: ActionFocus, ComponentID: "x"}); err != nil {
		t.Fatalf("dispatch error: %v", err)
	}
}
