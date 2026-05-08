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
