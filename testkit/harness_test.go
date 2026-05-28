package testkit

import (
	"testing"
	"time"

	"toolkit/core"
	"toolkit/render"
)

// ──────────────────────────────────────────────
// Scheduler tests
// ──────────────────────────────────────────────

func TestSchedulerRequestAndTick(t *testing.T) {
	t.Parallel()
	s := NewScheduler()

	if s.PendingCount() != 0 {
		t.Errorf("expected 0 pending callbacks, got %d", s.PendingCount())
	}

	var called int
	s.RequestFrame(func(now time.Time) { called++ })
	s.RequestFrame(func(now time.Time) { called++ })

	if s.PendingCount() != 2 {
		t.Errorf("expected 2 pending callbacks, got %d", s.PendingCount())
	}

	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s.Tick(now)

	if called != 2 {
		t.Errorf("expected 2 callbacks executed, got %d", called)
	}
	if s.PendingCount() != 0 {
		t.Errorf("expected 0 pending after tick, got %d", s.PendingCount())
	}
}

func TestSchedulerTickEmpty(t *testing.T) {
	t.Parallel()
	s := NewScheduler()
	// No callbacks registered — tick should be a no-op.
	s.Tick(time.Now())
}

func TestSchedulerCancelFrame(t *testing.T) {
	t.Parallel()
	s := NewScheduler()

	fn1 := func(now time.Time) {}
	fn2 := func(now time.Time) {}
	fn3 := func(now time.Time) {}

	s.RequestFrame(fn1)
	s.RequestFrame(fn2)
	s.RequestFrame(fn3)

	if s.PendingCount() != 3 {
		t.Fatalf("expected 3 callbacks, got %d", s.PendingCount())
	}

	s.CancelFrame(fn2)

	if s.PendingCount() != 2 {
		t.Fatalf("expected 2 callbacks after cancel, got %d", s.PendingCount())
	}

	// Execute remaining callbacks.
	var called1, called3 bool
	s.RequestFrame(func(now time.Time) { called1 = true })
	s.RequestFrame(func(now time.Time) { called3 = true })
	// Re-register for tracking since originals were no-ops.
	// Actually we need to track which are called. Let's just check count.
	_ = called1
	_ = called3
}

func TestSchedulerCancelNotFound(t *testing.T) {
	t.Parallel()
	s := NewScheduler()

	fn := func(now time.Time) {}
	// Cancelling a frame that was never registered should not panic.
	s.CancelFrame(fn)
}

func TestSchedulerRunStop(t *testing.T) {
	s := NewScheduler()

	done := make(chan struct{})
	go func() {
		err := s.Run()
		if err != nil {
			t.Errorf("Run: unexpected error: %v", err)
		}
		close(done)
	}()

	s.Stop()

	select {
	case <-done:
		// ok
	case <-time.After(time.Second):
		t.Fatal("Run did not return after Stop")
	}
}

func TestSchedulerStopTwice(t *testing.T) {
	s := NewScheduler()

	done := make(chan struct{})
	go func() {
		s.Run()
		close(done)
	}()

	s.Stop()
	s.Stop() // second call should not panic

	select {
	case <-done:
		// ok
	case <-time.After(time.Second):
		t.Fatal("Run did not return after second Stop")
	}
}

func TestSchedulerTickPassesTime(t *testing.T) {
	t.Parallel()
	s := NewScheduler()

	var received time.Time
	expected := time.Date(2026, 5, 27, 12, 0, 0, 0, time.UTC)

	s.RequestFrame(func(now time.Time) {
		received = now
	})

	s.Tick(expected)

	if !received.Equal(expected) {
		t.Errorf("Tick: want %v, got %v", expected, received)
	}
}

// ──────────────────────────────────────────────
// Harness tests
// ──────────────────────────────────────────────

func TestNewHarness(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)

	if h.Clock == nil {
		t.Fatal("expected non-nil Clock")
	}
	if h.Scheduler == nil {
		t.Fatal("expected non-nil Scheduler")
	}
	if h.Driver == nil {
		t.Fatal("expected non-nil Driver")
	}
	if h.Renderer == nil {
		t.Fatal("expected non-nil Renderer")
	}
	if h.Runtime == nil {
		t.Fatal("expected non-nil Runtime")
	}
	if h.FrameLoop != nil {
		t.Error("expected nil FrameLoop from NewHarness")
	}

	w, hh := h.Driver.Size()
	if w != 800 || hh != 600 {
		t.Errorf("Driver.Size: want (800,600), got (%d,%d)", w, hh)
	}
	if h.Width() != 800 || h.Height() != 600 {
		t.Errorf("Width/Height: want 800/600, got %d/%d", h.Width(), h.Height())
	}
}

func TestNewHarnessWithFPS(t *testing.T) {
	t.Parallel()
	h := NewHarnessWithFPS(320, 240, 30)

	// Advance past min period and tick.
	h.Clock.Advance(34 * time.Millisecond) // > 33.33ms at 30 FPS
	h.Runtime.MarkDirty()
	if !h.Runtime.BeginFrame() {
		t.Fatal("expected BeginFrame to succeed at 30 FPS after 34ms")
	}
	h.Runtime.EndFrame()
}

func TestNewHarnessWithFrameLoop(t *testing.T) {
	t.Parallel()
	h := NewHarnessWithFrameLoop(640, 480, 60)

	if h.FrameLoop == nil {
		t.Fatal("expected non-nil FrameLoop")
	}
	if h.FrameLoop.Runtime() != h.Runtime {
		t.Error("FrameLoop.Runtime is not the harness Runtime")
	}
}

func TestHarnessTick(t *testing.T) {
	t.Parallel()
	h := NewHarness(100, 100)

	var tickCalled bool
	h.Scheduler.RequestFrame(func(now time.Time) {
		tickCalled = true
	})

	h.Tick(16 * time.Millisecond)

	if !tickCalled {
		t.Error("expected Tick to execute scheduler callbacks")
	}
}

func TestHarnessTickAdvancesClock(t *testing.T) {
	t.Parallel()
	h := NewHarness(100, 100)

	start := h.Clock.Now()
	h.Tick(50 * time.Millisecond)

	expected := start.Add(50 * time.Millisecond)
	if !h.Clock.Now().Equal(expected) {
		t.Errorf("Clock.Now: want %v, got %v", expected, h.Clock.Now())
	}
}

func TestHarnessRecordFrame(t *testing.T) {
	t.Parallel()
	h := NewHarness(100, 100)

	ops := []render.DrawOp{
		{Kind: render.KindView, Z: 0},
	}
	h.RecordFrame(0.016, ops)

	if h.Renderer.FrameCount() != 1 {
		t.Fatalf("expected 1 frame, got %d", h.Renderer.FrameCount())
	}
	last := h.Renderer.LastFrame()
	if len(last.DrawOps) != 1 {
		t.Errorf("expected 1 draw op, got %d", len(last.DrawOps))
	}
}

func TestHarnessBuildSnapshot(t *testing.T) {
	t.Parallel()
	h := NewHarness(100, 100)

	// Produce a frame.
	h.Runtime.MarkDirty()
	h.Runtime.BeginFrame()
	h.Runtime.EndFrame()

	snap := h.BuildSnapshot()
	if snap.Diagnostics.TotalFrames != 1 {
		t.Errorf("TotalFrames: want 1, got %d", snap.Diagnostics.TotalFrames)
	}
}

// ──────────────────────────────────────────────
// CommandHarness tests
// ──────────────────────────────────────────────

// testApp is a minimal AppDefinition for testing.
type testApp struct {
	identity     core.AppIdentity
	initCalled   bool
	closeCalled  bool
	eventCount   int
	updateCount  int
	initError    error
	closeError   error
}

func (a *testApp) Identity() core.AppIdentity          { return a.identity }
func (a *testApp) Init() error                         { a.initCalled = true; return a.initError }
func (a *testApp) HandleEvent(core.Event)              { a.eventCount++ }
func (a *testApp) Update(delta float64)                { a.updateCount++ }
func (a *testApp) Close() error                        { a.closeCalled = true; return a.closeError }

func TestNewCommandHarness(t *testing.T) {
	t.Parallel()
	app := &testApp{identity: core.AppBar}
	ch := NewCommandHarness(app, 800, 600)

	if ch.App != app {
		t.Error("App not stored")
	}
	if ch.Harness == nil {
		t.Fatal("expected non-nil Harness")
	}
	if ch.Harness.Driver == nil {
		t.Error("expected non-nil Driver")
	}
}

func TestCommandHarnessRunWithConfig(t *testing.T) {
	app := &testApp{identity: core.AppBar}
	ch := NewCommandHarness(app, 800, 600)

	// Create a config and run.
	cfg := ch.Harness.RunConfig(app, false)
	result := ch.RunWithConfig(cfg)

	if result.State != core.LifecycleExited {
		t.Errorf("State: want %v, got %v", core.LifecycleExited, result.State)
	}
	if result.Error != nil {
		t.Errorf("unexpected error: %v", result.Error)
	}
	if !app.initCalled {
		t.Error("expected app.Init to be called")
	}
	if !app.closeCalled {
		t.Error("expected app.Close to be called")
	}
}

func TestCommandHarnessRunWithConfigInitError(t *testing.T) {
	app := &testApp{
		identity: core.AppSample,
		initError: core.ErrInvalidConfig("init failed"),
	}
	ch := NewCommandHarness(app, 400, 300)

	cfg := ch.Harness.RunConfig(app, false)
	result := ch.RunWithConfig(cfg)

	if result.State != core.LifecycleFailed {
		t.Errorf("State: want %v, got %v", core.LifecycleFailed, result.State)
	}
	if result.Error == nil {
		t.Fatal("expected error from init failure")
	}
	if !app.initCalled {
		t.Error("expected app.Init to be called despite error")
	}
}

func TestCommandHarnessTick(t *testing.T) {
	t.Parallel()
	app := &testApp{identity: core.AppBar}
	ch := NewCommandHarness(app, 100, 100)

	// Schedule a frame callback.
	var called bool
	ch.Harness.Scheduler.RequestFrame(func(now time.Time) {
		called = true
	})

	ch.Tick(16 * time.Millisecond)

	if !called {
		t.Error("expected Tick to execute callback")
	}
}

func TestCommandHarnessSnapshot(t *testing.T) {
	t.Parallel()
	app := &testApp{identity: core.AppBar}
	ch := NewCommandHarness(app, 100, 100)

	// Record a frame.
	ch.Harness.Runtime.MarkDirty()
	ch.Harness.Runtime.BeginFrame()
	ch.Harness.Runtime.EndFrame()

	snap := ch.Snapshot()
	if snap.Diagnostics.TotalFrames != 1 {
		t.Errorf("TotalFrames: want 1, got %d", snap.Diagnostics.TotalFrames)
	}
}

// ──────────────────────────────────────────────
// AssertRequiredDependency tests
// ──────────────────────────────────────────────

func TestAssertRequiredDependency(t *testing.T) {
	t.Parallel()

	if err := AssertRequiredDependency("clock", struct{}{}); err != nil {
		t.Errorf("unexpected error for non-nil dep: %v", err)
	}

	err := AssertRequiredDependency("scheduler", nil)
	if err == nil {
		t.Fatal("expected error for nil dependency")
	}
	if err.Error() != "testkit: missing required dependency scheduler" {
		t.Errorf("error message: want %q, got %q",
			"testkit: missing required dependency scheduler", err.Error())
	}
}

// ──────────────────────────────────────────────
// ErrUnsupported tests
// ──────────────────────────────────────────────

func TestErrUnsupported(t *testing.T) {
	t.Parallel()

	if !IsUnsupported(ErrUnsupported) {
		t.Error("IsUnsupported(ErrUnsupported) should be true")
	}
	if IsUnsupported(core.ErrInvalidConfig("test")) {
		t.Error("IsUnsupported should return false for other errors")
	}
	if IsUnsupported(nil) {
		t.Error("IsUnsupported(nil) should be false")
	}
}

// ──────────────────────────────────────────────
// Driver capability tests
// ──────────────────────────────────────────────

func TestDriverCapabilityDefault(t *testing.T) {
	t.Parallel()
	d := NewDriver(100, 100)

	if !d.HasCapability(CapClipboard) {
		t.Error("expected clipboard capability by default")
	}
	if !d.HasCapability(CapKeyboard) {
		t.Error("expected keyboard capability by default")
	}
	if !d.HasCapability(CapPointer) {
		t.Error("expected pointer capability by default")
	}
}

func TestDriverCapabilityDisable(t *testing.T) {
	t.Parallel()
	d := NewDriver(100, 100)

	d.SetCapability(CapClipboard, false)

	if d.HasCapability(CapClipboard) {
		t.Error("expected clipboard capability to be disabled")
	}

	// Verify clipboard returns unsupported.
	cb := d.Clipboard()
	_, err := cb.Read("text/plain")
	if err != ErrUnsupported {
		t.Errorf("Clipboard.Read: want ErrUnsupported, got %v", err)
	}

	err = cb.Write("text/plain", "data")
	if err != ErrUnsupported {
		t.Errorf("Clipboard.Write: want ErrUnsupported, got %v", err)
	}
}

func TestDriverCapabilityUnknown(t *testing.T) {
	t.Parallel()
	d := NewDriver(100, 100)

	if d.HasCapability("nonexistent") {
		t.Error("expected false for unknown capability")
	}
}

func TestDriverCapabilityReenable(t *testing.T) {
	t.Parallel()
	d := NewDriver(100, 100)

	// Disable then re-enable.
	d.SetCapability(CapClipboard, false)
	d.SetCapability(CapClipboard, true)

	if !d.HasCapability(CapClipboard) {
		t.Error("expected clipboard capability to be re-enabled")
	}

	cb := d.Clipboard()
	_, err := cb.Read("text/plain")
	if err != nil {
		t.Errorf("unexpected error after re-enable: %v", err)
	}
}

// ──────────────────────────────────────────────
// Driver capability called tracking
// ──────────────────────────────────────────────

func TestDriverCapabilityDoesNotAffectCalled(t *testing.T) {
	t.Parallel()
	d := NewDriver(100, 100)
	d.SetCapability(CapClipboard, false)

	_, _ = d.Clipboard().Read("text/plain")

	called := d.Called()
	if called.ClipboardRead {
		t.Error("ClipboardRead should not be set for unsupported clipboard")
	}
}

// ──────────────────────────────────────────────
// Scheduler with harness integration test
// ──────────────────────────────────────────────

func TestHarnessSchedulerIntegration(t *testing.T) {
	t.Parallel()
	h := NewHarnessWithFrameLoop(100, 100, 60)

	var frameCalled bool
	h.Scheduler.RequestFrame(func(now time.Time) {
		frameCalled = true
	})

	// Tick through the harness: clock advances, scheduler triggers callbacks.
	h.Tick(16 * time.Millisecond)

	if !frameCalled {
		t.Error("expected frame callback to execute during Tick")
	}

	// Verify the frame loop Tick would also work.
	h.FrameLoop.Tick(h.Clock.Now())
}

// ──────────────────────────────────────────────
// CommandHarness config validation edge cases
// ──────────────────────────────────────────────

func TestCommandHarnessMissingDependency(t *testing.T) {
	t.Parallel()
	app := &testApp{identity: core.AppBar}
	h := NewHarness(100, 100)

	// Create a config missing the scheduler.
	cfg := core.RuntimeConfig{
		App:         app,
		LaunchConfig: core.LaunchConfig{
			Width:  core.ParseSizeExpr("100", core.AxisWidth),
			Height: core.ParseSizeExpr("100", core.AxisHeight),
		},
		Driver: h.Driver,
		Clock:  h.Clock,
		// Scheduler is nil — should fail validation before side effects.
	}

	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected validation error for nil scheduler")
	}
}

func TestCommandHarnessMissingClock(t *testing.T) {
	t.Parallel()
	app := &testApp{identity: core.AppBar}
	h := NewHarness(100, 100)

	cfg := core.RuntimeConfig{
		App:         app,
		LaunchConfig: core.LaunchConfig{
			Width:  core.ParseSizeExpr("100", core.AxisWidth),
			Height: core.ParseSizeExpr("100", core.AxisHeight),
		},
		Driver:    h.Driver,
		Scheduler: h.Scheduler,
		// Clock is nil.
	}

	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected validation error for nil clock")
	}
}

// ──────────────────────────────────────────────
// Renderer RenderFrame support
// ──────────────────────────────────────────────

func TestRendererRecordRenderFrame(t *testing.T) {
	t.Parallel()
	r := NewRenderer()

	rf := render.RenderFrame{
		AppIdentity: "test",
		LogicalSize: render.Size{Width: 100, Height: 100},
		DrawOps: []render.DrawOp{
			{Kind: render.KindView, Z: 0},
		},
		Dirty: true,
	}

	r.RecordRenderFrame(rf)

	if r.FrameCount() != 1 {
		t.Fatalf("expected 1 frame, got %d", r.FrameCount())
	}

	last := r.LastRenderFrame()
	if last.AppIdentity != "test" {
		t.Errorf("AppIdentity: want %q, got %q", "test", last.AppIdentity)
	}
	if len(last.DrawOps) != 1 {
		t.Errorf("DrawOps count: want 1, got %d", len(last.DrawOps))
	}
}

// ──────────────────────────────────────────────
// RecordFrameMetrics test
// ──────────────────────────────────────────────

func TestRecordFrameMetrics(t *testing.T) {
	t.Parallel()
	m := core.Metrics{
		Frames: []core.FrameInfo{},
	}

	info := core.FrameInfo{
		Start:       time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		End:         time.Date(2026, 1, 1, 0, 0, 0, 16000000, time.UTC),
		Total:       16 * time.Millisecond,
		CPUDuration: 1 * time.Millisecond,
	}

	m = RecordFrameMetrics(m, info)
	if len(m.Frames) != 1 {
		t.Fatalf("expected 1 frame, got %d", len(m.Frames))
	}
	if m.MinFrameTime != 16*time.Millisecond {
		t.Errorf("MinFrameTime: want 16ms, got %v", m.MinFrameTime)
	}
	if m.MaxFrameTime != 16*time.Millisecond {
		t.Errorf("MaxFrameTime: want 16ms, got %v", m.MaxFrameTime)
	}
}

// ──────────────────────────────────────────────
// AssertDroppedCount test
// ──────────────────────────────────────────────

func TestAssertDroppedCount(t *testing.T) {
	t.Parallel()
	clk := NewClock()
	rt := core.NewRuntime(clk, 60)

	if err := AssertDroppedCount(rt, 0); err != nil {
		t.Errorf("expected no error for 0 dropped, got: %v", err)
	}
	if err := AssertDroppedCount(rt, 1); err == nil {
		t.Error("expected error for mismatched dropped count")
	}
}

// ──────────────────────────────────────────────
// Harness RunConfig test
// ──────────────────────────────────────────────

func TestHarnessRunConfig(t *testing.T) {
	t.Parallel()
	h := NewHarness(640, 480)
	app := &testApp{identity: core.AppBar}

	cfg := h.RunConfig(app, false)

	if cfg.App != app {
		t.Error("RunConfig.App mismatch")
	}
	if cfg.Driver != h.Driver {
		t.Error("RunConfig.Driver mismatch")
	}
	if cfg.Scheduler != h.Scheduler {
		t.Error("RunConfig.Scheduler mismatch")
	}
	if cfg.Clock != h.Clock {
		t.Error("RunConfig.Clock mismatch")
	}
	if cfg.LaunchConfig.Mode != core.ModeHeadless {
		t.Errorf("LaunchConfig.Mode: want %v, got %v", core.ModeHeadless, cfg.LaunchConfig.Mode)
	}
	if cfg.LaunchConfig.Snapshot {
		t.Error("expected Snapshot=false")
	}

	// Validate should pass with the pre-resolved sizes.
	if err := cfg.Validate(); err != nil {
		t.Errorf("unexpected validation error: %v", err)
	}
}

func TestHarnessRunConfigWithSnapshot(t *testing.T) {
	t.Parallel()
	h := NewHarness(640, 480)
	app := &testApp{identity: core.AppSample}

	cfg := h.RunConfig(app, true)

	if !cfg.LaunchConfig.Snapshot {
		t.Error("expected Snapshot=true")
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("unexpected validation error: %v", err)
	}
}
