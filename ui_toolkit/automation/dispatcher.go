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
	RenderFn func(context.Context) error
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
			if err := comp.SetState(ctx, patch); err != nil {
				return err
			}
		}
	case ActionFocus:
		f := true
		if err := comp.SetState(ctx, components.ComponentStatePatch{Focused: &f}); err != nil {
			return err
		}
		d.runtime.StateHub.SetFocused(action.ComponentID)
	case ActionBlur:
		f := false
		if err := comp.SetState(ctx, components.ComponentStatePatch{Focused: &f}); err != nil {
			return err
		}
		d.runtime.StateHub.ClearFocused()
	case ActionClick, ActionTypeText:
		return nil
	}

	if d.runtime.RenderFn != nil {
		return d.runtime.RenderFn(ctx)
	}
	return nil
}
