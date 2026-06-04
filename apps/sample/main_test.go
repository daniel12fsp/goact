package main

import (
	"testing"

	sampleapp "toolkit/apps/sample/app"
	"toolkit/core"
	"toolkit/render"
	"toolkit/testkit"
	"toolkit/ui"
)

// ---------------------------------------------------------------------------
// Default launch configuration tests
// ---------------------------------------------------------------------------

func TestSampleDefaultLaunchConfig(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr(defaultWidth, core.AxisWidth),
		Height: core.ParseSizeExpr(defaultHeight, core.AxisHeight),
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("default config validation error: %v", err)
	}

	// 640px = 640px; 480px = 480px (pixel expressions don't need base).
	wPx, hPx, err := cfg.ResolveLaunchSizes(1920, 1080)
	if err != nil {
		t.Fatalf("default size resolution error: %v", err)
	}
	if wPx != 640 {
		t.Errorf("default width: want 640, got %d", wPx)
	}
	if hPx != 480 {
		t.Errorf("default height: want 480, got %d", hPx)
	}
}

func TestSampleDefaultSizesExplicit(t *testing.T) {
	t.Parallel()

	// Verify the default constants are set correctly.
	if defaultWidth != "640px" {
		t.Errorf("defaultWidth: want 640px, got %q", defaultWidth)
	}
	if defaultHeight != "480px" {
		t.Errorf("defaultHeight: want 480px, got %q", defaultHeight)
	}
}

// ---------------------------------------------------------------------------
// CLI override tests
// ---------------------------------------------------------------------------

func TestSampleCLIOverridesHeadless(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("640px", core.AxisWidth),
		Height: core.ParseSizeExpr("480px", core.AxisHeight),
	}

	overrides := core.CLIOverrides{Headless: true}
	cfg = cfg.ApplyCLIOverrides(overrides)

	if cfg.Mode != core.ModeHeadless {
		t.Errorf("mode after --headless: want %v, got %v", core.ModeHeadless, cfg.Mode)
	}
}

func TestSampleCLIOverridesSize(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("640px", core.AxisWidth),
		Height: core.ParseSizeExpr("480px", core.AxisHeight),
	}

	overrides := core.CLIOverrides{
		Width:  "1024px",
		Height: "768px",
	}
	cfg = cfg.ApplyCLIOverrides(overrides)

	wPx, hPx, err := cfg.ResolveLaunchSizes(1920, 1080)
	if err != nil {
		t.Fatalf("resolution error: %v", err)
	}
	if wPx != 1024 {
		t.Errorf("overridden width: want 1024, got %d", wPx)
	}
	if hPx != 768 {
		t.Errorf("overridden height: want 768, got %d", hPx)
	}
}

func TestSampleCLIOverridesFPS(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("640px", core.AxisWidth),
		Height: core.ParseSizeExpr("480px", core.AxisHeight),
	}

	overrides := core.CLIOverrides{FPS: 120}
	cfg = cfg.ApplyCLIOverrides(overrides)

	if cfg.TargetFPS != 120 {
		t.Errorf("FPS: want 120, got %d", cfg.TargetFPS)
	}
}

func TestSampleCLIOverridesSnapshot(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("640px", core.AxisWidth),
		Height: core.ParseSizeExpr("480px", core.AxisHeight),
	}

	overrides := core.CLIOverrides{Snapshot: true}
	cfg = cfg.ApplyCLIOverrides(overrides)

	if !cfg.Snapshot {
		t.Error("expected Snapshot=true after --snapshot")
	}
}

func TestSampleCLIUnknownFlagRejected(t *testing.T) {
	t.Parallel()

	_, err := core.ParseCLIArgs([]string{"--invalid"})
	if err == nil {
		t.Fatal("expected error for unknown flag")
	}
}

// ---------------------------------------------------------------------------
// Config validation edge cases
// ---------------------------------------------------------------------------

func TestSampleMissingWidthFails(t *testing.T) {
	t.Parallel()

	// Empty width expression should fail validation.
	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("", core.AxisWidth),
		Height: core.ParseSizeExpr("480px", core.AxisHeight),
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for missing width")
	}
}

func TestSampleMissingHeightFails(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("640px", core.AxisWidth),
		Height: core.ParseSizeExpr("", core.AxisHeight),
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for missing height")
	}
}

func TestSampleInvalidSizePixels(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("0px", core.AxisWidth),
		Height: core.ParseSizeExpr("480px", core.AxisHeight),
	}

	_, _, err := cfg.ResolveLaunchSizes(1920, 1080)
	if err == nil {
		t.Fatal("expected resolution error for zero width")
	}
}

// ---------------------------------------------------------------------------
// Missing dependency edge case: fails before side effects
// ---------------------------------------------------------------------------

func TestSampleMissingDependencyFails(t *testing.T) {
	t.Parallel()

	// Config with nil app — should fail validation before any side effects.
	cfg := core.RuntimeConfig{
		LaunchConfig: core.LaunchConfig{
			Width:  core.ParseSizeExpr("640px", core.AxisWidth),
			Height: core.ParseSizeExpr("480px", core.AxisHeight),
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected validation error for nil app")
	}
}

func TestSampleMissingSchedulerFails(t *testing.T) {
	t.Parallel()

	appDef := &sampleDef{
		screen: sampleapp.NewSampleScreen(),
	}
	clk := testkit.NewClock()
	drv := testkit.NewDriver(640, 480)

	cfg := core.RuntimeConfig{
		App:    appDef,
		Driver: drv,
		Clock:  clk,
		// Scheduler is nil — should fail.
		LaunchConfig: core.LaunchConfig{
			Width:  core.ParseSizeExpr("640px", core.AxisWidth),
			Height: core.ParseSizeExpr("480px", core.AxisHeight),
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for nil scheduler")
	}
}

// ---------------------------------------------------------------------------
// Unsupported capability edge case
// ---------------------------------------------------------------------------

func TestSampleUnsupportedCapabilityReturnsError(t *testing.T) {
	t.Parallel()

	drv := testkit.NewDriver(640, 480)
	drv.SetCapability(testkit.CapClipboard, false)

	cb := drv.Clipboard()
	_, err := cb.Read("text/plain")
	if !testkit.IsUnsupported(err) {
		t.Fatalf("expected ErrUnsupported, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Wiring integration test: run sample through testkit harness
// ---------------------------------------------------------------------------

// sampleDef adapts sampleapp.SampleScreen to core.AppDefinition.
type sampleDef struct {
	screen *sampleapp.SampleScreen
}

func (a *sampleDef) Identity() core.AppIdentity { return core.AppSample }
func (a *sampleDef) Init() error                { return nil }
func (a *sampleDef) Update(float64)             { _ = renderScreen(a.screen) }
func (a *sampleDef) HandleEvent(core.Event)     {}
func (a *sampleDef) Close() error               { return nil }

func TestSampleWiringViaHarness(t *testing.T) {
	appDef := &sampleDef{
		screen: sampleapp.NewSampleScreen(),
	}
	h := testkit.NewHarness(640, 480)
	cfg := h.RunConfig(appDef, false)
	ch := testkit.NewCommandHarness(appDef, 640, 480)
	result := ch.RunWithConfig(cfg)

	if result.State == core.LifecycleFailed {
		t.Fatalf("runner failed: %v", result.Error)
	}
}

func TestSampleRenderTree(t *testing.T) {
	t.Parallel()

	screen := sampleapp.NewSampleScreen()
	node := renderScreen(screen)

	// Root Col → View → Col → [count, input]
	// Root has 1 child (the View).
	if len(node.Children) != 1 {
		t.Fatalf("expected 1 root child, got %d", len(node.Children))
	}
	view := &node.Children[0]
	if len(view.Children) != 1 {
		t.Fatalf("view: expected 1 child (inner col), got %d", len(view.Children))
	}
	innerCol := &view.Children[0]
	if len(innerCol.Children) != 2 {
		t.Fatalf("inner col: expected counter+input, got %d children", len(innerCol.Children))
	}
	countRow := &innerCol.Children[0]
	if len(countRow.Children) != 3 {
		t.Errorf("counter row: expected 3 children, got %d", len(countRow.Children))
	}
}

func TestSampleRenderAfterIncrement(t *testing.T) {
	t.Parallel()

	screen := sampleapp.NewSampleScreen()
	_ = renderScreen(screen)

	// Simulate increment by directly setting the count signal.
	count := screen.Count()
	count.CountSignal().Set(1)

	node := renderScreen(screen)
	// Traverse: Root Col → View → Col → countRow → labelView → text
	view := &node.Children[0]
	innerCol := &view.Children[0]
	countRow := &innerCol.Children[0]
	labelView := &countRow.Children[1]
	if len(labelView.Children) < 1 {
		t.Fatal("label view has no children")
	}
	labelText := &labelView.Children[0]
	if string(labelText.Actions["content"]) != "1" {
		t.Errorf("label after increment: want %q, got %q", "1", string(labelText.Actions["content"]))
	}
}

// renderScreen is a test helper that renders the screen and converts to a RenderNode.
func renderScreen(s *sampleapp.SampleScreen) render.RenderNode {
	node := s.Render(nil)
	tree := ui.Convert(node)
	return tree.Root
}
