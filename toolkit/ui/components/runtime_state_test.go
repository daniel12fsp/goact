package components

import (
	"context"
	"testing"
)

func TestBaseRuntimeComponent_ID(t *testing.T) {
	b := &BaseRuntimeComponent{id: "test-id"}
	if b.ID() != "test-id" {
		t.Fatalf("ID = %q, want test-id", b.ID())
	}
}

func TestBaseRuntimeComponent_GetState(t *testing.T) {
	b := &BaseRuntimeComponent{id: "test-id"}
	state := b.GetState()
	if state.ID != "test-id" {
		t.Fatalf("ID = %q, want test-id", state.ID)
	}
	if !state.Visible {
		t.Fatal("expected visible true")
	}
}

func TestBaseRuntimeComponent_SetState(t *testing.T) {
	b := &BaseRuntimeComponent{id: "test-id"}
	err := b.SetState(context.Background(), ComponentStatePatch{})
	if err != nil {
		t.Fatalf("SetState error: %v", err)
	}
}

func TestSetStateChangeDispatcher(t *testing.T) {
	called := false
	var capturedID string
	var capturedPatch ComponentStatePatch
	fn := func(id string, patch ComponentStatePatch) bool {
		called = true
		capturedID = id
		capturedPatch = patch
		return true
	}
	SetStateChangeDispatcher(fn)
	defer SetStateChangeDispatcher(nil)

	result := DispatchStateChange("comp-1", ComponentStatePatch{Value: "new-value"})
	if !result {
		t.Fatal("expected true from dispatch")
	}
	if !called {
		t.Fatal("expected dispatcher called")
	}
	if capturedID != "comp-1" {
		t.Fatalf("ID = %q, want comp-1", capturedID)
	}
	if capturedPatch.Value != "new-value" {
		t.Fatalf("Value = %q, want new-value", capturedPatch.Value)
	}
}

func TestDispatchStateChange_EmptyID(t *testing.T) {
	SetStateChangeDispatcher(func(id string, patch ComponentStatePatch) bool { return true })
	defer SetStateChangeDispatcher(nil)

	result := DispatchStateChange("", ComponentStatePatch{})
	if result {
		t.Fatal("expected false for empty ID")
	}
}

func TestDispatchStateChange_NoDispatcher(t *testing.T) {
	SetStateChangeDispatcher(nil)
	result := DispatchStateChange("comp-1", ComponentStatePatch{})
	if result {
		t.Fatal("expected false when no dispatcher set")
	}
}

func TestDispatchStateChange_DispatcherReturnsFalse(t *testing.T) {
	SetStateChangeDispatcher(func(id string, patch ComponentStatePatch) bool { return false })
	defer SetStateChangeDispatcher(nil)

	result := DispatchStateChange("comp-1", ComponentStatePatch{})
	if result {
		t.Fatal("expected false when dispatcher returns false")
	}
}
