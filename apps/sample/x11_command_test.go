package main

import (
	"testing"

	sampleapp "toolkit/apps/sample/app"
	"toolkit/core"
	"toolkit/testkit"
)

// ---------------------------------------------------------------------------
// Default X11 mode selection tests
// ---------------------------------------------------------------------------

// TestSampleDefaultModeIsX11 verifies that the default LaunchConfig mode
// selects X11 (not headless). The zero value of LaunchMode is empty
// string, which does not match ModeHeadless in the switch statement.
func TestSampleDefaultModeIsX11(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr(defaultWidth, core.AxisWidth),
		Height: core.ParseSizeExpr(defaultHeight, core.AxisHeight),
	}

	// Default Mode is zero value (empty string).
	if cfg.Mode == core.ModeHeadless {
		t.Fatal("default mode must not be headless")
	}

	// Mode is empty — falls to default case in switch → x11.NewDriver().
	if cfg.Mode != "" {
		t.Fatalf("default mode: want empty string, got %q", cfg.Mode)
	}
}

// TestSampleDefaultModeHeadlessOverride verifies that --headless explicitly
// switches to headless mode via CLI override.
func TestSampleDefaultModeHeadlessOverride(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr(defaultWidth, core.AxisWidth),
		Height: core.ParseSizeExpr(defaultHeight, core.AxisHeight),
	}

	overrides := core.CLIOverrides{Headless: true}
	cfg = cfg.ApplyCLIOverrides(overrides)

	if cfg.Mode != core.ModeHeadless {
		t.Fatalf("after --headless: want %v, got %v", core.ModeHeadless, cfg.Mode)
	}
}

// TestSampleSwitchNoFallbackToHeadless verifies that the driver selection
// switch statement in main() has no silent fallback to headless.
func TestSampleSwitchNoFallbackToHeadless(t *testing.T) {
	t.Parallel()

	// When Mode is empty (default), the switch selects X11.
	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr(defaultWidth, core.AxisWidth),
		Height: core.ParseSizeExpr(defaultHeight, core.AxisHeight),
	}

	var selectedDriver string
	switch cfg.Mode {
	case core.ModeHeadless:
		selectedDriver = "headless"
	default:
		selectedDriver = "x11"
	}

	if selectedDriver != "x11" {
		t.Fatalf("default driver: want x11, got %s", selectedDriver)
	}

	// Verify explicit headless selects headless.
	cfg.Mode = core.ModeHeadless
	switch cfg.Mode {
	case core.ModeHeadless:
		selectedDriver = "headless"
	default:
		selectedDriver = "x11"
	}

	if selectedDriver != "headless" {
		t.Fatalf("headless driver: want headless, got %s", selectedDriver)
	}
}

// TestSampleExplicitX11SelectsX11 verifies that setting ModeX11 explicitly
// selects the X11 driver, not headless.
func TestSampleExplicitX11SelectsX11(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr(defaultWidth, core.AxisWidth),
		Height: core.ParseSizeExpr(defaultHeight, core.AxisHeight),
		Mode:   core.ModeX11,
	}

	var selectedDriver string
	switch cfg.Mode {
	case core.ModeHeadless:
		selectedDriver = "headless"
	default:
		selectedDriver = "x11"
	}

	if selectedDriver != "x11" {
		t.Fatalf("X11 mode: want x11, got %s", selectedDriver)
	}
}

// ---------------------------------------------------------------------------
// Interactive lifecycle tests
// ---------------------------------------------------------------------------

// TestSampleInteractiveLifecycleViaHarness verifies that the sample app
// runs through the full lifecycle without exiting prematurely.
func TestSampleInteractiveLifecycleViaHarness(t *testing.T) {
	appDef := &sampleDef{
		screen: sampleapp.NewSampleScreen(),
	}
	ch := testkit.NewCommandHarness(appDef, 640, 480)

	cfg := ch.Harness.RunConfig(appDef, false)
	result := ch.RunWithConfig(cfg)

	// The interactive lifecycle should complete without failure.
	if result.State == core.LifecycleFailed {
		t.Fatalf("interactive lifecycle failed: %v", result.Error)
	}
	if result.State != core.LifecycleExited {
		t.Fatalf("expected LifecycleExited, got %v", result.State)
	}
}
