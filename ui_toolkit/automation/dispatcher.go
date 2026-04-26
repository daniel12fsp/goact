package automation

import (
	"context"
	"fmt"
	"sync"

	"ui_toolkit/ui/components"
)

type Dispatcher struct {
	runtime *FrameworkRuntimeRef
}

type FrameworkRuntimeRef struct {
	StateHub *StateHub
	Mu       *sync.RWMutex
}

func NewDispatcher(rt *FrameworkRuntimeRef) *Dispatcher {
	return &Dispatcher{runtime: rt}
}

func (d *Dispatcher) Dispatch(ctx context.Context, action Action) error {
	d.runtime.Mu.Lock()
	defer d.runtime.Mu.Unlock()

	comp, ok := d.runtime.StateHub.Get(action.ComponentID)
	if !ok {
		return fmt.Errorf("component %s not found", action.ComponentID)
	}

	switch action.Type {
	case ActionSetState:
		if patch, ok := action.Payload.(components.ComponentStatePatch); ok {
			return comp.SetState(ctx, patch)
		}
	case ActionFocus:
		f := true
		comp.SetState(ctx, components.ComponentStatePatch{Focused: &f})
		d.runtime.StateHub.SetFocused(action.ComponentID)
	case ActionBlur:
		f := false
		comp.SetState(ctx, components.ComponentStatePatch{Focused: &f})
		d.runtime.StateHub.ClearFocused()
	}

	return nil
}
