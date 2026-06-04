package main

import (
	"testing"

	sampleapp "toolkit/apps/sample/app"
	"toolkit/core"
	"toolkit/testkit"
)

// ---------------------------------------------------------------------------
// Sample integration tests — final validation of sample-specific behavior
// ---------------------------------------------------------------------------

// TestSampleHeadlessRunnerWiring verifies that the sample app correctly wires
// through the shared AppRunner with deterministic headless components.
func TestSampleHeadlessRunnerWiring(t *testing.T) {
	appDef := &sampleIntegrationDef{
		screen: sampleapp.NewSampleScreen(),
	}
	h := testkit.NewHarness(640, 480)
	cfg := h.RunConfig(appDef, false)
	ch := testkit.NewCommandHarness(appDef, 640, 480)
	result := ch.RunWithConfig(cfg)

	if result.State == core.LifecycleFailed {
		t.Fatalf("runner failed: %v", result.Error)
	}
	if result.State != core.LifecycleExited {
		t.Errorf("expected LifecycleExited, got %v", result.State)
	}
}

// TestSampleHeadlessRunnerSnapshotWiring verifies sample snapshot wiring.
func TestSampleHeadlessRunnerSnapshotWiring(t *testing.T) {
	appDef := &sampleIntegrationDef{
		screen: sampleapp.NewSampleScreen(),
	}
	h := testkit.NewHarness(640, 480)
	cfg := h.RunConfig(appDef, true)
	ch := testkit.NewCommandHarness(appDef, 640, 480)
	result := ch.RunWithConfig(cfg)

	if result.State == core.LifecycleFailed {
		t.Fatalf("runner failed: %v", result.Error)
	}
}

// TestSampleRuntimeLifecycle verifies that the sample runtime follows the
// expected lifecycle when used with the testkit harness.
func TestSampleRuntimeLifecycle(t *testing.T) {
	clk := testkit.NewClock()
	rt := core.NewRuntime(clk, 0)
	screen := sampleapp.NewSampleScreen()

	// Mark dirty and begin a frame.
	rt.MarkDirty()
	if !rt.BeginFrame() {
		t.Fatal("expected BeginFrame to succeed after MarkDirty")
	}
	node := renderScreen(screen)
	if len(node.Children) == 0 {
		t.Fatal("expected render node with children")
	}
	rt.EndFrame()

	cs := rt.Counters()
	if cs.TotalFrames != 1 {
		t.Errorf("TotalFrames = %d, want 1", cs.TotalFrames)
	}
}

// TestSampleMissingDependencyFailsBeforeSideEffects verifies that a nil
// dependency causes pre-side-effect failure.
func TestSampleMissingDependencyFailsBeforeSideEffects(t *testing.T) {
	t.Parallel()

	cfg := core.RuntimeConfig{
		App: nil,
		LaunchConfig: core.LaunchConfig{
			Width:  core.ParseSizeExpr("640px", core.AxisWidth),
			Height: core.ParseSizeExpr("480px", core.AxisHeight),
		},
		Driver:    testkit.NewDriver(640, 480),
		Scheduler: testkit.NewScheduler(),
		Clock:     testkit.NewClock(),
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for nil app")
	}
}

// TestSampleUnsupportedCapabilityExplicitBehavior verifies that unsupported
// capabilities return explicit unsupported errors.
func TestSampleUnsupportedCapabilityExplicitBehavior(t *testing.T) {
	t.Parallel()

	drv := testkit.NewDriver(640, 480)
	drv.SetCapability(testkit.CapClipboard, false)
	drv.SetCapability(testkit.CapPointer, false)

	if drv.HasCapability(testkit.CapClipboard) {
		t.Error("expected clipboard capability disabled")
	}
	if drv.HasCapability(testkit.CapPointer) {
		t.Error("expected pointer capability disabled")
	}

	cb := drv.Clipboard()
	_, err := cb.Read("text/plain")
	if !testkit.IsUnsupported(err) {
		t.Fatalf("expected ErrUnsupported, got %v", err)
	}
}

// sampleIntegrationDef adapts sampleapp.SampleScreen to core.AppDefinition.
type sampleIntegrationDef struct {
	screen *sampleapp.SampleScreen
}

func (a *sampleIntegrationDef) Identity() core.AppIdentity { return core.AppSample }
func (a *sampleIntegrationDef) Init() error                { return nil }
func (a *sampleIntegrationDef) Update(float64)             { _ = renderScreen(a.screen) }
func (a *sampleIntegrationDef) HandleEvent(core.Event)     {}
func (a *sampleIntegrationDef) Close() error               { return nil }
