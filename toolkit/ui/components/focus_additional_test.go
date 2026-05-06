package components

import (
	"testing"
)

func TestFocusManager_Clear(t *testing.T) {
	f := NewFocusManager()
	f.SetFocused(42)
	f.Clear()
	if f.Focused() != 0 {
		t.Fatalf("focused = %d, want 0", f.Focused())
	}
}

func TestFocusManager_RouteKeyNilDispatcher(t *testing.T) {
	f := NewFocusManager()
	f.SetFocused(42)
	handled := f.RouteKey(Event{Type: EventKeyPress, KeySym: 32}, nil)
	if handled {
		t.Fatal("expected false with nil dispatcher")
	}
}

func TestFocusManager_RouteKeyNoFocused(t *testing.T) {
	d := NewDispatcher()
	m := &mockComponent{handleReturn: true}
	n := NewNode("n", "div", m)
	n.Window = 10
	d.IndexTree(n)

	f := NewFocusManager()
	// No focused set (default 0)
	handled := f.RouteKey(Event{Type: EventKeyPress, KeySym: 32}, d)
	if handled {
		t.Fatal("expected false when no window focused")
	}
}

func TestFocusManager_RouteKeyDispatcherHandlesFalse(t *testing.T) {
	d := NewDispatcher()
	m := &mockComponent{handleReturn: false}
	n := NewNode("n", "div", m)
	n.Window = 10
	d.IndexTree(n)

	f := NewFocusManager()
	f.SetFocused(10)
	handled := f.RouteKey(Event{Type: EventKeyPress, KeySym: 32}, d)
	if handled {
		t.Fatal("expected false when dispatcher returns false")
	}
}
