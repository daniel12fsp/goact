package core

import (
	"testing"
)

// compile-time check for Runner interface.
type testRunner struct{}

func (r *testRunner) Run(cfg RuntimeConfig) RunnerResult {
	return RunnerResult{
		App:   cfg.App.Identity(),
		State: LifecycleExited,
	}
}

func TestRunnerInterfaceCompiles(t *testing.T) {
	t.Parallel()
	var _ Runner = &testRunner{}
}

func TestRunnerResultFields(t *testing.T) {
	t.Parallel()
	result := RunnerResult{
		App:         AppBar,
		State:       LifecycleExited,
		CloseSource: CloseSourceWindow,
		Error:       nil,
	}
	if result.App != AppBar {
		t.Errorf("App = %q, want %q", result.App, AppBar)
	}
	if result.State != LifecycleExited {
		t.Errorf("State = %v, want %v", result.State, LifecycleExited)
	}
	if result.CloseSource != CloseSourceWindow {
		t.Errorf("CloseSource = %v, want %v", result.CloseSource, CloseSourceWindow)
	}
	if result.Error != nil {
		t.Errorf("Error = %v, want nil", result.Error)
	}
}

func TestRunnerResultError(t *testing.T) {
	t.Parallel()
	result := RunnerResult{
		App:   AppSample,
		State: LifecycleFailed,
		Error: ErrInvalidConfig("test error"),
	}
	if result.Error == nil {
		t.Fatal("expected non-nil error")
	}
	if result.Error.Error() != "config: test error" {
		t.Errorf("Error = %q, want %q", result.Error.Error(), "config: test error")
	}
}

func TestFakeRunnerCall(t *testing.T) {
	t.Parallel()
	app := &testApp{id: AppBar}
	cfg := RuntimeConfig{
		App:          app,
		Driver:       &contractFakeDriver{},
		Scheduler:    &mockScheduler{},
		Clock:        &fakeClock{},
		LaunchConfig: LaunchConfig{Width: ParseSizeExpr("100", AxisWidth), Height: ParseSizeExpr("100", AxisHeight)},
	}
	r := &testRunner{}
	result := r.Run(cfg)
	if result.App != AppBar {
		t.Errorf("result.App = %q, want %q", result.App, AppBar)
	}
	if result.State != LifecycleExited {
		t.Errorf("result.State = %v, want %v", result.State, LifecycleExited)
	}
}
