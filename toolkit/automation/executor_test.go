package automation

import (
	"context"
	"errors"
	"testing"
	"time"
)

type testDriver struct {
	state map[string]ComponentState
	callN int
}

func (d *testDriver) Click(id string) error { d.callN++; return nil }
func (d *testDriver) Type(id string, text string) error {
	d.callN++
	s := d.state[id]
	s.Value = text
	d.state[id] = s
	return nil
}
func (d *testDriver) Focus(id string) error         { d.callN++; return nil }
func (d *testDriver) Blur() error                   { d.callN++; return nil }
func (d *testDriver) HandleKey(keySym uint32) error { d.callN++; return nil }
func (d *testDriver) SetState(id string, patch ComponentStatePatch) error {
	d.callN++
	s := d.state[id]
	if patch.Value != nil {
		s.Value = patch.Value
	}
	d.state[id] = s
	return nil
}
func (d *testDriver) GetState(id string) (ComponentState, bool) { s, ok := d.state[id]; return s, ok }
func (d *testDriver) GetFocused() string                        { return "" }

type testInspector struct{}

func (testInspector) HasText(_ context.Context, needle string) (bool, error) {
	return needle == "hi", nil
}
func (testInspector) HasComponent(id string) bool { return id == "demo-input" }

type testWaiter struct{ calls int }

func (w *testWaiter) WaitUntilSettled(_ context.Context, _ time.Duration) error {
	w.calls++
	return nil
}

func TestExecutor_ExecutesAndSettles(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{"demo-input": {ID: "demo-input"}}}
	w := &testWaiter{}
	e := NewExecutor(d, testInspector{}, w)
	steps := []Step{
		{Action: ActionFocus, ComponentID: "demo-input"},
		{Action: ActionTyping, ComponentID: "demo-input", Text: "h"},
		{Action: ActionTyping, ComponentID: "demo-input", Text: "i"},
		{Assert: AssertComponentValueEquals, ComponentID: "demo-input", Value: "hi"},
	}
	if err := e.Execute(context.Background(), steps); err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	if w.calls != 3 {
		t.Fatalf("expected settle calls=3, got %d", w.calls)
	}
}

func TestExecutor_ErrorHasContext(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	e := NewExecutor(d, testInspector{}, &testWaiter{})
	err := e.Execute(context.Background(), []Step{{Assert: AssertComponentExists, ComponentID: "missing"}})
	var execErr *ExecutionError
	if !errors.As(err, &execErr) {
		t.Fatalf("expected ExecutionError, got %v", err)
	}
	if execErr.Step != 0 || execErr.Kind != "assert" {
		t.Fatalf("bad execution error context: %+v", execErr)
	}
}

func TestExecutionError_Unwrap(t *testing.T) {
	cause := errors.New("root cause")
	ee := &ExecutionError{Step: 0, Kind: "action", Cause: cause}
	if !errors.Is(ee, cause) {
		t.Error("Unwrap should return Cause")
	}
}

// --- dispatchAction ---

func TestDispatchAction_Click(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	err := dispatchAction(d, Action{Type: ActionClick, ComponentID: "btn"})
	if err != nil {
		t.Fatal(err)
	}
	if d.callN != 1 {
		t.Errorf("callN=%d, want 1", d.callN)
	}
}

func TestDispatchAction_TypeText(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{"inp": {ID: "inp"}}}
	err := dispatchAction(d, Action{Type: ActionTypeText, ComponentID: "inp", Payload: "hello"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDispatchAction_Typing(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{"inp": {ID: "inp", Value: "a"}}}
	err := dispatchAction(d, Action{Type: ActionTyping, ComponentID: "inp", Payload: "bc"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDispatchAction_Typing_NotFound(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	err := dispatchAction(d, Action{Type: ActionTyping, ComponentID: "inp", Payload: "x"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDispatchAction_Focus(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	err := dispatchAction(d, Action{Type: ActionFocus, ComponentID: "inp"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDispatchAction_Blur(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	err := dispatchAction(d, Action{Type: ActionBlur})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDispatchAction_KeyPress(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	err := dispatchAction(d, Action{Type: ActionKeyPress, Payload: uint32(42)})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDispatchAction_KeyPress_InvalidPayload(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	err := dispatchAction(d, Action{Type: ActionKeyPress, Payload: "not-uint32"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDispatchAction_SetState(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{"inp": {ID: "inp"}}}
	patch := ComponentStatePatch{Value: "new-val"}
	err := dispatchAction(d, Action{Type: ActionSetState, ComponentID: "inp", Payload: patch})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDispatchAction_SetState_InvalidPayload(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	err := dispatchAction(d, Action{Type: ActionSetState, ComponentID: "inp", Payload: "not-a-patch"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDispatchAction_UnknownType(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	err := dispatchAction(d, Action{Type: "unknown"})
	if err == nil {
		t.Fatal("expected error")
	}
}

// --- dispatchKeyPress ---

func TestDispatchKeyPress_Valid(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	err := dispatchKeyPress(d, Action{Payload: uint32(0xFF1B)})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDispatchKeyPress_InvalidPayload(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	err := dispatchKeyPress(d, Action{Payload: "invalid"})
	if err == nil {
		t.Fatal("expected error")
	}
}

// --- dispatchTyping ---

func TestDispatchTyping_Valid(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{"x": {ID: "x", Value: "a"}}}
	err := dispatchTyping(d, Action{ComponentID: "x", Payload: "bc"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDispatchTyping_NotFound(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	err := dispatchTyping(d, Action{ComponentID: "missing"})
	if err == nil {
		t.Fatal("expected error")
	}
}

// --- dispatchStepAction ---

func TestDispatchStepAction_NilDispatch(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	step := Step{Action: ActionDispatch, Dispatch: nil}
	err := (&Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}).dispatchStepAction(step)
	if err != nil {
		t.Fatal(err)
	}
}

func TestDispatchStepAction_Valid(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	step := Step{Action: ActionDispatch, Dispatch: &Action{Type: ActionClick, ComponentID: "btn"}}
	err := (&Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}).dispatchStepAction(step)
	if err != nil {
		t.Fatal(err)
	}
	if d.callN != 1 {
		t.Errorf("callN=%d, want 1", d.callN)
	}
}

// --- execKeyPress ---

func TestExecKeyPress_Valid(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	err := e.execKeyPress(Step{Value: uint32(0xFF1B)})
	if err != nil {
		t.Fatal(err)
	}
}

func TestExecKeyPress_InvalidValue(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	err := e.execKeyPress(Step{Value: "not-uint32"})
	if err == nil {
		t.Fatal("expected error")
	}
}

// --- appendStateText ---

func TestAppendStateText_NilValue(t *testing.T) {
	got := appendStateText(nil, "suffix")
	if got != "suffix" {
		t.Errorf("got %q, want %q", got, "suffix")
	}
}

func TestAppendStateText_IntValue(t *testing.T) {
	got := appendStateText(42, "abc")
	if got != "42abc" {
		t.Errorf("got %q, want %q", got, "42abc")
	}
}

// --- runAction ---

func TestRunAction_Dispatch(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	w := &testWaiter{}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: w, timeout: 2 * time.Second}
	settle, err := e.runAction(context.Background(), Step{Action: ActionDispatch, Dispatch: &Action{Type: ActionClick, ComponentID: "btn"}})
	if err != nil {
		t.Fatal(err)
	}
	if !settle {
		t.Error("dispatch should settle")
	}
}

func TestRunAction_Wait(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	w := &testWaiter{}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: w, timeout: 2 * time.Second}
	settle, err := e.runAction(context.Background(), Step{Action: ActionWait, TimeoutMS: 100})
	if err != nil {
		t.Fatal(err)
	}
	if settle {
		t.Error("wait should not settle")
	}
	if w.calls != 1 {
		t.Errorf("waiter calls=%d, want 1", w.calls)
	}
}

func TestRunAction_WaitNoWaiter(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: nil, timeout: 2 * time.Second}
	_, err := e.runAction(context.Background(), Step{Action: ActionWait, TimeoutMS: 100})
	if err != nil {
		t.Fatal(err)
	}
}

// --- execAction ---

func TestExecAction_Settle(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	w := &testWaiter{}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: w, timeout: 2 * time.Second}
	err := e.execAction(context.Background(), 0, Step{Action: ActionClick, ComponentID: "btn"})
	if err != nil {
		t.Fatal(err)
	}
	if w.calls != 1 {
		t.Errorf("should settle: calls=%d", w.calls)
	}
}

func TestExecAction_NoSettle(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	w := &testWaiter{}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: w, timeout: 2 * time.Second}
	// ActionWait sets settle=false in runAction
	err := e.execAction(context.Background(), 0, Step{Action: ActionWait, TimeoutMS: 50})
	if err != nil {
		t.Fatal(err)
	}
	if w.calls != 1 {
		t.Errorf("wait via step should work: calls=%d", w.calls)
	}
}

// --- execAssert ---

func TestExecAssert_TextContains_NotFound(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	err := e.execAssert(context.Background(), 1, Step{Assert: AssertTextContains, Value: "not-present"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestExecAssert_ComponentExists_Found(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	err := e.execAssert(context.Background(), 2, Step{Assert: AssertComponentExists, ComponentID: "demo-input"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestExecAssert_ComponentExists_NotFound(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	err := e.execAssert(context.Background(), 3, Step{Assert: AssertComponentExists, ComponentID: "missing"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestExecAssert_ComponentValueEquals_Mismatch(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{"x": {ID: "x", Value: "wrong"}}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	err := e.execAssert(context.Background(), 4, Step{Assert: AssertComponentValueEquals, ComponentID: "x", Value: "expected"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestExecAssert_ComponentValueEquals_NotFound(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	err := e.execAssert(context.Background(), 5, Step{Assert: AssertComponentValueEquals, ComponentID: "missing", Value: "val"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestExecAssert_FocusedEquals_Mismatch(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	err := e.execAssert(context.Background(), 6, Step{Assert: AssertFocusedEquals, ComponentID: "expected-focus"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestExecAssert_UnknownAssertType(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	err := e.execAssert(context.Background(), 7, Step{Assert: "unknown_assert"})
	if err == nil {
		t.Fatal("expected error")
	}
}

// --- Execute with assert path ---

func TestExecutor_ExecuteAsstOnly(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	e := NewExecutor(d, testInspector{}, &testWaiter{})
	err := e.Execute(context.Background(), []Step{{Assert: AssertTextContains, Value: "hi"}})
	if err != nil {
		t.Fatalf("Execute error: %v", err)
	}
}

// --- action branches in runAction ---

func TestRunAction_ActionTypeText(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{"inp": {ID: "inp"}}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	_, err := e.runAction(context.Background(), Step{Action: ActionTypeText, ComponentID: "inp", Text: "hello"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRunAction_ActionTyping(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{"inp": {ID: "inp", Value: "a"}}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	_, err := e.runAction(context.Background(), Step{Action: ActionTyping, ComponentID: "inp", Text: "bc"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRunAction_ActionTyping_NotFound(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	_, err := e.runAction(context.Background(), Step{Action: ActionTyping, ComponentID: "missing", Text: "x"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunAction_ActionFocus(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	_, err := e.runAction(context.Background(), Step{Action: ActionFocus, ComponentID: "inp"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRunAction_ActionBlur(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	_, err := e.runAction(context.Background(), Step{Action: ActionBlur})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRunAction_ActionSetState(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{"inp": {ID: "inp"}}}
	patch := ComponentStatePatch{Value: "new"}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	_, err := e.runAction(context.Background(), Step{Action: ActionSetState, ComponentID: "inp", Patch: &patch})
	if err != nil {
		t.Fatal(err)
	}
}

// --- execAction error paths ---

func TestExecAction_RunActionError(t *testing.T) {
	d := &testDriver{state: map[string]ComponentState{}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	// ActionTyping with missing component → runAction returns error
	err := e.execAction(context.Background(), 0, Step{Action: ActionTyping, ComponentID: "missing", Text: "x"})
	if err == nil {
		t.Fatal("expected error")
	}
}

// --- execAssert error paths ---

func TestExecAssert_TextContains_InspectorError(t *testing.T) {
	// testInspector.HasText returns (needle=="hi", nil) — we need it not to match
	d := &testDriver{state: map[string]ComponentState{}}
	e := &Executor{driver: d, inspector: testInspector{}, waiter: &testWaiter{}, timeout: 2 * time.Second}
	err := e.execAssert(context.Background(), 0, Step{Assert: AssertTextContains, Value: "not-hi"})
	if err == nil {
		t.Fatal("expected error")
	}
}
