package automation

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"ui_toolkit/log"
)

type StepDriver interface {
	Click(id string) error
	Type(id string, text string) error
	Focus(id string) error
	Blur() error
	SetState(id string, patch ComponentStatePatch) error
	GetState(id string) (ComponentState, bool)
}

type RuntimeInspector interface {
	HasText(ctx context.Context, needle string) (bool, error)
	HasComponent(id string) bool
}

type SettleWaiter interface {
	WaitUntilSettled(ctx context.Context, timeout time.Duration) error
}

type ExecutionError struct {
	Step    int
	Kind    string
	Cause   error
	RawStep Step
}

func (e *ExecutionError) Error() string {
	return fmt.Sprintf("step[%d] %s failed: %v", e.Step, e.Kind, e.Cause)
}

func (e *ExecutionError) Unwrap() error { return e.Cause }

type Executor struct {
	driver    StepDriver
	inspector RuntimeInspector
	waiter    SettleWaiter
	timeout   time.Duration
}

func NewExecutor(driver StepDriver, inspector RuntimeInspector, waiter SettleWaiter) *Executor {
	return &Executor{driver: driver, inspector: inspector, waiter: waiter, timeout: 2 * time.Second}
}

func (e *Executor) Execute(ctx context.Context, steps []Step) error {
	for i, step := range steps {
		log.Info("automation: step start", "step", i, "action", step.Action, "assert", step.Assert, "component_id", step.ComponentID)
		if step.Action != "" {
			if err := e.execAction(ctx, i, step); err != nil {
				log.Warn("automation: step failed", "step", i, "kind", "action", "error", err)
				return err
			}
			log.Info("automation: step ok", "step", i)
			continue
		}
		if err := e.execAssert(ctx, i, step); err != nil {
			log.Warn("automation: step failed", "step", i, "kind", "assert", "error", err)
			return err
		}
		log.Info("automation: step ok", "step", i)
	}
	return nil
}

func (e *Executor) execAction(ctx context.Context, i int, step Step) error {
	var err error
	settle := true
	switch step.Action {
	case ActionClick:
		err = e.driver.Click(step.ComponentID)
	case ActionTypeText:
		err = e.driver.Type(step.ComponentID, step.Text)
	case ActionTyping:
		current, ok := e.driver.GetState(step.ComponentID)
		if !ok {
			err = fmt.Errorf("component %s not found", step.ComponentID)
			break
		}
		err = e.driver.Type(step.ComponentID, appendStateText(current.Value, step.Text))
	case ActionFocus:
		err = e.driver.Focus(step.ComponentID)
	case ActionBlur:
		err = e.driver.Blur()
	case ActionSetState:
		err = e.driver.SetState(step.ComponentID, *step.Patch)
	case ActionDispatch:
		if step.Dispatch != nil {
			err = dispatchAction(e.driver, *step.Dispatch)
		}
	case ActionWait:
		settle = false
		err = e.wait(ctx, stepTimeout(step, e.timeout))
	}
	if err != nil {
		return &ExecutionError{Step: i, Kind: "action", Cause: err, RawStep: step}
	}
	if settle {
		if err := e.wait(ctx, stepTimeout(step, e.timeout)); err != nil {
			return &ExecutionError{Step: i, Kind: "settle", Cause: err, RawStep: step}
		}
	}
	return nil
}

func (e *Executor) execAssert(ctx context.Context, i int, step Step) error {
	switch step.Assert {
	case AssertTextContains:
		ok, err := e.inspector.HasText(ctx, fmt.Sprintf("%v", step.Value))
		if err != nil {
			return &ExecutionError{Step: i, Kind: "assert", Cause: err, RawStep: step}
		}
		if !ok {
			return &ExecutionError{Step: i, Kind: "assert", Cause: fmt.Errorf("text %q not found", step.Value), RawStep: step}
		}
	case AssertComponentExists:
		if !e.inspector.HasComponent(step.ComponentID) {
			return &ExecutionError{Step: i, Kind: "assert", Cause: fmt.Errorf("component %s not found", step.ComponentID), RawStep: step}
		}
	case AssertComponentValueEquals:
		state, ok := e.driver.GetState(step.ComponentID)
		if !ok {
			return &ExecutionError{Step: i, Kind: "assert", Cause: fmt.Errorf("component %s not found", step.ComponentID), RawStep: step}
		}
		if !reflect.DeepEqual(state.Value, step.Value) {
			return &ExecutionError{Step: i, Kind: "assert", Cause: fmt.Errorf("component %s value mismatch: got=%v want=%v", step.ComponentID, state.Value, step.Value), RawStep: step}
		}
	}
	return nil
}

func (e *Executor) wait(ctx context.Context, timeout time.Duration) error {
	if e.waiter == nil {
		return nil
	}
	return e.waiter.WaitUntilSettled(ctx, timeout)
}

func stepTimeout(step Step, fallback time.Duration) time.Duration {
	if step.TimeoutMS <= 0 {
		return fallback
	}
	return time.Duration(step.TimeoutMS) * time.Millisecond
}

func dispatchAction(driver StepDriver, action Action) error {
	switch action.Type {
	case ActionClick:
		return driver.Click(action.ComponentID)
	case ActionTypeText:
		return driver.Type(action.ComponentID, fmt.Sprintf("%v", action.Payload))
	case ActionTyping:
		state, ok := driver.GetState(action.ComponentID)
		if !ok {
			return fmt.Errorf("component %s not found", action.ComponentID)
		}
		return driver.Type(action.ComponentID, appendStateText(state.Value, fmt.Sprintf("%v", action.Payload)))
	case ActionFocus:
		return driver.Focus(action.ComponentID)
	case ActionBlur:
		return driver.Blur()
	case ActionSetState:
		patch, _ := action.Payload.(ComponentStatePatch)
		return driver.SetState(action.ComponentID, patch)
	default:
		return fmt.Errorf("unsupported dispatch action type %q", action.Type)
	}
}

func appendStateText(value any, suffix string) string {
	if value == nil {
		return suffix
	}
	return fmt.Sprintf("%v", value) + suffix
}
