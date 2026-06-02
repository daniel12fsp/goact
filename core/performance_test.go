package core

import (
	"testing"
	"time"
)

// fakeClock implements Clock for deterministic testing.
// (Defined here rather than imported because runtime_test.go defines
// its own variant. This is a local duplicate for the performance test file.)

type perfClock struct {
	now time.Time
}

func (f *perfClock) Now() time.Time { return f.now }

func (f *perfClock) Since(t time.Time) time.Duration { return f.now.Sub(t) }

func (f *perfClock) Advance(d time.Duration) { f.now = f.now.Add(d) }

func TestIdleFramesStayZero(t *testing.T) {
	t.Parallel()
	// Fresh runtime, no work done → idle frames must be zero.
	rt := NewRuntime(&perfClock{}, 0)
	if rt.Counters().IdleFrames != 0 {
		t.Fatalf("expected IdleFrames=0 on fresh Runtime, got %d", rt.Counters().IdleFrames)
	}
}

func TestTotalFramesIncrementOnWork(t *testing.T) {
	t.Parallel()
	rt := NewRuntime(&perfClock{}, 0)

	rt.MarkDirty()
	rt.BeginFrame()
	rt.EndFrame()

	if rt.Counters().TotalFrames != 1 {
		t.Fatalf("expected TotalFrames=1 after one frame, got %d", rt.Counters().TotalFrames)
	}
}

func TestNoIdleFramesAfterWork(t *testing.T) {
	t.Parallel()
	rt := NewRuntime(&perfClock{}, 0)

	for i := 0; i < 10; i++ {
		rt.MarkDirty()
		if rt.BeginFrame() {
			rt.EndFrame()
		}
	}

	c := rt.Counters()
	if c.TotalFrames != 10 {
		t.Fatalf("expected TotalFrames=10, got %d", c.TotalFrames)
	}
	if c.IdleFrames != 0 {
		t.Fatalf("expected IdleFrames=0 when always dirty, got %d", c.IdleFrames)
	}
}

func TestIdleFramesRecordedWhenNotDirty(t *testing.T) {
	t.Parallel()
	rt := NewRuntime(&perfClock{}, 0)

	// BeginFrame without MarkDirty → idle.
	for i := 0; i < 5; i++ {
		rt.BeginFrame()
	}

	if rt.Counters().IdleFrames != 5 {
		t.Fatalf("expected IdleFrames=5 after 5 idle BeginFrame calls, got %d", rt.Counters().IdleFrames)
	}
	if rt.Counters().TotalFrames != 0 {
		t.Fatalf("expected TotalFrames=0 (no work), got %d", rt.Counters().TotalFrames)
	}
}

func TestIdleAndWorkCountersAreDisjoint(t *testing.T) {
	t.Parallel()
	rt := NewRuntime(&perfClock{}, 0)

	// 3 idle frames.
	for i := 0; i < 3; i++ {
		rt.BeginFrame()
	}

	// 2 work frames.
	for i := 0; i < 2; i++ {
		rt.MarkDirty()
		if rt.BeginFrame() {
			rt.EndFrame()
		}
	}

	// 2 more idle frames.
	for i := 0; i < 2; i++ {
		rt.BeginFrame()
	}

	c := rt.Counters()
	if c.TotalFrames != 2 {
		t.Fatalf("expected TotalFrames=2, got %d", c.TotalFrames)
	}
	if c.IdleFrames != 5 {
		t.Fatalf("expected IdleFrames=5, got %d", c.IdleFrames)
	}
}

func TestResetBringsCountersToZero(t *testing.T) {
	t.Parallel()
	rt := NewRuntime(&perfClock{}, 0)

	rt.MarkDirty()
	rt.BeginFrame()
	rt.EndFrame()
	rt.BeginFrame() // idle
	rt.BeginFrame() // idle

	rt.Reset()

	c := rt.Counters()
	if !c.Zero() {
		t.Fatalf("expected all counters zero after Reset, got TotalFrames=%d IdleFrames=%d SkippedDraws=%d DroppedFrames=%d",
			c.TotalFrames, c.IdleFrames, c.SkippedDraws, c.DroppedFrames)
	}
}

func TestSkippedDrawsAndDroppedFrames(t *testing.T) {
	t.Parallel()
	rt := NewRuntime(&perfClock{}, 0)

	// Record counters directly.
	rt.counters.RecordSkippedDraw()
	rt.counters.RecordSkippedDraw()
	rt.counters.RecordDroppedFrame()

	c := rt.Counters()
	if c.SkippedDraws != 2 {
		t.Fatalf("expected SkippedDraws=2, got %d", c.SkippedDraws)
	}
	if c.DroppedFrames != 1 {
		t.Fatalf("expected DroppedFrames=1, got %d", c.DroppedFrames)
	}
}

// ---------------------------------------------------------------------------
// FrameLoop no-unnecessary-frame-work tests
// ---------------------------------------------------------------------------

// mockScheduler implements Scheduler for FrameLoop testing.
type mockScheduler struct {
	running bool
	cb      func(now time.Time)
}

func (s *mockScheduler) RequestFrame(fn func(now time.Time)) { s.cb = fn }
func (s *mockScheduler) CancelFrame(fn func(now time.Time)) {
	if s.cb != nil && &s.cb != &fn {
	}
}
func (s *mockScheduler) Run() error {
	s.running = true
	return nil
}
func (s *mockScheduler) Stop() { s.running = false }

// mockFrameDriver implements Driver for FrameLoop testing.
type mockFrameDriver struct {
	pollCalled    int
	presentCalled int
	lastImageW    int
	lastImageH    int
	lastImagePix  []byte
}

func (d *mockFrameDriver) Init(config WindowConfig) (Target, error) { return nil, nil }
func (d *mockFrameDriver) Poll() ([]Event, error) {
	d.pollCalled++
	return nil, nil
}
func (d *mockFrameDriver) Present() error {
	d.presentCalled++
	return nil
}
func (d *mockFrameDriver) Size() (int, int)                             { return 100, 100 }
func (d *mockFrameDriver) Close() error                                 { return nil }
func (d *mockFrameDriver) SetCursor(shape CursorShape) error            { return nil }
func (d *mockFrameDriver) Clipboard() Clipboard                         { return nil }
func (d *mockFrameDriver) CreateImage(data ImageData) (ImageRef, error) { return nil, nil }
func (d *mockFrameDriver) Chan() <-chan Event                           { return nil }
func (d *mockFrameDriver) Diagnostics() Metrics                         { return Metrics{} }
func (d *mockFrameDriver) SetDPI(x, y float64)                          {}
func (d *mockFrameDriver) SetCursorPosition(x, y int)                   {}
func (d *mockFrameDriver) Image() (width, height int, pixels []byte) {
	return d.lastImageW, d.lastImageH, d.lastImagePix
}

func TestFrameLoopNoWorkWhenNotDirty(t *testing.T) {
	t.Parallel()
	fc := &perfClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	onFrameCalled := false
	fl.OnFrame(func(now time.Time) {
		onFrameCalled = true
	})

	// Tick without any MarkDirty → BeginFrame returns false → onFrame skipped.
	fl.Tick(fc.Now())

	if onFrameCalled {
		t.Error("onFrame was called for an idle frame — should be skipped")
	}
	if drv.presentCalled > 0 {
		t.Error("Present called for idle frame — should be skipped")
	}
	// Poll is always called regardless of dirty state.
	if drv.pollCalled != 1 {
		t.Errorf("Poll called %d times, want 1", drv.pollCalled)
	}

	// Idle frame should be recorded.
	c := rt.Counters()
	if c.IdleFrames != 1 {
		t.Errorf("IdleFrames = %d, want 1", c.IdleFrames)
	}
}

func TestFrameLoopWorkWhenDirty(t *testing.T) {
	t.Parallel()
	fc := &perfClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	onFrameCalled := false
	fl.OnFrame(func(now time.Time) {
		onFrameCalled = true
	})

	// Mark dirty and tick → should do work.
	rt.MarkDirty()
	fl.Tick(fc.Now())

	if !onFrameCalled {
		t.Error("onFrame not called when dirty — should process frame")
	}
	if drv.presentCalled != 1 {
		t.Errorf("Present called %d times, want 1", drv.presentCalled)
	}

	c := rt.Counters()
	if c.TotalFrames != 1 {
		t.Errorf("TotalFrames = %d, want 1", c.TotalFrames)
	}
	if c.IdleFrames != 0 {
		t.Errorf("IdleFrames = %d, want 0", c.IdleFrames)
	}
}

func TestFrameLoopIdleAfterWorkCompletes(t *testing.T) {
	t.Parallel()
	fc := &perfClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	workCount := 0
	fl.OnFrame(func(now time.Time) {
		workCount++
	})

	// Work frame.
	rt.MarkDirty()
	fl.Tick(fc.Now())

	// Idle frame (no MarkDirty between ticks).
	fl.Tick(fc.Now())

	if workCount != 1 {
		t.Errorf("onFrame called %d times, want 1", workCount)
	}

	c := rt.Counters()
	if c.TotalFrames != 1 {
		t.Errorf("TotalFrames = %d, want 1", c.TotalFrames)
	}
	if c.IdleFrames != 1 {
		t.Errorf("IdleFrames = %d, want 1", c.IdleFrames)
	}
}

func TestFrameLoopMultipleDirtyTicks(t *testing.T) {
	t.Parallel()
	fc := &perfClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	workCount := 0
	fl.OnFrame(func(now time.Time) {
		workCount++
	})

	// Three work frames, each with MarkDirty.
	for i := 0; i < 3; i++ {
		rt.MarkDirty()
		fl.Tick(fc.Now())
		fc.Advance(time.Millisecond)
	}

	if workCount != 3 {
		t.Errorf("onFrame called %d times, want 3", workCount)
	}
	if drv.presentCalled != 3 {
		t.Errorf("Present called %d times, want 3", drv.presentCalled)
	}

	c := rt.Counters()
	if c.TotalFrames != 3 {
		t.Errorf("TotalFrames = %d, want 3", c.TotalFrames)
	}
}

func TestFrameLoopOnFrameNotSet(t *testing.T) {
	t.Parallel()
	fc := &perfClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)
	// No OnFrame set — should not panic.

	rt.MarkDirty()
	fl.Tick(fc.Now())

	if drv.presentCalled != 1 {
		t.Errorf("Present called %d times, want 1", drv.presentCalled)
	}
}

func TestFrameLoopPollAlwaysCalled(t *testing.T) {
	t.Parallel()
	fc := &perfClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	// Multiple ticks, some dirty, some not.
	fl.Tick(fc.Now()) // idle
	fc.Advance(time.Millisecond)
	rt.MarkDirty()
	fl.Tick(fc.Now()) // work
	fc.Advance(time.Millisecond)
	fl.Tick(fc.Now()) // idle

	// Poll called on every tick.
	if drv.pollCalled != 3 {
		t.Errorf("Poll called %d times, want 3 (every tick)", drv.pollCalled)
	}
}

// ---------------------------------------------------------------------------
// Budget / Metrics guard tests
// ---------------------------------------------------------------------------

func TestMetricsDroppedFramesOverBudget(t *testing.T) {
	t.Parallel()
	frames := []FrameInfo{
		{Total: FrameBudget - time.Millisecond},   // within budget
		{Total: FrameBudget + time.Millisecond},   // over budget → dropped
		{Total: FrameBudget + 2*time.Millisecond}, // over budget → dropped
		{Total: FrameBudget - 2*time.Millisecond}, // within budget
	}
	m := MetricsFromFrames(frames)
	if m.DroppedFrames != 2 {
		t.Errorf("DroppedFrames = %d, want 2", m.DroppedFrames)
	}
}

func TestMetricsAllOnBudget(t *testing.T) {
	t.Parallel()
	frames := []FrameInfo{
		{Total: FrameBudget - 5*time.Millisecond},
		{Total: FrameBudget - 3*time.Millisecond},
		{Total: FrameBudget},
	}
	m := MetricsFromFrames(frames)
	if m.DroppedFrames != 0 {
		t.Errorf("DroppedFrames = %d, want 0 (all within budget)", m.DroppedFrames)
	}
}

func TestMetricsAllOverBudget(t *testing.T) {
	t.Parallel()
	frames := []FrameInfo{
		{Total: FrameBudget + 10*time.Millisecond},
		{Total: FrameBudget + 20*time.Millisecond},
		{Total: FrameBudget + 30*time.Millisecond},
	}
	m := MetricsFromFrames(frames)
	if m.DroppedFrames != 3 {
		t.Errorf("DroppedFrames = %d, want 3 (all over budget)", m.DroppedFrames)
	}
	// Also verify min/max/avg are set.
	if m.MinFrameTime != FrameBudget+10*time.Millisecond {
		t.Errorf("MinFrameTime = %v, want %v", m.MinFrameTime, FrameBudget+10*time.Millisecond)
	}
	if m.MaxFrameTime != FrameBudget+30*time.Millisecond {
		t.Errorf("MaxFrameTime = %v, want %v", m.MaxFrameTime, FrameBudget+30*time.Millisecond)
	}
}

func TestMetricsFrameTimesBoundaries(t *testing.T) {
	t.Parallel()
	// Test boundary conditions: exactly at budget and exactly 1ns over.
	frames := []FrameInfo{
		{Total: FrameBudget},                   // exactly at budget → not dropped
		{Total: FrameBudget + time.Nanosecond}, // 1ns over → dropped
	}
	m := MetricsFromFrames(frames)
	if m.DroppedFrames != 1 {
		t.Errorf("DroppedFrames = %d, want 1 (one frame 1ns over budget)", m.DroppedFrames)
	}
	if m.MinFrameTime != FrameBudget {
		t.Errorf("MinFrameTime = %v, want %v", m.MinFrameTime, FrameBudget)
	}
	if m.MaxFrameTime != FrameBudget+time.Nanosecond {
		t.Errorf("MaxFrameTime = %v, want %v", m.MaxFrameTime, FrameBudget+time.Nanosecond)
	}
}

func TestFrameBudgetConstantBounds(t *testing.T) {
	t.Parallel()
	// FrameBudget must be 16.666...ms (100ms / 6).
	if FrameBudget != 16*time.Millisecond+time.Millisecond*2/3 {
		t.Errorf("FrameBudget = %v, want ~16.666ms", FrameBudget)
	}
	// Verify the exact value: 100ms / 6.
	if FrameBudget != 100*time.Millisecond/6 {
		t.Errorf("FrameBudget = %v, want 100ms/6", FrameBudget)
	}
}

// ---------------------------------------------------------------------------
// FrameLoop diagnostics performance integration
// ---------------------------------------------------------------------------

func TestFrameLoopDiagnosticsRecordsIdleAndRendered(t *testing.T) {
	t.Parallel()
	fc := &perfClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	var totalDiagnostics int
	fl.SetDiagnosticsHook(func(diag FrameDiagnostics) {
		totalDiagnostics++
	})

	// 3 idle ticks, 2 dirty ticks.
	fl.Tick(fc.Now()) // idle
	fc.Advance(time.Millisecond)
	fl.Tick(fc.Now()) // idle
	fc.Advance(time.Millisecond)
	rt.MarkDirty()
	fl.Tick(fc.Now()) // rendered
	fc.Advance(time.Millisecond)
	fl.Tick(fc.Now()) // idle
	fc.Advance(time.Millisecond)
	rt.MarkDirty()
	fl.Tick(fc.Now()) // rendered

	// Expect 5 diagnostics records (one per tick).
	if totalDiagnostics != 5 {
		t.Errorf("total diagnostics = %d, want 5", totalDiagnostics)
	}

	// Verify frame counters.
	c := rt.Counters()
	if c.TotalFrames != 2 {
		t.Errorf("TotalFrames = %d, want 2", c.TotalFrames)
	}
	if c.IdleFrames != 3 {
		t.Errorf("IdleFrames = %d, want 3", c.IdleFrames)
	}
}

func TestFrameLoopDiagnosticsFrameIndexMonotonic(t *testing.T) {
	t.Parallel()
	fc := &perfClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	var indices []int64
	fl.SetDiagnosticsHook(func(diag FrameDiagnostics) {
		indices = append(indices, diag.FrameIndex)
	})

	// Mix of idle and dirty ticks.
	fl.Tick(fc.Now()) // idle: idx=0
	fc.Advance(time.Millisecond)
	rt.MarkDirty()
	fl.Tick(fc.Now()) // rendered: idx=1
	fc.Advance(time.Millisecond)
	fl.Tick(fc.Now()) // idle: idx=2

	if len(indices) != 3 {
		t.Fatalf("expected 3 indices, got %d", len(indices))
	}

	// Indices should be monotonically increasing.
	for i := 1; i < len(indices); i++ {
		if indices[i] <= indices[i-1] {
			t.Errorf("index[%d]=%d <= index[%d]=%d (not monotonic)", i, indices[i], i-1, indices[i-1])
		}
	}
}

func TestFrameLoopDiagnosticsUIWorkDurationRecorded(t *testing.T) {
	t.Parallel()
	fc := &perfClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	var captured []FrameDiagnostics
	fl.SetDiagnosticsHook(func(diag FrameDiagnostics) {
		captured = append(captured, diag)
	})

	// Set onFrame to do some work that advances time.
	fl.OnFrame(func(now time.Time) {
		fc.Advance(2 * time.Millisecond)
	})

	rt.MarkDirty()
	fl.Tick(fc.Now())

	if len(captured) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(captured))
	}

	if !captured[0].Rendered {
		t.Error("expected Rendered=true")
	}
	// onFrame advanced the clock by 2ms, so UIWorkDuration should be ~2ms.
	if captured[0].UIWorkDuration != 2*time.Millisecond {
		t.Errorf("UIWorkDuration = %v, want 2ms", captured[0].UIWorkDuration)
	}
	// Total duration should be >= UIWorkDuration.
	if captured[0].TotalFrameDuration < captured[0].UIWorkDuration {
		t.Errorf("TotalFrameDuration (%v) < UIWorkDuration (%v)",
			captured[0].TotalFrameDuration, captured[0].UIWorkDuration)
	}
}

func TestFrameLoopDiagnosticsUIWorkDurationZeroWhenNoOnFrame(t *testing.T) {
	t.Parallel()
	fc := &perfClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	var captured []FrameDiagnostics
	fl.SetDiagnosticsHook(func(diag FrameDiagnostics) {
		captured = append(captured, diag)
	})

	// No OnFrame set.
	rt.MarkDirty()
	fl.Tick(fc.Now())

	if len(captured) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(captured))
	}

	if !captured[0].Rendered {
		t.Error("expected Rendered=true")
	}
	if captured[0].UIWorkDuration != 0 {
		t.Errorf("UIWorkDuration = %v, want 0 when no onFrame set", captured[0].UIWorkDuration)
	}
}

func TestFrameLoopDiagnosticsIdleHasTotalDuration(t *testing.T) {
	t.Parallel()
	fc := &perfClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	var captured []FrameDiagnostics
	fl.SetDiagnosticsHook(func(diag FrameDiagnostics) {
		captured = append(captured, diag)
	})

	// Idle tick with a clock at zero time.
	fl.Tick(fc.Now())

	if len(captured) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(captured))
	}

	if captured[0].Rendered {
		t.Error("expected Rendered=false for idle")
	}
	// Idle frames should have a total frame duration field set (>= 0).
	// With a zero-time clock that hasn't advanced, duration is 0.
	if captured[0].TotalFrameDuration < 0 {
		t.Errorf("TotalFrameDuration = %v, want >= 0 for idle tick", captured[0].TotalFrameDuration)
	}
	if captured[0].SkippedReason != "clean" {
		t.Errorf("SkippedReason = %q, want 'clean'", captured[0].SkippedReason)
	}
}

// ---------------------------------------------------------------------------
// FrameBudget constant tests
// ---------------------------------------------------------------------------

func TestFrameBudgetConstantIs100msOver6(t *testing.T) {
	t.Parallel()
	if FrameBudget != 100*time.Millisecond/6 {
		t.Errorf("FrameBudget = %v, want 100ms/6 = %v", FrameBudget, 100*time.Millisecond/6)
	}
}

func TestFrameBudgetIsApproximately16_67ms(t *testing.T) {
	t.Parallel()
	if FrameBudget < 16*time.Millisecond || FrameBudget > 17*time.Millisecond {
		t.Errorf("FrameBudget = %v, want ~16.67ms", FrameBudget)
	}
}

func TestFrameBudgetMeets60FPSRequirement(t *testing.T) {
	t.Parallel()
	frameInterval := time.Second / 60
	if FrameBudget > frameInterval {
		t.Errorf("FrameBudget (%v) exceeds 60 FPS frame interval (%v)", FrameBudget, frameInterval)
	}
}

func TestFrameBudgetUsedByFrameInfoOverBudget(t *testing.T) {
	t.Parallel()
	tests := []struct {
		total time.Duration
		want  bool
	}{
		{FrameBudget - time.Millisecond, false},
		{FrameBudget, false},
		{FrameBudget + time.Nanosecond, true},
		{FrameBudget + time.Millisecond, true},
	}
	for _, tt := range tests {
		fi := FrameInfo{Total: tt.total}
		if fi.OverBudget() != tt.want {
			t.Errorf("FrameInfo{Total=%v}.OverBudget() = %v, want %v", tt.total, fi.OverBudget(), tt.want)
		}
	}
}

func TestFrameBudgetCountersReset(t *testing.T) {
	t.Parallel()
	rt := NewRuntime(&perfClock{}, 0)

	rt.MarkDirty()
	rt.BeginFrame()
	rt.EndFrame()
	rt.BeginFrame() // idle

	rt.Reset()

	c := rt.Counters()
	if c.TotalFrames != 0 || c.IdleFrames != 0 || c.SkippedDraws != 0 || c.DroppedFrames != 0 {
		t.Errorf("expected all counters zero after Reset: TotalFrames=%d IdleFrames=%d SkippedDraws=%d DroppedFrames=%d",
			c.TotalFrames, c.IdleFrames, c.SkippedDraws, c.DroppedFrames)
	}
}

func TestFrameDiagnosticsJSONSchema(t *testing.T) {
	t.Parallel()
	diag := FrameDiagnostics{
		FrameIndex:         1,
		TotalFrameDuration: 16 * time.Millisecond,
		UIWorkDuration:     2 * time.Millisecond,
		Rendered:           true,
	}
	// Verify the struct has the expected fields.
	if diag.FrameIndex != 1 {
		t.Errorf("FrameIndex = %d, want 1", diag.FrameIndex)
	}
	if diag.TotalFrameDuration != 16*time.Millisecond {
		t.Errorf("TotalFrameDuration = %v, want 16ms", diag.TotalFrameDuration)
	}
	if diag.UIWorkDuration != 2*time.Millisecond {
		t.Errorf("UIWorkDuration = %v, want 2ms", diag.UIWorkDuration)
	}
	if !diag.Rendered {
		t.Error("Rendered = false, want true")
	}
}

func TestFrameDiagnosticsSkippedFrame(t *testing.T) {
	t.Parallel()
	diag := FrameDiagnostics{
		FrameIndex:    0,
		Rendered:      false,
		SkippedReason: "clean",
	}
	if diag.Rendered {
		t.Error("Rendered = true, want false for skipped frame")
	}
	if diag.SkippedReason != "clean" {
		t.Errorf("SkippedReason = %q, want 'clean'", diag.SkippedReason)
	}
}

func TestFrameCountersZeroOnNew(t *testing.T) {
	t.Parallel()
	rt := NewRuntime(&perfClock{}, 0)
	c := rt.Counters()
	if !c.Zero() {
		t.Errorf("expected zero counters on fresh Runtime: TotalFrames=%d IdleFrames=%d SkippedDraws=%d DroppedFrames=%d",
			c.TotalFrames, c.IdleFrames, c.SkippedDraws, c.DroppedFrames)
	}
}
