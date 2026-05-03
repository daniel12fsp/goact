package automation

import (
	"context"
	"fmt"
	"sync"
)

type Dispatcher struct {
	runtime    *FrameworkRuntimeRef
	dispatchFn func(Action)
}

type FrameworkRuntimeRef struct {
	StateHub *StateHub
	Mu       *sync.RWMutex
	RenderFn func(context.Context) error
}

func NewDispatcher(rt *FrameworkRuntimeRef) *Dispatcher {
	return &Dispatcher{runtime: rt}
}

func (d *Dispatcher) SetDispatchFn(fn func(Action)) {
	d.dispatchFn = fn
}

func (d *Dispatcher) Dispatch(_ context.Context, action Action) error {
	if d.dispatchFn == nil {
		return fmt.Errorf("flux dispatch function is not configured")
	}
	d.dispatchFn(action)
	return nil
}
