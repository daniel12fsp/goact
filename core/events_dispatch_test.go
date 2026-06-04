package core

import (
	"testing"

	"toolkit/flex"
	"toolkit/layout"
)

// testRecorder is a Target that records all events received for test
// assertions. It optionally calls a hook function on each event.
type testRecorder struct {
	name      string
	events    []Event
	onEvent   func(Event)
	stopped   bool
	prevented bool
}

func newRecorder(name string) *testRecorder {
	return &testRecorder{name: name}
}

func (tr *testRecorder) HandleEvent(evt Event) {
	tr.events = append(tr.events, evt)
	if tr.onEvent != nil {
		tr.onEvent(evt)
	}
}

func (tr *testRecorder) NodeIdentity() string { return tr.name }

func (tr *testRecorder) PropagationStopped() bool { return tr.stopped }

func (tr *testRecorder) DefaultPrevented() bool { return tr.prevented }

func TestClickBubblesAndStop(t *testing.T) {
	t.Parallel()

	child := newRecorder("child")
	parent := newRecorder("parent")

	disp := NewDispatcher()
	disp.SetParent(child, parent)

	hr := layout.HitRegion{
		Rect: flex.Rect{X: 0, Y: 0, Width: 10, Height: 10},
		Z:    1,
	}
	hit := &HitResult{Target: child, Region: hr}

	evt := Event{Type: EventClick}
	disp.DispatchClick(evt, hit)

	if len(child.events) != 1 {
		t.Errorf("child got %d events, want 1", len(child.events))
	}
	if len(parent.events) != 1 {
		t.Errorf("parent got %d events, want 1", len(parent.events))
	}
	if child.events[0].Type != EventClick {
		t.Errorf("child event type = %q, want %q", child.events[0].Type, EventClick)
	}

	// Test that StopPropagation prevents the parent from receiving the event.
	childStop := newRecorder("child-stop")
	childStop.onEvent = func(evt Event) {
		childStop.stopped = true
	}
	parentStop := newRecorder("parent-stop")

	disp2 := NewDispatcher()
	disp2.SetParent(childStop, parentStop)

	hr2 := layout.HitRegion{
		Rect: flex.Rect{X: 0, Y: 0, Width: 10, Height: 10},
		Z:    1,
	}
	hit2 := &HitResult{Target: childStop, Region: hr2}

	evt2 := Event{Type: EventClick}
	disp2.DispatchClick(evt2, hit2)

	if len(childStop.events) != 1 {
		t.Errorf("child-stop got %d events, want 1", len(childStop.events))
	}
	if len(parentStop.events) != 0 {
		t.Errorf("parent-stop got %d events, want 0 (propagation should be stopped)", len(parentStop.events))
	}
}

func TestInputDirectRouting(t *testing.T) {
	t.Parallel()

	focused := newRecorder("focused")
	other := newRecorder("other")

	disp := NewDispatcher()

	// Dispatch a key event to the focused target.
	evt := Event{Type: EventKeyDown, Data: "some-key"}
	disp.DispatchKey(evt, focused)

	if len(focused.events) != 1 {
		t.Errorf("focused target got %d events, want 1", len(focused.events))
	}
	if len(other.events) != 0 {
		t.Errorf("other target got %d events, want 0 (direct routing only)", len(other.events))
	}
	if focused.events[0].Type != EventKeyDown {
		t.Errorf("focused event type = %q, want %q", focused.events[0].Type, EventKeyDown)
	}
	if focused.events[0].Target != focused {
		t.Errorf("focused event Target = %v, want focused itself", focused.events[0].Target)
	}
}

func TestPreventDefaultBlocksBuiltinProcessing(t *testing.T) {
	t.Parallel()

	defHandler := newRecorder("default")

	// Target that prevents default.
	preventer := newRecorder("preventer")
	preventer.onEvent = func(evt Event) {
		preventer.prevented = true
	}

	disp := NewDispatcher()
	disp.SetDefaultHandler(defHandler)

	// Dispatch a key event to the preventer: preventer calls PreventDefault
	// (sets stopped=true), so the default handler should NOT receive it.
	evt := Event{Type: EventKeyDown, Data: "tab"}
	disp.DispatchKey(evt, preventer)

	if len(preventer.events) != 1 {
		t.Errorf("preventer got %d events, want 1", len(preventer.events))
	}
	if len(defHandler.events) != 0 {
		t.Errorf("default handler got %d events, want 0 (prevented)", len(defHandler.events))
	}

	// Now test without prevention: default handler should receive the event.
	nonPreventer := newRecorder("non-preventer")
	defHandler2 := newRecorder("default2")

	disp2 := NewDispatcher()
	disp2.SetDefaultHandler(defHandler2)

	evt2 := Event{Type: EventKeyDown, Data: "enter"}
	disp2.DispatchKey(evt2, nonPreventer)

	if len(nonPreventer.events) != 1 {
		t.Errorf("non-preventer got %d events, want 1", len(nonPreventer.events))
	}
	if len(defHandler2.events) != 1 {
		t.Errorf("default handler got %d events, want 1 (not prevented)", len(defHandler2.events))
	}
}

func TestOnKeyHookCalledBeforeDispatch(t *testing.T) {
	t.Parallel()

	focused := newRecorder("focused")
	var hookCalls []Event

	disp := NewDispatcher()
	disp.OnKey(func(evt Event, ft Target) {
		hookCalls = append(hookCalls, evt)
		if ft != focused {
			t.Errorf("OnKey focused target = %v, want %v", ft, focused)
		}
	})

	evt := Event{Type: EventKeyDown, Data: "a"}
	disp.DispatchKey(evt, focused)

	if len(hookCalls) != 1 {
		t.Errorf("OnKey called %d times, want 1", len(hookCalls))
	}
	if hookCalls[0].Type != EventKeyDown {
		t.Errorf("OnKey event type = %q, want %q", hookCalls[0].Type, EventKeyDown)
	}

	// Focused target should have received the event AFTER the hook.
	if len(focused.events) != 1 {
		t.Errorf("focused target got %d events, want 1", len(focused.events))
	}
}

func TestDispatchKeyNilFocusedNoOp(t *testing.T) {
	t.Parallel()

	disp := NewDispatcher()
	defHandler := newRecorder("default")
	disp.SetDefaultHandler(defHandler)

	evt := Event{Type: EventKeyDown}
	disp.DispatchKey(evt, nil)

	if len(defHandler.events) != 0 {
		t.Errorf("default handler got %d events, want 0 (focused was nil)", len(defHandler.events))
	}
}

func TestDispatchClickNilHitNoOp(t *testing.T) {
	t.Parallel()

	parent := newRecorder("parent")
	disp := NewDispatcher()

	evt := Event{Type: EventClick}
	disp.DispatchClick(evt, nil)

	if len(parent.events) != 0 {
		t.Errorf("parent got %d events, want 0 (hit was nil)", len(parent.events))
	}
}

func TestDispatchScrollBubbles(t *testing.T) {
	t.Parallel()

	child := newRecorder("child")
	parent := newRecorder("parent")

	disp := NewDispatcher()
	disp.SetParent(child, parent)

	evt := Event{Type: EventScroll}
	disp.DispatchScroll(evt, child)

	if len(child.events) != 1 {
		t.Errorf("child got %d events, want 1", len(child.events))
	}
	if len(parent.events) != 1 {
		t.Errorf("parent got %d events, want 1", len(parent.events))
	}
}

func TestDispatchScrollStopPropagation(t *testing.T) {
	t.Parallel()

	child := newRecorder("child-stop")
	child.onEvent = func(evt Event) {
		child.stopped = true
	}
	parent := newRecorder("parent")

	disp := NewDispatcher()
	disp.SetParent(child, parent)

	evt := Event{Type: EventScroll}
	disp.DispatchScroll(evt, child)

	if len(parent.events) != 0 {
		t.Errorf("parent got %d events, want 0 (scroll propagation stopped)", len(parent.events))
	}
}
