package core

import (
	"testing"
)

func TestAppDefinitionIdentity(t *testing.T) {
	t.Parallel()
	if AppBar != "bar" {
		t.Errorf("AppBar = %q, want %q", AppBar, "bar")
	}
	if AppSample != "sample" {
		t.Errorf("AppSample = %q, want %q", AppSample, "sample")
	}
}

// compile-time check: ensure AppDefinition interface compiles.
type testApp struct {
	id AppIdentity
}

func (a *testApp) Identity() AppIdentity { return a.id }
func (a *testApp) Init() error           { return nil }
func (a *testApp) HandleEvent(Event)     {}
func (a *testApp) Update(delta float64)  {}
func (a *testApp) Close() error          { return nil }

func TestAppDefinitionCompiles(t *testing.T) {
	t.Parallel()
	var _ AppDefinition = &testApp{id: AppBar}
}

func TestLaunchConfigValidateMissingWidth(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Height: ParseSizeExpr("100", AxisHeight),
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for missing width")
	}
}

func TestLaunchConfigValidateMissingHeight(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width: ParseSizeExpr("100", AxisWidth),
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for missing height")
	}
}

func TestLaunchConfigValidateValid(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("100", AxisWidth),
		Height: ParseSizeExpr("200", AxisHeight),
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func TestRuntimeConfigValidateNilApp(t *testing.T) {
	t.Parallel()
	cfg := RuntimeConfig{
		App:          nil,
		LaunchConfig: LaunchConfig{Width: ParseSizeExpr("100", AxisWidth), Height: ParseSizeExpr("100", AxisHeight)},
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for nil app")
	}
}

func TestRuntimeConfigValidateNilDriver(t *testing.T) {
	t.Parallel()
	cfg := RuntimeConfig{
		App:          &testApp{id: AppBar},
		Driver:       nil,
		LaunchConfig: LaunchConfig{Width: ParseSizeExpr("100", AxisWidth), Height: ParseSizeExpr("100", AxisHeight)},
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for nil driver")
	}
}

func TestRuntimeConfigValidateNilScheduler(t *testing.T) {
	t.Parallel()
	cfg := RuntimeConfig{
		App:          &testApp{id: AppBar},
		Driver:       &contractFakeDriver{},
		Scheduler:    nil,
		LaunchConfig: LaunchConfig{Width: ParseSizeExpr("100", AxisWidth), Height: ParseSizeExpr("100", AxisHeight)},
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for nil scheduler")
	}
}

func TestRuntimeConfigValidateNilClock(t *testing.T) {
	t.Parallel()
	cfg := RuntimeConfig{
		App:          &testApp{id: AppBar},
		Driver:       &contractFakeDriver{},
		Scheduler:    &mockScheduler{},
		Clock:        nil,
		LaunchConfig: LaunchConfig{Width: ParseSizeExpr("100", AxisWidth), Height: ParseSizeExpr("100", AxisHeight)},
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for nil clock")
	}
}

func TestRuntimeConfigValidateValid(t *testing.T) {
	t.Parallel()
	cfg := RuntimeConfig{
		App:          &testApp{id: AppBar},
		Driver:       &contractFakeDriver{},
		Scheduler:    &mockScheduler{},
		Clock:        &fakeClock{},
		LaunchConfig: LaunchConfig{Width: ParseSizeExpr("100", AxisWidth), Height: ParseSizeExpr("100", AxisHeight)},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
}
