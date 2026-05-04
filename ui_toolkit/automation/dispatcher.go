package automation

import "context"

// Dispatcher routes automation actions to the flux store.
type Dispatcher struct {
	dispatchFn func(Action)
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{}
}

func (d *Dispatcher) SetDispatchFn(fn func(Action)) {
	d.dispatchFn = fn
}

func (d *Dispatcher) Dispatch(_ context.Context, action Action) error {
	if d.dispatchFn == nil {
		return nil
	}
	d.dispatchFn(action)
	return nil
}
