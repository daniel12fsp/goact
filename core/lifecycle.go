package core

import "fmt"

// LifecycleState represents the current phase of runtime execution.
type LifecycleState int

const (
	// LifecycleNotStarted indicates the runtime has not been launched.
	LifecycleNotStarted LifecycleState = iota

	// LifecycleInitializing indicates the runtime is initialising dependencies.
	LifecycleInitializing

	// LifecycleRunning indicates the runtime is polling events and processing frames.
	LifecycleRunning

	// LifecycleClosing indicates the runtime is releasing platform resources.
	LifecycleClosing

	// LifecycleExited indicates the runtime completed normally.
	LifecycleExited

	// LifecycleFailed indicates the runtime encountered a fatal error.
	LifecycleFailed
)

// String returns a human-readable name for the lifecycle state.
func (s LifecycleState) String() string {
	switch s {
	case LifecycleNotStarted:
		return "not-started"
	case LifecycleInitializing:
		return "initializing"
	case LifecycleRunning:
		return "running"
	case LifecycleClosing:
		return "closing"
	case LifecycleExited:
		return "exited"
	case LifecycleFailed:
		return "failed"
	default:
		return lifecycleUnknownStr
	}
}

const lifecycleUnknownStr = "unknown"

// LifecycleEvent categorises events that drive lifecycle state transitions.
type LifecycleEvent int

const (
	// LifecycleStartRequested begins runtime launch.
	LifecycleStartRequested LifecycleEvent = iota

	// LifecycleInitSucceeded indicates all dependencies initialised.
	LifecycleInitSucceeded

	// LifecycleInitFailed indicates startup failed.
	LifecycleInitFailed

	// LifecycleCloseRequested signals a normalised shutdown.
	LifecycleCloseRequested

	// LifecycleFatalError signals a runtime error that requires shutdown.
	LifecycleFatalError

	// LifecycleCleanupSucceeded indicates resources released cleanly.
	LifecycleCleanupSucceeded

	// LifecycleCleanupFailed indicates resource release failed.
	LifecycleCleanupFailed
)

// String returns a human-readable name for the lifecycle event.
func (e LifecycleEvent) String() string {
	switch e {
	case LifecycleStartRequested:
		return "start-requested"
	case LifecycleInitSucceeded:
		return "init-succeeded"
	case LifecycleInitFailed:
		return "init-failed"
	case LifecycleCloseRequested:
		return "close-requested"
	case LifecycleFatalError:
		return "fatal-error"
	case LifecycleCleanupSucceeded:
		return "cleanup-succeeded"
	case LifecycleCleanupFailed:
		return "cleanup-failed"
	default:
		return lifecycleUnknownStr
	}
}

// LifecycleTransition defines a state machine transition.
type LifecycleTransition struct {
	From  LifecycleState
	Event LifecycleEvent
	To    LifecycleState
	// Guard is an optional function that must return true for the transition
	// to be valid.
	Guard func() bool
}

// Lifecycle transitions table.
var lifecycleTransitions = []LifecycleTransition{
	{From: LifecycleNotStarted, Event: LifecycleStartRequested, To: LifecycleInitializing},
	{From: LifecycleInitializing, Event: LifecycleInitSucceeded, To: LifecycleRunning},
	{From: LifecycleInitializing, Event: LifecycleInitFailed, To: LifecycleFailed},
	{From: LifecycleRunning, Event: LifecycleCloseRequested, To: LifecycleClosing},
	{From: LifecycleRunning, Event: LifecycleFatalError, To: LifecycleClosing},
	{From: LifecycleClosing, Event: LifecycleCleanupSucceeded, To: LifecycleExited},
	{From: LifecycleClosing, Event: LifecycleCleanupFailed, To: LifecycleFailed},
}

// LifecycleStateMachine manages the lifecycle of a runtime execution.
type LifecycleStateMachine struct {
	state LifecycleState
}

// NewLifecycleStateMachine creates a machine in the NotStarted state.
func NewLifecycleStateMachine() *LifecycleStateMachine {
	return &LifecycleStateMachine{state: LifecycleNotStarted}
}

// State returns the current lifecycle state.
func (m *LifecycleStateMachine) State() LifecycleState {
	return m.state
}

// Transition applies an event to the state machine.
// Returns the new state. An invalid transition leaves the state unchanged
// and returns the current state with an error.
func (m *LifecycleStateMachine) Transition(event LifecycleEvent) (LifecycleState, error) {
	for _, t := range lifecycleTransitions {
		if t.From == m.state && t.Event == event {
			if t.Guard != nil && !t.Guard() {
				return m.state, ErrInvalidTransition(
					fmt.Sprintf("guard rejected transition %v -> %v via %v", m.state, t.To, event),
				)
			}
			m.state = t.To
			return m.state, nil
		}
	}
	return m.state, ErrInvalidTransition(
		fmt.Sprintf("invalid transition from %v via %v", m.state, event),
	)
}

// CloseSource describes how a runtime shutdown was initiated.
// All sources normalise to a single LifecycleCloseRequested event.
type CloseSource int

const (
	// CloseSourceWindow indicates the window close icon or Alt+F4 was used.
	CloseSourceWindow CloseSource = iota

	// CloseSourceKey indicates a keyboard shortcut (e.g. Esc) triggered close.
	CloseSourceKey

	// CloseSourceSignal indicates an operating system signal (e.g. Ctrl+C).
	CloseSourceSignal

	// CloseSourceApp indicates the app called RequestClose.
	CloseSourceApp

	// CloseSourceSnapshot indicates headless snapshot completion.
	CloseSourceSnapshot
)

// String returns a human-readable name for the close source.
func (s CloseSource) String() string {
	switch s {
	case CloseSourceWindow:
		return "window"
	case CloseSourceKey:
		return "key"
	case CloseSourceSignal:
		return "signal"
	case CloseSourceApp:
		return "app"
	case CloseSourceSnapshot:
		return "snapshot"
	default:
		return lifecycleUnknownStr
	}
}

// NormalizeCloseSource converts a CloseSource into a LifecycleCloseRequested
// event. All close sources enter the same runtime shutdown path.
func NormalizeCloseSource(source CloseSource) LifecycleEvent {
	return LifecycleCloseRequested
}
