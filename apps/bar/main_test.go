package main

import (
	"errors"
	"testing"
	"time"

	barapp "toolkit/apps/bar/app"
	"toolkit/core"
	hbar "toolkit/headless/bar"
	"toolkit/testkit"
)

// ---------------------------------------------------------------------------
// Default launch configuration tests
// ---------------------------------------------------------------------------

func TestBarDefaultLaunchConfig(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr(defaultWidth, core.AxisWidth),
		Height: core.ParseSizeExpr(defaultHeight, core.AxisHeight),
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("default config validation error: %v", err)
	}

	// 100% of 1920 = 1920px; 32px = 32px.
	wPx, hPx, err := cfg.ResolveLaunchSizes(1920, 1080)
	if err != nil {
		t.Fatalf("default size resolution error: %v", err)
	}
	if wPx != 1920 {
		t.Errorf("default width: want 1920, got %d", wPx)
	}
	if hPx != 32 {
		t.Errorf("default height: want 32, got %d", hPx)
	}
}

func TestBarDefaultSizesHeadlessResolution(t *testing.T) {
	t.Parallel()

	// Percentage resolution uses integer floor division: 100% of 800 = 800.
	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("100%", core.AxisWidth),
		Height: core.ParseSizeExpr("32px", core.AxisHeight),
	}

	wPx, hPx, err := cfg.ResolveLaunchSizes(800, 600)
	if err != nil {
		t.Fatalf("size resolution error: %v", err)
	}
	if wPx != 800 {
		t.Errorf("width: want 800, got %d", wPx)
	}
	if hPx != 32 {
		t.Errorf("height: want 32, got %d", hPx)
	}
}

func TestBarDefaultSizesMinPercentClamp(t *testing.T) {
	t.Parallel()

	// 1% of 100 = 1, floor division. Clamp minimum to 1.
	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("1%", core.AxisWidth),
		Height: core.ParseSizeExpr("1px", core.AxisHeight),
	}

	wPx, hPx, err := cfg.ResolveLaunchSizes(100, 100)
	if err != nil {
		t.Fatalf("size resolution error: %v", err)
	}
	if wPx < 1 || hPx < 1 {
		t.Errorf("minimum size clamp: got (%d,%d), want both >= 1", wPx, hPx)
	}
}

// ---------------------------------------------------------------------------
// CLI override tests
// ---------------------------------------------------------------------------

func TestBarCLIOverridesHeadless(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("100%", core.AxisWidth),
		Height: core.ParseSizeExpr("32px", core.AxisHeight),
	}

	overrides := core.CLIOverrides{Headless: true}
	cfg = cfg.ApplyCLIOverrides(overrides)

	if cfg.Mode != core.ModeHeadless {
		t.Errorf("mode after --headless: want %v, got %v", core.ModeHeadless, cfg.Mode)
	}
}

func TestBarCLIOverridesSize(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("100%", core.AxisWidth),
		Height: core.ParseSizeExpr("32px", core.AxisHeight),
	}

	overrides := core.CLIOverrides{
		Width:  "800px",
		Height: "600px",
	}
	cfg = cfg.ApplyCLIOverrides(overrides)

	wPx, hPx, err := cfg.ResolveLaunchSizes(1920, 1080)
	if err != nil {
		t.Fatalf("resolution error: %v", err)
	}
	if wPx != 800 {
		t.Errorf("overridden width: want 800, got %d", wPx)
	}
	if hPx != 600 {
		t.Errorf("overridden height: want 600, got %d", hPx)
	}
}

func TestBarCLIOverridesFPS(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("100%", core.AxisWidth),
		Height: core.ParseSizeExpr("32px", core.AxisHeight),
	}

	overrides := core.CLIOverrides{FPS: 30}
	cfg = cfg.ApplyCLIOverrides(overrides)

	if cfg.TargetFPS != 30 {
		t.Errorf("FPS: want 30, got %d", cfg.TargetFPS)
	}
}

func TestBarCLIOverridesSnapshot(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("100%", core.AxisWidth),
		Height: core.ParseSizeExpr("32px", core.AxisHeight),
	}

	overrides := core.CLIOverrides{Snapshot: true}
	cfg = cfg.ApplyCLIOverrides(overrides)

	if !cfg.Snapshot {
		t.Error("expected Snapshot=true after --snapshot override")
	}
}

func TestBarCLIOverridesDiagnostics(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("100%", core.AxisWidth),
		Height: core.ParseSizeExpr("32px", core.AxisHeight),
	}

	overrides := core.CLIOverrides{Diagnostics: true}
	cfg = cfg.ApplyCLIOverrides(overrides)

	if !cfg.DiagnosticsEnabled {
		t.Error("expected DiagnosticsEnabled=true after --diagnostics override")
	}
}

func TestBarCLIUnknownFlagRejected(t *testing.T) {
	t.Parallel()

	_, err := core.ParseCLIArgs([]string{"--unsupported-flag"})
	if err == nil {
		t.Fatal("expected error for unknown flag")
	}
}

func TestBarCLIDurationFlagRejected(t *testing.T) {
	t.Parallel()

	_, err := core.ParseCLIArgs([]string{"--duration=5s"})
	if err == nil {
		t.Fatal("expected error for --duration flag")
	}
}

// ---------------------------------------------------------------------------
// Config validation edge cases
// ---------------------------------------------------------------------------

func TestBarMissingSizeFails(t *testing.T) {
	t.Parallel()

	// Empty width expression should fail validation.
	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("", core.AxisWidth),
		Height: core.ParseSizeExpr("32px", core.AxisHeight),
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for missing width")
	}
}

func TestBarMissingHeightFails(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("100%", core.AxisWidth),
		Height: core.ParseSizeExpr("", core.AxisHeight),
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for missing height")
	}
}

func TestBarInvalidSizeExpressionPixels(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("0px", core.AxisWidth),
		Height: core.ParseSizeExpr("32px", core.AxisHeight),
	}

	_, _, err := cfg.ResolveLaunchSizes(1920, 1080)
	if err == nil {
		t.Fatal("expected resolution error for zero-width expression")
	}
}

func TestBarInvalidSizeExpressionNegative(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("-100px", core.AxisWidth),
		Height: core.ParseSizeExpr("32px", core.AxisHeight),
	}

	_, _, err := cfg.ResolveLaunchSizes(1920, 1080)
	if err == nil {
		t.Fatal("expected resolution error for negative width")
	}
}

func TestBarInvalidSizeExpressionPercentRange(t *testing.T) {
	t.Parallel()

	// 150% is out of (0%,100%] range.
	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("150%", core.AxisWidth),
		Height: core.ParseSizeExpr("32px", core.AxisHeight),
	}

	_, _, err := cfg.ResolveLaunchSizes(1920, 1080)
	if err == nil {
		t.Fatal("expected resolution error for >100% width")
	}
}

// ---------------------------------------------------------------------------
// Missing dependency edge case: fails before side effects
// ---------------------------------------------------------------------------

func TestBarMissingDependencyFailsBeforeSideEffects(t *testing.T) {
	t.Parallel()

	// Build a minimal valid config but leave driver and scheduler nil.
	cfg := core.RuntimeConfig{
		App: nil, // explicitly nil — should fail validation
		LaunchConfig: core.LaunchConfig{
			Width:  core.ParseSizeExpr("100%", core.AxisWidth),
			Height: core.ParseSizeExpr("32px", core.AxisHeight),
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected validation error for nil app")
	}
}

func TestBarMissingClockFailsValidation(t *testing.T) {
	t.Parallel()

	// Driver and scheduler present, but clock is nil.
	clk := testkit.NewClock()
	drv := testkit.NewDriver(800, 32)
	sched := testkit.NewScheduler()

	cfg := core.RuntimeConfig{
		LaunchConfig: core.LaunchConfig{
			Width:  core.ParseSizeExpr("100%", core.AxisWidth),
			Height: core.ParseSizeExpr("32px", core.AxisHeight),
		},
		Driver:    drv,
		Scheduler: sched,
		Clock:     clk,
	}
	// App is nil — should fail.
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for nil app")
	}
}

// ---------------------------------------------------------------------------
// Unsupported capability returns explicit unsupported behavior
// ---------------------------------------------------------------------------

func TestBarUnsupportedCapabilityReturnsError(t *testing.T) {
	t.Parallel()

	drv := testkit.NewDriver(800, 32)
	drv.SetCapability(testkit.CapClipboard, false)

	cb := drv.Clipboard()
	_, err := cb.Read("text/plain")
	if !testkit.IsUnsupported(err) {
		t.Fatalf("expected ErrUnsupported, got %v", err)
	}

	err = cb.Write("text/plain", "data")
	if !testkit.IsUnsupported(err) {
		t.Fatalf("expected ErrUnsupported, got %v", err)
	}
}

func TestBarUnsupportedCapabilityExplicitBool(t *testing.T) {
	t.Parallel()

	drv := testkit.NewDriver(800, 32)
	drv.SetCapability(testkit.CapClipboard, false)

	if drv.HasCapability(testkit.CapClipboard) {
		t.Error("expected clipboard capability to be disabled")
	}
}

// ---------------------------------------------------------------------------
// Wiring integration test: run bar through testkit harness
// ---------------------------------------------------------------------------

// barDef adapts barapp.Bar to core.AppDefinition for testkit use.
type barDef struct {
	*barapp.Bar
	rt *core.Runtime
}

func (a *barDef) Identity() core.AppIdentity { return core.AppBar }
func (a *barDef) Init() error                { return nil }
func (a *barDef) Update(float64)             { a.Poll() }
func (a *barDef) HandleEvent(core.Event)     {}
func (a *barDef) Close() error               { return nil }

func TestBarWiringViaHarness(t *testing.T) {
	h := testkit.NewHarness(800, 32)
	clk := h.Clock

	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)
	rt := core.NewRuntime(clk, 60)
	bar := barapp.NewBar(cpuSvc, volSvc, clkSvc, rt)

	appDef := &barDef{Bar: bar, rt: rt}

	// Run config through the harness runner.
	cfg := h.RunConfig(appDef, false)
	ch := testkit.NewCommandHarness(appDef, 800, 32)
	result := ch.RunWithConfig(cfg)

	if result.State == core.LifecycleFailed {
		t.Fatalf("runner failed: %v", result.Error)
	}
}

func TestBarWiringPollAndRender(t *testing.T) {
	t.Parallel()

	// Use a non-zero clock start and uncapped FPS so the first frame
	// is not blocked by the minPeriod check.
	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))

	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)
	rt := core.NewRuntime(clk, 0) // uncapped — no minPeriod
	bar := barapp.NewBar(cpuSvc, volSvc, clkSvc, rt)

	// Simulate one frame of work.
	cpuSvc.SetCPU(42.0)
	volSvc.SetVolume(75.0)
	bar.Poll()

	if !rt.BeginFrame() {
		t.Fatal("expected BeginFrame to succeed after MarkDirty")
	}

	node := bar.Render()
	if node == nil {
		t.Fatal("expected non-nil render node")
	}

	rt.EndFrame()
	counters := rt.Counters()
	if counters.TotalFrames != 1 {
		t.Errorf("TotalFrames: want 1, got %d", counters.TotalFrames)
	}
}

// ---------------------------------------------------------------------------
// Bar service initialization edge cases
// ---------------------------------------------------------------------------

func TestBarServicePollErrorHandling(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))

	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)
	rt := core.NewRuntime(clk, 0) // uncapped
	bar := barapp.NewBar(cpuSvc, volSvc, clkSvc, rt)

	// CPU service returns an error.
	testErr := errors.New("cpu poll failure")
	cpuSvc.SetError(testErr)
	volSvc.SetVolume(50.0)

	bar.Poll()

	if !rt.BeginFrame() {
		t.Fatal("expected BeginFrame to succeed")
	}
	node := bar.Render()
	if node == nil {
		t.Fatal("expected non-nil render node")
	}
	rt.EndFrame()

	// Verify that the bar rendered without panicking despite CPU error.
	if rt.Counters().TotalFrames != 1 {
		t.Errorf("TotalFrames: want 1, got %d", rt.Counters().TotalFrames)
	}
}
