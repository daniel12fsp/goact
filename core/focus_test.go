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

func TestPushSavesAndBlurs(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()
	a := newRecorder("A")
	fm.Focus(a)

	a.events = nil
	fm.Push()

	// Focus should be cleared after Push.
	if fm.Focused() != nil {
		t.Error("expected Focused() == nil after Push")
	}
	// A should have received a blur event.
	if len(a.events) != 1 || a.events[0].Type != EventBlur {
		t.Errorf("expected A to receive blur, got %v", a.events)
	}
}

func TestPopRestoresFocus(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()
	a := newRecorder("A")
	fm.Focus(a)

	fm.Push()          // save A, blur
	a.events = nil
	fm.Pop()           // restore A

	if fm.Focused() != a {
		t.Errorf("Focused() = %v, want A", fm.Focused())
	}
	if len(a.events) != 1 || a.events[0].Type != EventFocus {
		t.Errorf("expected A to receive focus, got %v", a.events)
	}
}

func TestPushWhenNoFocusSavesNil(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()

	fm.Push() // no focus, saves nil on stack

	if fm.Focused() != nil {
		t.Error("expected Focused() == nil after Push with no focus")
	}

	// Pop should restore nil, which means no focus change.
	b := newRecorder("B")
	fm.Focus(b)
	b.events = nil
	fm.Pop() // Focus(nil) → blurs B

	if fm.Focused() != nil {
		t.Error("expected Focused() == nil after Pop restoring nil")
	}
	if len(b.events) != 1 || b.events[0].Type != EventBlur {
		t.Errorf("expected B to receive blur, got %v", b.events)
	}
}

func TestPopOnEmptyStackIsNoop(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()
	a := newRecorder("A")
	fm.Focus(a)

	// Pop on empty stack should not affect focus.
	fm.Pop()

	if fm.Focused() != a {
		t.Errorf("Focused() = %v, want A (unchanged)", fm.Focused())
	}
}

func TestNestedPushPopLIFOOrder(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()
	a := newRecorder("A")
	b := newRecorder("B")

	fm.Focus(a)
	fm.Push() // stack: [A]
	fm.Focus(b)
	fm.Push() // stack: [A, B]

	if fm.Focused() != nil {
		t.Error("expected Focused() == nil after second Push")
	}

	// First Pop restores B (LIFO).
	fm.Pop()
	if fm.Focused() != b {
		t.Errorf("Focused() = %v, want B (LIFO restore)", fm.Focused())
	}

	// Second Pop restores A.
	fm.Pop()
	if fm.Focused() != a {
		t.Errorf("Focused() = %v, want A (LIFO restore)", fm.Focused())
	}
}

func TestPushPopMultipleLIFOOrder(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()
	a := newRecorder("A")
	b := newRecorder("B")
	c := newRecorder("C")

	fm.Focus(a)
	fm.Push() // stack: [A]

	fm.Focus(b)
	fm.Push() // stack: [A, B]

	fm.Focus(c)
	fm.Push() // stack: [A, B, C]

	// Pop back in LIFO order: C, B, A.
	for _, want := range []Target{c, b, a} {
		fm.Pop()
		if fm.Focused() != want {
			t.Errorf("Focused() = %v, want %v", fm.Focused(), want)
		}
	}

	// No more stack — Pop is no-op.
	fm.Pop()
	if fm.Focused() != a {
		t.Errorf("expected focus unchanged after Pop on empty stack, got %v", fm.Focused())
	}
}

func TestFocusBetweenPushAndPopDoesNotAffectRestore(t *testing.T) {
	t.Parallel()
	fm := NewFocusManager()
	a := newRecorder("A")
	b := newRecorder("B")

	fm.Focus(a)
	fm.Push() // saves A on stack

	// Focus changes between Push and Pop.
	fm.Focus(b)

	// Pop restores saved A, blurring B.
	b.events = nil
	a.events = nil
	fm.Pop()

	if fm.Focused() != a {
		t.Errorf("Focused() = %v, want A (restored from stack)", fm.Focused())
	}
	if len(b.events) != 1 || b.events[0].Type != EventBlur {
		t.Errorf("expected B to receive blur, got %v", b.events)
	}
	if len(a.events) != 1 || a.events[0].Type != EventFocus {
		t.Errorf("expected A to receive focus, got %v", a.events)
	}
}
