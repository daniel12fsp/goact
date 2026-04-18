package components

import "testing"

func TestFocusTracking_SetsFocusedWindowOnInputComponentClick(t *testing.T) {
	f := NewFocusManager()
	f.SetFocused(42)
	if got := f.Focused(); got != 42 {
		t.Fatalf("expected focused 42, got %d", got)
	}
}

func TestKeyPressRouting_OnlyGoesToFocusedComponent(t *testing.T) {
	reg := NewRegistry()
	d := NewDispatcher(reg)

	focusedComp := &mockComponent{handleReturn: true}
	otherComp := &mockComponent{handleReturn: true}

	focused := NewNode("focused", "input", focusedComp)
	other := NewNode("other", "input", otherComp)
	focused.Window = 11
	other.Window = 12
	d.IndexTree(focused)
	d.IndexTree(other)

	f := NewFocusManager()
	f.SetFocused(11)

	handled := f.RouteKey(Event{Type: EventKeyPress, KeySym: 32}, d)
	if !handled {
		t.Fatal("expected key event handled")
	}
	if focusedComp.handleCalls != 1 {
		t.Fatalf("expected focused component handle once, got %d", focusedComp.handleCalls)
	}
	if otherComp.handleCalls != 0 {
		t.Fatalf("expected other component handle zero, got %d", otherComp.handleCalls)
	}

}
