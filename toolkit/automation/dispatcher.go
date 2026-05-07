// Package automation provides a test/automation execution engine for UI components.
// It supports loading step files, validating and executing action/assert steps,
// and dispatching actions through the flux store.
package automation

import "context"

// Dispatcher routes automation actions to the flux store.
type Dispatcher struct {
	dispatchFn func(Action)
}

// NewDispatcher creates a new Dispatcher.
func NewDispatcher() *Dispatcher {
	return &Dispatcher{}
}

// SetDispatchFn sets the callback invoked for each dispatched action.
func (d *Dispatcher) SetDispatchFn(fn func(Action)) {
	d.dispatchFn = fn
}

// Dispatch sends the action through the registered dispatch function.
// If no function is set, it is a no-op.
func (d *Dispatcher) Dispatch(_ context.Context, action Action) error {
	if d.dispatchFn == nil {
		return nil
	}
	d.dispatchFn(action)
	return nil
}
