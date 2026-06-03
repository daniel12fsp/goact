package core

import (
	"testing"
)

func TestLifecycleStateString(t *testing.T) {
	t.Parallel()
	tests := []struct {
		state LifecycleState
		want  string
	}{
		{LifecycleNotStarted, "not-started"},
		{LifecycleInitializing, "initializing"},
		{LifecycleRunning, "running"},
		{LifecycleClosing, "closing"},
		{LifecycleExited, "exited"},
		{LifecycleFailed, "failed"},
		{LifecycleState(99), "unknown"},
	}
	for _, tt := range tests {
		got := tt.state.String()
		if got != tt.want {
			t.Errorf("LifecycleState(%d).String() = %q, want %q", tt.state, got, tt.want)
		}
	}
}

func TestLifecycleEventString(t *testing.T) {
	t.Parallel()
	tests := []struct {
		event LifecycleEvent
		want  string
	}{
		{LifecycleStartRequested, "start-requested"},
		{LifecycleInitSucceeded, "init-succeeded"},
		{LifecycleInitFailed, "init-failed"},
		{LifecycleCloseRequested, "close-requested"},
		{LifecycleFatalError, "fatal-error"},
		{LifecycleCleanupSucceeded, "cleanup-succeeded"},
		{LifecycleCleanupFailed, "cleanup-failed"},
		{LifecycleEvent(99), "unknown"},
	}
	for _, tt := range tests {
		got := tt.event.String()
		if got != tt.want {
			t.Errorf("LifecycleEvent(%d).String() = %q, want %q", tt.event, got, tt.want)
		}
	}
}

func TestLifecycleStateMachineInitialState(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()
	if sm.State() != LifecycleNotStarted {
		t.Errorf("initial state = %v, want %v", sm.State(), LifecycleNotStarted)
	}
}

func TestLifecycleStateMachineStartRequested(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()
	state, err := sm.Transition(LifecycleStartRequested)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state != LifecycleInitializing {
		t.Errorf("state after StartRequested = %v, want %v", state, LifecycleInitializing)
	}
}

func TestLifecycleStateMachineInitSucceeded(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()
	_, _ = sm.Transition(LifecycleStartRequested) // -> Initializing
	state, err := sm.Transition(LifecycleInitSucceeded)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state != LifecycleRunning {
		t.Errorf("state after InitSucceeded = %v, want %v", state, LifecycleRunning)
	}
}

func TestLifecycleStateMachineInitFailed(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()
	_, _ = sm.Transition(LifecycleStartRequested) // -> Initializing
	state, err := sm.Transition(LifecycleInitFailed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state != LifecycleFailed {
		t.Errorf("state after InitFailed = %v, want %v", state, LifecycleFailed)
	}
}

func TestLifecycleStateMachineCloseRequested(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()
	_, _ = sm.Transition(LifecycleStartRequested)
	_, _ = sm.Transition(LifecycleInitSucceeded) // -> Running
	state, err := sm.Transition(LifecycleCloseRequested)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state != LifecycleClosing {
		t.Errorf("state after CloseRequested = %v, want %v", state, LifecycleClosing)
	}
}

func TestLifecycleStateMachineFatalError(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()
	_, _ = sm.Transition(LifecycleStartRequested)
	_, _ = sm.Transition(LifecycleInitSucceeded) // -> Running
	state, err := sm.Transition(LifecycleFatalError)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state != LifecycleClosing {
		t.Errorf("state after FatalError = %v, want %v", state, LifecycleClosing)
	}
}

func TestLifecycleStateMachineCleanupSucceeded(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()
	_, _ = sm.Transition(LifecycleStartRequested)
	_, _ = sm.Transition(LifecycleInitSucceeded)
	_, _ = sm.Transition(LifecycleCloseRequested) // -> Closing
	state, err := sm.Transition(LifecycleCleanupSucceeded)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state != LifecycleExited {
		t.Errorf("state after CleanupSucceeded = %v, want %v", state, LifecycleExited)
	}
}

func TestLifecycleStateMachineCleanupFailed(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()
	_, _ = sm.Transition(LifecycleStartRequested)
	_, _ = sm.Transition(LifecycleInitSucceeded)
	_, _ = sm.Transition(LifecycleCloseRequested) // -> Closing
	state, err := sm.Transition(LifecycleCleanupFailed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state != LifecycleFailed {
		t.Errorf("state after CleanupFailed = %v, want %v", state, LifecycleFailed)
	}
}

func TestLifecycleStateMachineInvalidTransition(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()
	// Can't go from NotStarted directly to Running.
	state, err := sm.Transition(LifecycleInitSucceeded)
	if err == nil {
		t.Fatal("expected error for invalid transition")
	}
	if state != LifecycleNotStarted {
		t.Errorf("state should remain NotStarted, got %v", state)
	}
}

func TestLifecycleStateMachineFullHappyPath(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()

	state, _ := sm.Transition(LifecycleStartRequested)
	if state != LifecycleInitializing {
		t.Fatalf("want Initializing, got %v", state)
	}

	state, _ = sm.Transition(LifecycleInitSucceeded)
	if state != LifecycleRunning {
		t.Fatalf("want Running, got %v", state)
	}

	state, _ = sm.Transition(LifecycleCloseRequested)
	if state != LifecycleClosing {
		t.Fatalf("want Closing, got %v", state)
	}

	state, _ = sm.Transition(LifecycleCleanupSucceeded)
	if state != LifecycleExited {
		t.Fatalf("want Exited, got %v", state)
	}
}

func TestLifecycleStateMachineFullFailurePath(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()

	_, _ = sm.Transition(LifecycleStartRequested)
	state, _ := sm.Transition(LifecycleInitFailed)
	if state != LifecycleFailed {
		t.Fatalf("want Failed, got %v", state)
	}
}

func TestCloseSourceString(t *testing.T) {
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
		{CloseSource(99), "unknown"},
	}
	for _, tt := range tests {
		got := tt.source.String()
		if got != tt.want {
			t.Errorf("CloseSource(%d).String() = %q, want %q", tt.source, got, tt.want)
		}
	}
}

func TestNormalizeCloseSource(t *testing.T) {
	t.Parallel()
	sources := []CloseSource{CloseSourceWindow, CloseSourceKey, CloseSourceSignal, CloseSourceApp, CloseSourceSnapshot}
	for _, src := range sources {
		event := NormalizeCloseSource(src)
		if event != LifecycleCloseRequested {
			t.Errorf("NormalizeCloseSource(%v) = %v, want %v", src, event, LifecycleCloseRequested)
		}
	}
}

func TestLifecycleStateMachineCannotTransitionFromExited(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()
	_, _ = sm.Transition(LifecycleStartRequested)
	_, _ = sm.Transition(LifecycleInitSucceeded)
	_, _ = sm.Transition(LifecycleCloseRequested)
	_, _ = sm.Transition(LifecycleCleanupSucceeded) // -> Exited

	// Exited -> anything is invalid
	_, err := sm.Transition(LifecycleStartRequested)
	if err == nil {
		t.Error("expected error transitioning from Exited")
	}
}

func TestLifecycleStateMachineCannotTransitionFromFailed(t *testing.T) {
	t.Parallel()
	sm := NewLifecycleStateMachine()
	_, _ = sm.Transition(LifecycleStartRequested)
	_, _ = sm.Transition(LifecycleInitFailed) // -> Failed

	_, err := sm.Transition(LifecycleStartRequested)
	if err == nil {
		t.Error("expected error transitioning from Failed")
	}
}
