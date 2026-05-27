package core

import (
	"testing"
)

func TestFocusManagerInitiallyNil(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()
	if fm.Focused() != nil {
		t.Error("expected Focused() == nil after NewFocusManager")
	}
}

func TestFocusSetsActiveTarget(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()
	a := newRecorder("A")
	fm.Focus(a)

	if fm.Focused() != a {
		t.Errorf("Focused() = %v, want %v", fm.Focused(), a)
	}
	if len(a.events) != 1 {
		t.Fatalf("target A got %d events, want 1 (focus)", len(a.events))
	}
	if a.events[0].Type != EventFocus {
		t.Errorf("event type = %q, want %q", a.events[0].Type, EventFocus)
	}
}

func TestFocusBlurPreviousTarget(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()
	a := newRecorder("A")
	b := newRecorder("B")

	fm.Focus(a) // A gets focus
	fm.Focus(b) // A gets blur, B gets focus

	if fm.Focused() != b {
		t.Errorf("Focused() = %v, want %v", fm.Focused(), b)
	}

	if len(a.events) != 2 {
		t.Fatalf("target A got %d events, want 2 (focus + blur)", len(a.events))
	}
	if a.events[0].Type != EventFocus {
		t.Errorf("A event[0] = %q, want focus", a.events[0].Type)
	}
	if a.events[1].Type != EventBlur {
		t.Errorf("A event[1] = %q, want blur", a.events[1].Type)
	}

	if len(b.events) != 1 {
		t.Fatalf("target B got %d events, want 1 (focus)", len(b.events))
	}
	if b.events[0].Type != EventFocus {
		t.Errorf("B event[0] = %q, want focus", b.events[0].Type)
	}
}

func TestFocusSameTargetNoOp(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()
	a := newRecorder("A")

	fm.Focus(a)
	fm.Focus(a) // same target, should be a no-op

	if len(a.events) != 1 {
		t.Errorf("target A got %d events, want 1 (focus was only set once)", len(a.events))
	}
}

func TestBlurClearsFocus(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()
	a := newRecorder("A")
	fm.Focus(a)

	// Reset event counter to check blur only.
	a.events = nil
	fm.Blur()

	if fm.Focused() != nil {
		t.Error("expected Focused() == nil after Blur")
	}
	if len(a.events) != 1 {
		t.Fatalf("target A got %d events, want 1 (blur)", len(a.events))
	}
	if a.events[0].Type != EventBlur {
		t.Errorf("event type = %q, want blur", a.events[0].Type)
	}
}

func TestBlurNoopWhenNothingFocused(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()

	// Should not panic or error.
	fm.Blur()
	if fm.Focused() != nil {
		t.Error("expected Focused() == nil after Blur on empty")
	}
}

func TestFocusAutoBlurOnMissingTarget(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()
	a := newRecorder("A")
	b := newRecorder("B")

	fm.Focus(a)

	// Both A and B are in the active set — no blur should happen.
	active := map[Target]bool{a: true, b: true}
	fm.HandleDisappearance(active)

	if fm.Focused() != a {
		t.Error("expected A to still be focused (it's in active set)")
	}
	if len(a.events) != 1 {
		t.Fatalf("target A got %d events, want 1 (no blur dispatched)", len(a.events))
	}

	// Now A disappears from the active set — auto-blur should fire.
	a.events = nil
	delete(active, a)
	fm.HandleDisappearance(active)

	if fm.Focused() != nil {
		t.Error("expected Focused() == nil after A disappeared")
	}
	if len(a.events) != 1 {
		t.Fatalf("target A got %d events after disappearance, want 1 (blur)", len(a.events))
	}
	if a.events[0].Type != EventBlur {
		t.Errorf("event type = %q, want blur", a.events[0].Type)
	}
}

func TestFocusNilClearsWithoutBlurOnNil(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()
	a := newRecorder("A")
	fm.Focus(a)

	a.events = nil
	fm.Focus(nil) // equivalent to Blur

	if fm.Focused() != nil {
		t.Error("expected Focused() == nil after Focus(nil)")
	}
	if len(a.events) != 1 {
		t.Fatalf("target A got %d events, want 1 (blur)", len(a.events))
	}
	if a.events[0].Type != EventBlur {
		t.Errorf("event type = %q, want blur", a.events[0].Type)
	}
}

func TestHandleDisappearanceNoopWhenNothingFocused(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()

	// Should not panic.
	fm.HandleDisappearance(map[Target]bool{})
	if fm.Focused() != nil {
		t.Error("expected Focused() == nil")
	}
}
