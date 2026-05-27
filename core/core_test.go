package core

import (
	"testing"
	"time"
)

// mockTarget is a bare-minimum Target for tests.
type mockTarget struct{}

func (mockTarget) HandleEvent(Event) {}

func TestEventDefaultPrevented(t *testing.T) {
	t.Parallel()
	e := &Event{Type: EventClick, Target: mockTarget{}}
	if e.DefaultPrevented() {
		t.Error("expected DefaultPrevented() == false on zero event")
	}
	e.PreventDefault()
	if !e.DefaultPrevented() {
		t.Error("expected DefaultPrevented() == true after PreventDefault()")
	}
}

func TestEventPropagationStopped(t *testing.T) {
	t.Parallel()
	e := &Event{Type: EventClick, Target: mockTarget{}}
	if e.PropagationStopped() {
		t.Error("expected PropagationStopped() == false on zero event")
	}
	e.StopPropagation()
	if !e.PropagationStopped() {
		t.Error("expected PropagationStopped() == true after StopPropagation()")
	}
}

func TestEventFlagsIndependent(t *testing.T) {
	t.Parallel()
	e := &Event{Type: EventClick, Target: mockTarget{}}
	e.PreventDefault()
	if e.PropagationStopped() {
		t.Error("PreventDefault should not set PropagationStopped")
	}
	e.StopPropagation()
	if !e.DefaultPrevented() || !e.PropagationStopped() {
		t.Error("both flags should be set after both calls")
	}
}

func TestCapabilityZeroValues(t *testing.T) {
	t.Parallel()
	var c Capabilities
	if c.HardwareAccelerated {
		t.Error("expected HardwareAccelerated zero value to be false")
	}
	if c.HighDPI {
		t.Error("expected HighDPI zero value to be false")
	}
	if c.Touch {
		t.Error("expected Touch zero value to be false")
	}
	if c.Pointer {
		t.Error("expected Pointer zero value to be false")
	}
	if c.Keyboard {
		t.Error("expected Keyboard zero value to be false")
	}
	if c.Clipboard {
		t.Error("expected Clipboard zero value to be false")
	}
	if c.Accessibility {
		t.Error("expected Accessibility zero value to be false")
	}
}

func TestFrameBudgetConstant(t *testing.T) {
	t.Parallel()
	if FrameBudget > 17*time.Millisecond {
		t.Errorf("FrameBudget (%v) exceeds 17ms, want ~16.67ms", FrameBudget)
	}
	if FrameBudget < 16*time.Millisecond {
		t.Errorf("FrameBudget (%v) below 16ms, want ~16.67ms", FrameBudget)
	}
}

func TestFrameInfoOverBudget(t *testing.T) {
	t.Parallel()
	f := FrameInfo{Total: FrameBudget + time.Millisecond}
	if !f.OverBudget() {
		t.Error("expected OverBudget() == true when Total > FrameBudget")
	}
	f.Total = FrameBudget - time.Millisecond
	if f.OverBudget() {
		t.Error("expected OverBudget() == false when Total < FrameBudget")
	}
}
