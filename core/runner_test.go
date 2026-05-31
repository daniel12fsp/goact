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

// --------------------------------------------------------------------------
// AppRunner lifecycle tests
// --------------------------------------------------------------------------

func TestAppRunnerNew(t *testing.T) {
	t.Parallel()
	r := NewAppRunner()
	if r == nil {
		t.Fatal("NewAppRunner returned nil")
	}
	var _ Runner = r
}

func TestAppRunnerMissingAppFailsBeforeSideEffects(t *testing.T) {
	t.Parallel()
	r := NewAppRunner()
	cfg := RuntimeConfig{
		App:          nil,
		Driver:       nil,
		Scheduler:    nil,
		Clock:        nil,
		LaunchConfig: LaunchConfig{Width: ParseSizeExpr("100", AxisWidth), Height: ParseSizeExpr("100", AxisHeight)},
	}
	result := r.Run(cfg)
	if result.State != LifecycleFailed {
		t.Errorf("State = %v, want %v", result.State, LifecycleFailed)
	}
	if result.Error == nil {
		t.Fatal("expected non-nil error for missing app")
	}
}

func TestAppRunnerMissingDriverFailsBeforeSideEffects(t *testing.T) {
	t.Parallel()
	r := NewAppRunner()
	cfg := RuntimeConfig{
		App:          &testApp{id: AppBar},
		Driver:       nil,
		Scheduler:    &mockScheduler{},
		Clock:        &fakeClock{},
		LaunchConfig: LaunchConfig{Width: ParseSizeExpr("100", AxisWidth), Height: ParseSizeExpr("100", AxisHeight)},
	}
	result := r.Run(cfg)
	if result.State != LifecycleFailed {
		t.Errorf("State = %v, want %v", result.State, LifecycleFailed)
	}
	if result.Error == nil {
		t.Fatal("expected non-nil error for missing driver")
	}
}

func TestAppRunnerMissingSchedulerFailsBeforeSideEffects(t *testing.T) {
	t.Parallel()
	r := NewAppRunner()
	cfg := RuntimeConfig{
		App:          &testApp{id: AppBar},
		Driver:       &contractFakeDriver{},
		Scheduler:    nil,
		Clock:        &fakeClock{},
		LaunchConfig: LaunchConfig{Width: ParseSizeExpr("100", AxisWidth), Height: ParseSizeExpr("100", AxisHeight)},
	}
	result := r.Run(cfg)
	if result.State != LifecycleFailed {
		t.Errorf("State = %v, want %v", result.State, LifecycleFailed)
	}
	if result.Error == nil {
		t.Fatal("expected non-nil error for missing scheduler")
	}
}

func TestAppRunnerMissingClockFailsBeforeSideEffects(t *testing.T) {
	t.Parallel()
	r := NewAppRunner()
	cfg := RuntimeConfig{
		App:          &testApp{id: AppBar},
		Driver:       &contractFakeDriver{},
		Scheduler:    &mockScheduler{},
		Clock:        nil,
		LaunchConfig: LaunchConfig{Width: ParseSizeExpr("100", AxisWidth), Height: ParseSizeExpr("100", AxisHeight)},
	}
	result := r.Run(cfg)
	if result.State != LifecycleFailed {
		t.Errorf("State = %v, want %v", result.State, LifecycleFailed)
	}
	if result.Error == nil {
		t.Fatal("expected non-nil error for missing clock")
	}
}

func TestAppRunnerDriverInitFailure(t *testing.T) {
	t.Parallel()
	r := NewAppRunner()
	app := &testApp{id: AppBar}
	drv := &contractFakeDriver{}
	initFailed := false
	failingDrv := &initFailingDriver{inner: drv, failFn: func() { initFailed = true }}

	cfg := RuntimeConfig{
		App:          app,
		Driver:       failingDrv,
		Scheduler:    &mockScheduler{},
		Clock:        &fakeClock{},
		LaunchConfig: LaunchConfig{Width: ParseSizeExpr("100", AxisWidth), Height: ParseSizeExpr("100", AxisHeight)},
	}
	result := r.Run(cfg)
	if result.State != LifecycleFailed {
		t.Errorf("State = %v, want %v", result.State, LifecycleFailed)
	}
	if result.Error == nil {
		t.Fatal("expected non-nil error for driver init failure")
	}
	if !initFailed {
		t.Error("expected init failed to be recorded")
	}
}

func TestAppRunnerHappyPath(t *testing.T) {
	t.Parallel()
	r := NewAppRunner()
	app := &testApp{id: AppBar}
	drv := &contractFakeDriver{}
	cfg := RuntimeConfig{
		App:          app,
		Driver:       drv,
		Scheduler:    &mockScheduler{},
		Clock:        &fakeClock{},
		LaunchConfig: LaunchConfig{Width: ParseSizeExpr("100", AxisWidth), Height: ParseSizeExpr("100", AxisHeight)},
	}
	// Resolve size expressions for PixelSize() call in runner.
	cfg.LaunchConfig.Width.ResolvedPixels = 100
	cfg.LaunchConfig.Height.ResolvedPixels = 100

	result := r.Run(cfg)
	if result.State != LifecycleExited {
		t.Errorf("State = %v, want %v", result.State, LifecycleExited)
	}
	if result.Error != nil {
		t.Errorf("unexpected error: %v", result.Error)
	}
	if result.App != AppBar {
		t.Errorf("App = %q, want %q", result.App, AppBar)
	}
}

// --------------------------------------------------------------------------
// Helpers for AppRunner tests
// --------------------------------------------------------------------------

// initFailingDriver wraps a Driver and fails on Init.
type initFailingDriver struct {
	inner  Driver
	failFn func()
}

func (d *initFailingDriver) Init(config WindowConfig) (Target, error) {
	d.failFn()
	return nil, errTestInitFailed
}
func (d *initFailingDriver) Poll() ([]Event, error)                     { return d.inner.Poll() }
func (d *initFailingDriver) Present() error                             { return d.inner.Present() }
func (d *initFailingDriver) Size() (int, int)                           { return d.inner.Size() }
func (d *initFailingDriver) Close() error                               { return d.inner.Close() }
func (d *initFailingDriver) Chan() <-chan Event                         { return d.inner.Chan() }
func (d *initFailingDriver) SetCursor(shape CursorShape) error          { return d.inner.SetCursor(shape) }
func (d *initFailingDriver) Clipboard() Clipboard                       { return d.inner.Clipboard() }
func (d *initFailingDriver) CreateImage(data ImageData) (ImageRef, error) { return d.inner.CreateImage(data) }
func (d *initFailingDriver) Diagnostics() Metrics                       { return d.inner.Diagnostics() }

var errTestInitFailed = &testError{msg: "init failed"}

type testError struct{ msg string }

func (e *testError) Error() string { return e.msg }

