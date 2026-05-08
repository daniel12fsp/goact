package automation

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"toolkit/log"
)

// StepDriver is the subset of Driver used to execute individual steps.
type StepDriver interface {
	Click(id string) error
	Type(id string, text string) error
	Focus(id string) error
	Blur() error
	HandleKey(keySym uint32) error
	SetState(id string, patch ComponentStatePatch) error
	GetState(id string) (ComponentState, bool)
	GetFocused() string
}

// RuntimeInspector inspects the running UI for assertion evaluation.
type RuntimeInspector interface {
	HasText(ctx context.Context, needle string) (bool, error)
	HasComponent(id string) bool
}

// SettleWaiter blocks until the UI has settled after a state change.
type SettleWaiter interface {
	WaitUntilSettled(ctx context.Context, timeout time.Duration) error
}

// ExecutionError captures the context of a failed execution step.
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

// Executor runs automation steps against a Driver and Inspector.
type Executor struct {
	driver    StepDriver
	inspector RuntimeInspector
	waiter    SettleWaiter
	timeout   time.Duration
}

// NewExecutor creates an Executor with default settings.
func NewExecutor(driver StepDriver, inspector RuntimeInspector, waiter SettleWaiter) *Executor {
	return &Executor{driver: driver, inspector: inspector, waiter: waiter, timeout: 2 * time.Second}
}

// Execute runs each step sequentially, stopping on first error.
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
	settle, err := e.runAction(ctx, step)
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

func (e *Executor) runAction(ctx context.Context, step Step) (settle bool, err error) {
	settle = true
	switch step.Action {
	case ActionClick:
		err = e.driver.Click(step.ComponentID)
	case ActionTypeText:
		err = e.driver.Type(step.ComponentID, step.Text)
	case ActionTyping:
		err = e.typingAction(step)
	case ActionFocus:
		err = e.driver.Focus(step.ComponentID)
	case ActionBlur:
		err = e.driver.Blur()
	case ActionSetState:
		err = e.driver.SetState(step.ComponentID, *step.Patch)
	case ActionKeyPress:
		err = e.execKeyPress(step)
	case ActionDispatch:
		err = e.dispatchStepAction(step)
	case ActionWait:
		settle = false
		err = e.wait(ctx, stepTimeout(step, e.timeout))
	}
	return
}

// execKeyPress extracts a keySym from the step and dispatches it.
func (e *Executor) execKeyPress(step Step) error {
	keySym, ok := step.Value.(uint32)
	if !ok {
		return fmt.Errorf("keyPress requires a uint32 value for keySym")
	}
	return e.driver.HandleKey(keySym)
}

// typingAction appends text to a component's current value.
func (e *Executor) typingAction(step Step) error {
	current, ok := e.driver.GetState(step.ComponentID)
	if !ok {
		return fmt.Errorf("component %s not found", step.ComponentID)
	}
	return e.driver.Type(step.ComponentID, appendStateText(current.Value, step.Text))
}

// dispatchStepAction executes a dispatch action using the step's embedded Action.
func (e *Executor) dispatchStepAction(step Step) error {
	if step.Dispatch == nil {
		return nil
	}
	return dispatchAction(e.driver, *step.Dispatch)
}

type assertExecFn func(e *Executor, ctx context.Context, i int, step Step) error

var assertExecutors = map[AssertType]assertExecFn{
	AssertTextContains: func(e *Executor, ctx context.Context, i int, step Step) error {
		ok, err := e.inspector.HasText(ctx, fmt.Sprintf("%v", step.Value))
		if err != nil {
			return &ExecutionError{Step: i, Kind: "assert", Cause: err, RawStep: step}
		}
		if !ok {
			return &ExecutionError{Step: i, Kind: "assert", Cause: fmt.Errorf("text %q not found", step.Value), RawStep: step}
		}
		return nil
	},
	AssertComponentExists: func(e *Executor, _ context.Context, i int, step Step) error {
		if !e.inspector.HasComponent(step.ComponentID) {
			return &ExecutionError{Step: i, Kind: "assert", Cause: fmt.Errorf("component %s not found", step.ComponentID), RawStep: step}
		}
		return nil
	},
	AssertComponentValueEquals: func(e *Executor, _ context.Context, i int, step Step) error {
		state, ok := e.driver.GetState(step.ComponentID)
		if !ok {
			return &ExecutionError{Step: i, Kind: "assert", Cause: fmt.Errorf("component %s not found", step.ComponentID), RawStep: step}
		}
		if !reflect.DeepEqual(state.Value, step.Value) {
			return &ExecutionError{Step: i, Kind: "assert", Cause: fmt.Errorf("component %s value mismatch: got=%v want=%v", step.ComponentID, state.Value, step.Value), RawStep: step}
		}
		return nil
	},
	AssertFocusedEquals: func(e *Executor, _ context.Context, i int, step Step) error {
		focused := e.driver.GetFocused()
		if focused != step.ComponentID {
			return &ExecutionError{Step: i, Kind: "assert", Cause: fmt.Errorf("focused mismatch: got=%q want=%q", focused, step.ComponentID), RawStep: step}
		}
		return nil
	},
}

func (e *Executor) execAssert(ctx context.Context, i int, step Step) error {
	exec, ok := assertExecutors[step.Assert]
	if !ok {
		return &ExecutionError{Step: i, Kind: "assert", Cause: fmt.Errorf("unsupported assert %q", step.Assert), RawStep: step}
	}
	return exec(e, ctx, i, step)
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

// dispatchAction executes a generic Action against the driver.
func dispatchAction(driver StepDriver, action Action) error {
	switch action.Type {
	case ActionClick:
		return driver.Click(action.ComponentID)
	case ActionTypeText:
		return driver.Type(action.ComponentID, fmt.Sprintf("%v", action.Payload))
	case ActionTyping:
		return dispatchTyping(driver, action)
	case ActionFocus:
		return driver.Focus(action.ComponentID)
	case ActionBlur:
		return driver.Blur()
	case ActionKeyPress:
		return dispatchKeyPress(driver, action)
	case ActionSetState:
		patch, ok := action.Payload.(ComponentStatePatch)
		if !ok {
			return fmt.Errorf("invalid payload type for ActionSetState")
		}
		return driver.SetState(action.ComponentID, patch)
	default:
		return fmt.Errorf("unsupported dispatch action type %q", action.Type)
	}
}

func dispatchTyping(driver StepDriver, action Action) error {
	state, ok := driver.GetState(action.ComponentID)
	if !ok {
		return fmt.Errorf("component %s not found", action.ComponentID)
	}
	return driver.Type(action.ComponentID, appendStateText(state.Value, fmt.Sprintf("%v", action.Payload)))
}

func dispatchKeyPress(driver StepDriver, action Action) error {
	keySym, ok := action.Payload.(uint32)
	if !ok {
		return fmt.Errorf("keyPress requires a uint32 payload for keySym")
	}
	return driver.HandleKey(keySym)
}

func appendStateText(value any, suffix string) string {
	if value == nil {
		return suffix
	}
	return fmt.Sprintf("%v", value) + suffix
}
