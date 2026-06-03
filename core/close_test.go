package core

import (
	"testing"
)

// ---------------------------------------------------------------------------
// Close source normalization tests
// ---------------------------------------------------------------------------

func TestCloseSourceNormalizationAllSources(t *testing.T) {
	t.Parallel()
	sources := []CloseSource{
		CloseSourceWindow,
		CloseSourceKey,
		CloseSourceSignal,
		CloseSourceApp,
		CloseSourceSnapshot,
	}
	for _, src := range sources {
		event := NormalizeCloseSource(src)
		if event != LifecycleCloseRequested {
			t.Errorf("NormalizeCloseSource(%v) = %v, want %v", src, event, LifecycleCloseRequested)
		}
	}
}

func TestCloseSourceStringAll(t *testing.T) {
	t.Parallel()
	tests := []struct {
		source CloseSource
		want   string
	}{
		{CloseSourceWindow, "window"},
		{CloseSourceKey, "key"},
		{CloseSourceSignal, "signal"},
		{CloseSourceApp, "app"},
		{CloseSourceSnapshot, "snapshot"},
	}
	for _, tt := range tests {
		got := tt.source.String()
		if got != tt.want {
			t.Errorf("CloseSource(%d).String() = %q, want %q", tt.source, got, tt.want)
		}
	}
}

// ---------------------------------------------------------------------------
// FrameLoop close lifecycle tests
// ---------------------------------------------------------------------------

func TestFrameLoopCloseBeforeRun(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	// Close before first tick.
	fl.RequestClose()
	fl.Tick(fc.Now())

	if !fl.stopped {
		t.Error("expected stopped after close before run")
	}
}

func TestFrameLoopNormalizeCloseViaRequestClose(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	// Run a work frame.
	rt.MarkDirty()
	fl.Tick(fc.Now())

	// Request close should stop the loop on the next tick.
	fl.RequestClose()
	fl.Tick(fc.Now())

	if !fl.stopped {
		t.Error("expected stopped after RequestClose tick")
	}
}

// ---------------------------------------------------------------------------
// Close via lifecycle transitions
// ---------------------------------------------------------------------------

func TestLifecycleCloseRequestedTransitions(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()

	// Go through happy path to Running.
	_, _ = sm.Transition(LifecycleStartRequested) // -> Initializing
	_, _ = sm.Transition(LifecycleInitSucceeded)  // -> Running

	// CloseRequested -> Closing.
	state, err := sm.Transition(LifecycleCloseRequested)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state != LifecycleClosing {
		t.Errorf("state = %v, want %v", state, LifecycleClosing)
	}

	// Cleanup -> Exited.
	state, err = sm.Transition(LifecycleCleanupSucceeded)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state != LifecycleExited {
		t.Errorf("state = %v, want %v", state, LifecycleExited)
	}
}

func TestLifecycleFatalErrorAlsoTransitionsToClosing(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()
	_, _ = sm.Transition(LifecycleStartRequested)
	_, _ = sm.Transition(LifecycleInitSucceeded) // -> Running

	state, err := sm.Transition(LifecycleFatalError)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state != LifecycleClosing {
		t.Errorf("state = %v, want %v", state, LifecycleClosing)
	}
}

func TestLifecycleCloseRequestedNotStarted(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()

	// CloseRequested from NotStarted is invalid.
	_, err := sm.Transition(LifecycleCloseRequested)
	if err == nil {
		t.Error("expected error for CloseRequested from NotStarted")
	}
}
