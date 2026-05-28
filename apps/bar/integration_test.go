package main

import (
	"testing"
	"time"

	barapp "toolkit/apps/bar/app"
	"toolkit/core"
	hbar "toolkit/headless/bar"
	"toolkit/testkit"
)

// ---------------------------------------------------------------------------
// Bar integration tests — final validation of bar-specific behavior
// ---------------------------------------------------------------------------

// TestBarHeadlessRunnerWiring verifies that the bar app correctly wires
// through the shared AppRunner with deterministic headless components.
func TestBarHeadlessRunnerWiring(t *testing.T) {
	h := testkit.NewHarness(800, 32)
	clk := h.Clock

	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)
	rt := core.NewRuntime(clk, 0)
	bar := barapp.NewBar(cpuSvc, volSvc, clkSvc, rt)

	appDef := &barIntegrationDef{Bar: bar, rt: rt}
	ch := testkit.NewCommandHarness(appDef, 800, 32)

	cfg := ch.Harness.RunConfig(appDef, false)
	result := ch.RunWithConfig(cfg)

	if result.State == core.LifecycleFailed {
		t.Fatalf("runner failed: %v", result.Error)
	}
	if result.State != core.LifecycleExited {
		t.Errorf("expected LifecycleExited, got %v", result.State)
	}
}

// TestBarHeadlessRunnerSnapshotWiring verifies bar snapshot wiring.
func TestBarHeadlessRunnerSnapshotWiring(t *testing.T) {
	h := testkit.NewHarness(800, 32)
	clk := h.Clock

	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)
	rt := core.NewRuntime(clk, 0)
	bar := barapp.NewBar(cpuSvc, volSvc, clkSvc, rt)

	appDef := &barIntegrationDef{Bar: bar, rt: rt}
	ch := testkit.NewCommandHarness(appDef, 800, 32)

	cfg := ch.Harness.RunConfig(appDef, true)
	result := ch.RunWithConfig(cfg)

	if result.State == core.LifecycleFailed {
		t.Fatalf("runner failed: %v", result.Error)
	}
}

// TestBarRuntimeLifecycle verifies that the bar runtime follows the
// expected lifecycle when used with the testkit harness.
func TestBarRuntimeLifecycle(t *testing.T) {
	h := testkit.NewHarness(800, 32)
	clk := h.Clock

	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)
	rt := core.NewRuntime(clk, 0)
	bar := barapp.NewBar(cpuSvc, volSvc, clkSvc, rt)

	// Set some state so render produces content.
	cpuSvc.SetCPU(50.0)
	volSvc.SetVolume(80.0)
	bar.Poll()

	// Begin a frame and render.
	if !rt.BeginFrame() {
		t.Fatal("expected BeginFrame to succeed after poll")
	}
	node := bar.Render()
	if node == nil {
		t.Fatal("expected non-nil render node")
	}
	rt.EndFrame()

	cs := rt.Counters()
	if cs.TotalFrames != 1 {
		t.Errorf("TotalFrames = %d, want 1", cs.TotalFrames)
	}
}

// barIntegrationDef adapts barapp.Bar to core.AppDefinition for harness testing.
type barIntegrationDef struct {
	*barapp.Bar
	rt *core.Runtime
}

func (a *barIntegrationDef) Identity() core.AppIdentity { return core.AppBar }
func (a *barIntegrationDef) Init() error                { return nil }
func (a *barIntegrationDef) Update(float64)             { a.Poll() }
func (a *barIntegrationDef) HandleEvent(core.Event)     {}
func (a *barIntegrationDef) Close() error               { return nil }
