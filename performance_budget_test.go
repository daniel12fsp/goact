// Package toolkit_ui_test validates performance budgets: frame timing,
// FPS targets, unnecessary work avoidance, and frame loop efficiency.
package toolkit_ui_test

import (
	"testing"
	"time"

	"toolkit/core"
)

// ──────────────────────────────────────────────
// Frame budget constants
// ──────────────────────────────────────────────

// TestFrameBudget60FPS verifies the FrameBudget constant equals ~16.67ms.
func TestFrameBudget60FPS(t *testing.T) {
	t.Parallel()

	expected := time.Millisecond * 100 / 6 // 16.666… ms
	if core.FrameBudget != expected {
		t.Errorf("FrameBudget = %v, want %v", core.FrameBudget, expected)
	}

	// Verify it's approximately 16.67ms.
	if core.FrameBudget < 16*time.Millisecond || core.FrameBudget > 17*time.Millisecond {
		t.Errorf("FrameBudget out of expected range: %v", core.FrameBudget)
	}
}

// TestFrameBudgetSatisfies60FPS verifies FrameBudget meets 60 FPS requirement.
func TestFrameBudgetSatisfies60FPS(t *testing.T) {
	t.Parallel()

	// At 60 FPS, each frame has 16.666…ms total.
	// FrameBudget must be <= that value.
	frameInterval := time.Second / 60 // 16.666…ms
	if core.FrameBudget > frameInterval {
		t.Errorf("FrameBudget (%v) exceeds 60 FPS frame interval (%v)",
			core.FrameBudget, frameInterval)
	}
}

// ──────────────────────────────────────────────
// Frame budget — over-budget detection
// ──────────────────────────────────────────────

// TestOverBudgetDetection verifies that frames exceeding FrameBudget
// are correctly identified as over-budget.
func TestOverBudgetDetection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		total time.Duration
		want  bool
	}{
		{"under budget", core.FrameBudget - time.Millisecond, false},
		{"exactly budget", core.FrameBudget, false},
		{"1ns over budget", core.FrameBudget + time.Nanosecond, true},
		{"significantly over", core.FrameBudget + 10*time.Millisecond, true},
		{"zero duration", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fi := core.FrameInfo{Total: tt.total}
			if fi.OverBudget() != tt.want {
				t.Errorf("FrameInfo{Total=%v}.OverBudget() = %v, want %v",
					tt.total, fi.OverBudget(), tt.want)
			}
		})
	}
}

// TestMetricsDroppedFramesAllUnder verifies no dropped frames when all on budget.
func TestMetricsDroppedFramesAllUnder(t *testing.T) {
	t.Parallel()

	frames := []core.FrameInfo{
		{Total: core.FrameBudget - 5*time.Millisecond},
		{Total: core.FrameBudget - 3*time.Millisecond},
		{Total: core.FrameBudget},
	}
	m := core.MetricsFromFrames(frames)
	if m.DroppedFrames != 0 {
		t.Errorf("DroppedFrames = %d, want 0", m.DroppedFrames)
	}
}

// TestMetricsDroppedFramesMixed verifies correct dropped count for mixed frames.
func TestMetricsDroppedFramesMixed(t *testing.T) {
	t.Parallel()

	frames := []core.FrameInfo{
		{Total: core.FrameBudget - time.Millisecond},       // on budget
		{Total: core.FrameBudget + time.Millisecond},       // over
		{Total: core.FrameBudget + 2*time.Millisecond},     // over
		{Total: core.FrameBudget - 2*time.Millisecond},     // on budget
	}
	m := core.MetricsFromFrames(frames)
	if m.DroppedFrames != 2 {
		t.Errorf("DroppedFrames = %d, want 2", m.DroppedFrames)
	}
}

// TestMetricsDroppedFramesAllOver verifies all over-budget.
func TestMetricsDroppedFramesAllOver(t *testing.T) {
	t.Parallel()

	frames := []core.FrameInfo{
		{Total: core.FrameBudget + 10*time.Millisecond},
		{Total: core.FrameBudget + 20*time.Millisecond},
		{Total: core.FrameBudget + 30*time.Millisecond},
	}
	m := core.MetricsFromFrames(frames)
	if m.DroppedFrames != 3 {
		t.Errorf("DroppedFrames = %d, want 3", m.DroppedFrames)
	}
	if m.MinFrameTime != core.FrameBudget+10*time.Millisecond {
		t.Errorf("MinFrameTime = %v, want %v", m.MinFrameTime, core.FrameBudget+10*time.Millisecond)
	}
	if m.MaxFrameTime != core.FrameBudget+30*time.Millisecond {
		t.Errorf("MaxFrameTime = %v, want %v", m.MaxFrameTime, core.FrameBudget+30*time.Millisecond)
	}
}

// TestMetricsEmpty verifies empty frames list produces zero value metrics.
func TestMetricsEmpty(t *testing.T) {
	t.Parallel()

	m := core.MetricsFromFrames([]core.FrameInfo{})
	if m.DroppedFrames != 0 {
		t.Errorf("DroppedFrames = %d, want 0", m.DroppedFrames)
	}
}

// ──────────────────────────────────────────────
// Frame budget — min/max/avg timings
// ──────────────────────────────────────────────

// TestMetricsMinMaxAvg verifies min, max, and avg frame times.
func TestMetricsMinMaxAvg(t *testing.T) {
	t.Parallel()

	frames := []core.FrameInfo{
		{Total: 5 * time.Millisecond},
		{Total: 10 * time.Millisecond},
		{Total: 15 * time.Millisecond},
	}
	m := core.MetricsFromFrames(frames)

	if m.MinFrameTime != 5*time.Millisecond {
		t.Errorf("MinFrameTime = %v, want %v", m.MinFrameTime, 5*time.Millisecond)
	}
	if m.MaxFrameTime != 15*time.Millisecond {
		t.Errorf("MaxFrameTime = %v, want %v", m.MaxFrameTime, 15*time.Millisecond)
	}
	if m.AvgFrameTime != 10*time.Millisecond {
		t.Errorf("AvgFrameTime = %v, want %v", m.AvgFrameTime, 10*time.Millisecond)
	}
}

// ──────────────────────────────────────────────
// FrameCounters — no unnecessary work
// ──────────────────────────────────────────────

// TestFrameCountersZeroOnNew verifies fresh counters are zero.
func TestFrameCountersZeroOnNew(t *testing.T) {
	t.Parallel()

	clk := &deterministicClock{now: time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)}
	rt := core.NewRuntime(clk, 0)

	cs := rt.Counters()
	if !cs.Zero() {
		t.Errorf("expected zero counters on fresh Runtime: TotalFrames=%d IdleFrames=%d SkippedDraws=%d DroppedFrames=%d",
			cs.TotalFrames, cs.IdleFrames, cs.SkippedDraws, cs.DroppedFrames)
	}
}

// TestFrameCountersNoUnnecessaryWork verifies that idle frames don't
// produce work frames.
func TestFrameCountersNoUnnecessaryWork(t *testing.T) {
	t.Parallel()

	clk := &deterministicClock{now: time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)}
	rt := core.NewRuntime(clk, 0)

	// 5 idle BeginFrame calls without MarkDirty.
	for i := 0; i < 5; i++ {
		rt.BeginFrame()
	}

	cs := rt.Counters()
	if cs.TotalFrames != 0 {
		t.Errorf("TotalFrames = %d, want 0 (no work done)", cs.TotalFrames)
	}
	if cs.IdleFrames != 5 {
		t.Errorf("IdleFrames = %d, want 5", cs.IdleFrames)
	}
}

// TestFrameCountersWorkOnlyWhenDirty verifies work only happens after MarkDirty.
func TestFrameCountersWorkOnlyWhenDirty(t *testing.T) {
	t.Parallel()

	clk := &deterministicClock{now: time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)}
	rt := core.NewRuntime(clk, 0)

	// 3 idle, 3 work, 2 idle, 2 work.
	for i := 0; i < 3; i++ {
		rt.BeginFrame()
	}
	for i := 0; i < 3; i++ {
		rt.MarkDirty()
		if rt.BeginFrame() {
			rt.EndFrame()
		}
	}
	for i := 0; i < 2; i++ {
		rt.BeginFrame()
	}
	for i := 0; i < 2; i++ {
		rt.MarkDirty()
		if rt.BeginFrame() {
			rt.EndFrame()
		}
	}

	cs := rt.Counters()
	if cs.TotalFrames != 5 {
		t.Errorf("TotalFrames = %d, want 5", cs.TotalFrames)
	}
	if cs.IdleFrames != 5 {
		t.Errorf("IdleFrames = %d, want 5", cs.IdleFrames)
	}
}

// TestFrameCountersReset verifies Reset clears all counters.
func TestFrameCountersReset(t *testing.T) {
	t.Parallel()

	clk := &deterministicClock{now: time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)}
	rt := core.NewRuntime(clk, 0)

	rt.MarkDirty()
	rt.BeginFrame()
	rt.EndFrame()
	rt.BeginFrame() // idle

	rt.Reset()
	cs := rt.Counters()
	if !cs.Zero() {
		t.Errorf("expected zero counters after Reset: TotalFrames=%d", cs.TotalFrames)
	}
}

// ──────────────────────────────────────────────
// FrameLoop — no unnecessary UI work every frame
// ──────────────────────────────────────────────

// TestFrameLoopSkipsWorkWhenNotDirty verifies that the frame loop
// avoids calling onFrame when the runtime is clean.
func TestFrameLoopSkipsWorkWhenNotDirty(t *testing.T) {
	t.Parallel()

	clk := &deterministicClock{now: time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)}
	rt := core.NewRuntime(clk, 0)
	drv := &mockFrameDriverPerf{}
	sched := &mockSchedulerPerf{}

	fl := core.NewFrameLoop(sched, rt, drv)

	workCount := 0
	fl.OnFrame(func(now time.Time) {
		workCount++
	})

	// 3 idle ticks (no MarkDirty).
	fl.Tick(clk.Now())
	fl.Tick(clk.Now())
	fl.Tick(clk.Now())

	if workCount != 0 {
		t.Errorf("onFrame called %d times for idle ticks, want 0", workCount)
	}

	// Present should not be called for idle frames.
	if drv.presentC > 0 {
		t.Errorf("Present called %d times for idle ticks, want 0", drv.presentC)
	}
}

// TestFrameLoopDoesWorkWhenDirty verifies that dirty frames trigger work.
func TestFrameLoopDoesWorkWhenDirty(t *testing.T) {
	t.Parallel()

	clk := &deterministicClock{now: time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)}
	rt := core.NewRuntime(clk, 0)
	drv := &mockFrameDriverPerf{}
	sched := &mockSchedulerPerf{}

	fl := core.NewFrameLoop(sched, rt, drv)

	workCount := 0
	fl.OnFrame(func(now time.Time) {
		workCount++
	})

	rt.MarkDirty()
	fl.Tick(clk.Now())

	if workCount != 1 {
		t.Errorf("onFrame called %d times for dirty tick, want 1", workCount)
	}
	if drv.presentC != 1 {
		t.Errorf("Present called %d times, want 1", drv.presentC)
	}
}

// TestFrameLoopIdleAfterWorkCompletes verifies that after a dirty frame,
// idle frames are correctly skipped.
func TestFrameLoopIdleAfterWorkCompletes(t *testing.T) {
	t.Parallel()

	clk := &deterministicClock{now: time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)}
	rt := core.NewRuntime(clk, 0)
	drv := &mockFrameDriverPerf{}
	sched := &mockSchedulerPerf{}

	fl := core.NewFrameLoop(sched, rt, drv)

	workCount := 0
	fl.OnFrame(func(now time.Time) {
		workCount++
	})

	// Work frame.
	rt.MarkDirty()
	fl.Tick(clk.Now())

	// Idle frame.
	fl.Tick(clk.Now())

	if workCount != 1 {
		t.Errorf("onFrame called %d times, want 1", workCount)
	}

	cs := rt.Counters()
	if cs.TotalFrames != 1 {
		t.Errorf("TotalFrames = %d, want 1", cs.TotalFrames)
	}
	if cs.IdleFrames != 1 {
		t.Errorf("IdleFrames = %d, want 1", cs.IdleFrames)
	}
}

// TestFrameLoopPollAlwaysCalled verifies Poll is called every tick
// regardless of dirty state (events must not be lost).
func TestFrameLoopPollAlwaysCalled(t *testing.T) {
	t.Parallel()

	clk := &deterministicClock{now: time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)}
	drv := &mockFrameDriverPerf{}
	sched := &mockSchedulerPerf{}
	rt := core.NewRuntime(clk, 0)

	fl := core.NewFrameLoop(sched, rt, drv)

	// Idle, dirty, idle.
	fl.Tick(clk.Now())
	rt.MarkDirty()
	fl.Tick(clk.Now())
	fl.Tick(clk.Now())

	if drv.pollC != 3 {
		t.Errorf("Poll called %d times, want 3", drv.pollC)
	}
}

// ──────────────────────────────────────────────
// Frame diagnostics performance integration
// ──────────────────────────────────────────────

// TestFrameLoopDiagnosticsRecordsIdle verifies diagnostics capture idle frames.
func TestFrameLoopDiagnosticsRecordsIdle(t *testing.T) {
	t.Parallel()

	clk := &deterministicClock{now: time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)}
	rt := core.NewRuntime(clk, 0)
	drv := &mockFrameDriverPerf{}
	sched := &mockSchedulerPerf{}

	fl := core.NewFrameLoop(sched, rt, drv)

	var idleDiagnostics int
	fl.SetDiagnosticsHook(func(diag core.FrameDiagnostics) {
		if !diag.Rendered {
			idleDiagnostics++
		}
	})

	// 2 idle ticks.
	fl.Tick(clk.Now())
	fl.Tick(clk.Now())

	if idleDiagnostics != 2 {
		t.Errorf("idle diagnostics records = %d, want 2", idleDiagnostics)
	}
}

// TestFrameLoopDiagnosticsRenderedFrame verifies diagnostics capture rendered frames.
func TestFrameLoopDiagnosticsRenderedFrame(t *testing.T) {
	t.Parallel()

	clk := &deterministicClock{now: time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)}
	rt := core.NewRuntime(clk, 0)
	drv := &mockFrameDriverPerf{}
	sched := &mockSchedulerPerf{}

	fl := core.NewFrameLoop(sched, rt, drv)

	var renderedDiag *core.FrameDiagnostics
	fl.SetDiagnosticsHook(func(diag core.FrameDiagnostics) {
		if diag.Rendered {
			d := diag
			renderedDiag = &d
		}
	})

	rt.MarkDirty()
	fl.Tick(clk.Now())

	if renderedDiag == nil {
		t.Fatal("expected rendered diagnostic")
	}
	if renderedDiag.FrameIndex < 0 {
		t.Errorf("FrameIndex = %d, want >= 0", renderedDiag.FrameIndex)
	}
	if renderedDiag.TotalFrameDuration < 0 {
		t.Errorf("TotalFrameDuration = %v, want >= 0", renderedDiag.TotalFrameDuration)
	}
}

// ──────────────────────────────────────────────
// Deterministic clock for performance tests
// ──────────────────────────────────────────────

// deterministicClock implements core.Clock for performance tests.
type deterministicClock struct {
	now time.Time
}

func (c *deterministicClock) Now() time.Time                    { return c.now }
func (c *deterministicClock) Since(t time.Time) time.Duration   { return c.now.Sub(t) }
func (c *deterministicClock) Advance(d time.Duration)           { c.now = c.now.Add(d) }

// mockFrameDriverPerf implements core.Driver for frame loop perf tests.
type mockFrameDriverPerf struct {
	pollC    int
	presentC int
}

func (d *mockFrameDriverPerf) Init(config core.WindowConfig) (core.Target, error) { return nil, nil }
func (d *mockFrameDriverPerf) Poll() ([]core.Event, error)        { d.pollC++; return nil, nil }
func (d *mockFrameDriverPerf) Present() error                                      { d.presentC++; return nil }
func (d *mockFrameDriverPerf) Size() (int, int)                                    { return 100, 100 }
func (d *mockFrameDriverPerf) Close() error                                        { return nil }
func (d *mockFrameDriverPerf) SetCursor(shape core.CursorShape) error              { return nil }
func (d *mockFrameDriverPerf) Clipboard() core.Clipboard                           { return nil }
func (d *mockFrameDriverPerf) CreateImage(data core.ImageData) (core.ImageRef, error) { return nil, nil }
func (d *mockFrameDriverPerf) Chan() <-chan core.Event                            { return nil }
func (d *mockFrameDriverPerf) Diagnostics() core.Metrics                           { return core.Metrics{} }

// mockSchedulerPerf implements core.Scheduler for frame loop perf tests.
type mockSchedulerPerf struct {
	running bool
}

func (s *mockSchedulerPerf) RequestFrame(fn func(now time.Time)) {}
func (s *mockSchedulerPerf) CancelFrame(fn func(now time.Time))  {}
func (s *mockSchedulerPerf) Run() error                          { s.running = true; return nil }
func (s *mockSchedulerPerf) Stop()                               { s.running = false }
