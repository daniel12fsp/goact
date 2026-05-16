package dsl

import "testing"

func TestKeyEvent_StopPropagation(t *testing.T) {
	e := &KeyEvent{KeySym: KeySymEnter}
	if e.PropagationStopped() {
		t.Error("expected propagation not stopped initially")
	}
	e.StopPropagation()
	if !e.PropagationStopped() {
		t.Error("expected propagation stopped after StopPropagation")
	}
}

func TestKeyEvent_PropagationStopped_Default(t *testing.T) {
	e := &KeyEvent{KeySym: KeySymEscape}
	if e.PropagationStopped() {
		t.Error("default should be false")
	}
}
