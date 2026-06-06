package core

import (
	"testing"
	"time"
)

// fakeClock implements Clock for deterministic testing.
type fakeClock struct {
	now time.Time
}

func (f *fakeClock) Now() time.Time { return f.now }

func (f *fakeClock) Since(t time.Time) time.Duration { return f.now.Sub(t) }

func (f *fakeClock) Advance(d time.Duration) { f.now = f.now.Add(d) }

func TestRuntimeFreshCountersZero(t *testing.T) {
	t.Parallel()
	rt := NewRuntime(&fakeClock{}, 0)
	// No work → counters all zero.
	if !rt.Counters().Zero() {
		t.Errorf("expected zero counters on fresh Runtime, got %+v", rt.Counters())
	}
}

func TestRuntimeMarkDirtyReturnsPendingOnce(t *testing.T) {
	t.Parallel()
	rt := NewRuntime(&fakeClock{}, 0)

	// First MarkDirty should return true (triggers pending).
	if !rt.MarkDirty() {
		t.Error("expected first MarkDirty to return true")
	}
	if !rt.IsPending() {
		t.Error("expected IsPending after first MarkDirty")
	}
	if !rt.IsDirty() {
		t.Error("expected IsDirty after MarkDirty")
	}

	// Subsequent MarkDirty calls should return false (already pending).
	if rt.MarkDirty() {
		t.Error("expected second MarkDirty to return false (backpressure)")
	}
	if rt.MarkDirty() {
		t.Error("expected third MarkDirty to return false (backpressure)")
	}

	// Still pending.
	if !rt.IsPending() {
		t.Error("expected still pending")
	}
	if !rt.IsDirty() {
		t.Error("expected still dirty")
	}
}

func TestRuntimeBeginFrameConsumesCurrentDirty(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)

	rt.MarkDirty()
	if !rt.BeginFrame() {
		t.Fatal("expected BeginFrame to return true when dirty")
	}

	if rt.IsPending() {
		t.Error("expected pending cleared after BeginFrame")
	}
	if rt.IsDirty() {
		t.Error("expected current dirty consumed by BeginFrame")
	}

	rt.EndFrame()

	if rt.IsPending() {
		t.Error("expected pending cleared after EndFrame")
	}
	if rt.IsDirty() {
		t.Error("expected dirty still clear after EndFrame")
	}

	// Should have recorded one frame — verify via RuntimeSnapshot diagnostics.
	snap := NewSnapshotBuilder(fc.Now()).WithDiagnostics(rt).Build()
	if snap.Diagnostics.TotalFrames != 1 {
		t.Errorf("expected 1 frame via snapshot, got %d", snap.Diagnostics.TotalFrames)
	}
}

func TestRuntimeDirtyMarkedDuringFrameSurvivesEndFrame(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)

	rt.MarkDirty()
	if !rt.BeginFrame() {
		t.Fatal("expected first frame")
	}

	rt.MarkDirty()
	rt.EndFrame()

	if !rt.IsDirty() {
		t.Fatal("dirty set during frame must survive EndFrame")
	}
	if !rt.IsPending() {
		t.Fatal("dirty set during frame must schedule another frame")
	}
	if !rt.BeginFrame() {
		t.Fatal("expected follow-up frame")
	}
}

func TestRuntimeIdleFrameNoWork(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)

	// No dirty set → BeginFrame returns false.
	if rt.BeginFrame() {
		t.Error("expected BeginFrame to return false when not dirty")
	}

	// No frames should be recorded (idle is tracked separately) — verify via snapshot.
	snap := NewSnapshotBuilder(fc.Now()).WithDiagnostics(rt).Build()
	if snap.Diagnostics.TotalFrames != 0 {
		t.Errorf("expected 0 total frames via snapshot, got %d", snap.Diagnostics.TotalFrames)
	}
	if snap.Diagnostics.IdleFrames == 0 {
		t.Error("expected idle frame counted via snapshot")
	}
}

func TestRuntime30HzCapSuppressesExcessRedraws(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	// 30 Hz → ~33.33 ms minimum period.
	rt := NewRuntime(fc, 30)

	// Step at 8ms intervals for 100ms (13 steps).
	// At 30 Hz, ~3 frames should be allowed (at t=0ms, t=33ms, t=67ms, t=100ms).
	const step = 8 * time.Millisecond
	const steps = 13 // 104 ms total
	for i := 0; i < steps; i++ {
		rt.MarkDirty()
		if rt.BeginFrame() {
			rt.EndFrame()
		}
		fc.Advance(step)
	}

	// Verify frame count via RuntimeSnapshot diagnostics.
	snap := NewSnapshotBuilder(fc.Now()).WithDiagnostics(rt).Build()
	// At 30 Hz over 104ms: allowed frames at 0ms, 33ms, 67ms, 100ms → ~4 max.
	if snap.Diagnostics.TotalFrames > 5 {
		t.Errorf("expected ≤5 frames at 30 Hz over 104ms, got %d", snap.Diagnostics.TotalFrames)
	}
	if snap.Diagnostics.TotalFrames < 2 {
		t.Errorf("expected at least 2 frames at 30 Hz over 104ms, got %d", snap.Diagnostics.TotalFrames)
	}
}

func TestRuntimeUncappedEveryMarkDirtyFrames(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0) // uncapped

	for i := 0; i < 10; i++ {
		rt.MarkDirty()
		if rt.BeginFrame() {
			rt.EndFrame()
		}
		fc.Advance(time.Millisecond)
	}

	// Verify via RuntimeSnapshot diagnostics.
	snap := NewSnapshotBuilder(fc.Now()).WithDiagnostics(rt).Build()
	// Uncapped → every MarkDirty+BeginFrame should produce a frame.
	if snap.Diagnostics.TotalFrames != 10 {
		t.Errorf("expected 10 frames via snapshot (uncapped), got %d", snap.Diagnostics.TotalFrames)
	}
	if snap.Diagnostics.IdleFrames != 0 {
		t.Errorf("expected 0 idle frames via snapshot (uncapped), got %d", snap.Diagnostics.IdleFrames)
	}
}

func TestRuntimeSetMaxHzAtRuntime(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 1000) // practically uncapped

	// Switch to 10 Hz cap.
	rt.SetMaxHz(10)

	for i := 0; i < 10; i++ {
		rt.MarkDirty()
		if rt.BeginFrame() {
			rt.EndFrame()
		}
		fc.Advance(10 * time.Millisecond)
	}

	// Verify via RuntimeSnapshot diagnostics.
	snap := NewSnapshotBuilder(fc.Now()).WithDiagnostics(rt).Build()
	// 10 Hz = 100ms period. Over 100ms (10 steps × 10ms), at most 2 frames.
	if snap.Diagnostics.TotalFrames > 3 {
		t.Errorf("expected ≤3 frames via snapshot at 10 Hz, got %d", snap.Diagnostics.TotalFrames)
	}
}

func TestRuntimeReset(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 60)

	rt.MarkDirty()
	rt.BeginFrame()
	rt.EndFrame()
	rt.MarkDirty()
	rt.BeginFrame()
	rt.EndFrame()

	snap := NewSnapshotBuilder(fc.Now()).WithDiagnostics(rt).Build()
	if snap.Diagnostics.TotalFrames != 2 {
		t.Fatalf("expected 2 frames before reset, got %d", snap.Diagnostics.TotalFrames)
	}

	rt.Reset()

	if !rt.Counters().Zero() {
		t.Errorf("expected zero counters after Reset, got %+v", rt.Counters())
	}
	if rt.IsDirty() {
		t.Error("expected not dirty after Reset")
	}
	if rt.IsPending() {
		t.Error("expected not pending after Reset")
	}
}

// Test that MetricsFromFrames handles empty input.
// ---------------------------------------------------------------------------
// Lifecycle integration tests
// ---------------------------------------------------------------------------

func TestRuntimeLifecycleInitialState(t *testing.T) {
	t.Parallel()
	rt := NewRuntime(&fakeClock{}, 0)
	if state := rt.LifecycleState(); state != LifecycleNotStarted {
		t.Errorf("initial lifecycle state = %v, want %v", state, LifecycleNotStarted)
	}
}

func TestRuntimeLifecycleTransition(t *testing.T) {
	t.Parallel()
	rt := NewRuntime(&fakeClock{}, 0)
	lsm := rt.Lifecycle()

	state, err := lsm.Transition(LifecycleStartRequested)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state != LifecycleInitializing {
		t.Errorf("state = %v, want %v", state, LifecycleInitializing)
	}

	state, err = lsm.Transition(LifecycleInitSucceeded)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state != LifecycleRunning {
		t.Errorf("state = %v, want %v", state, LifecycleRunning)
	}
}

func TestRuntimeLifecycleReset(t *testing.T) {
	t.Parallel()
	rt := NewRuntime(&fakeClock{}, 0)
	lsm := rt.Lifecycle()
	_, _ = lsm.Transition(LifecycleStartRequested)
	_, _ = lsm.Transition(LifecycleInitSucceeded)

	rt.Reset()

	if state := rt.LifecycleState(); state != LifecycleNotStarted {
		t.Errorf("after Reset lifecycle state = %v, want %v", state, LifecycleNotStarted)
	}
}

func TestMetricsFromFramesEmpty(t *testing.T) {
	t.Parallel()
	m := MetricsFromFrames(nil)
	if len(m.Frames) != 0 {
		t.Error("expected empty frames slice")
	}
	if m.MinFrameTime != 0 || m.MaxFrameTime != 0 || m.AvgFrameTime != 0 {
		t.Error("expected zero timings for empty input")
	}
}

func TestMetricsFromFramesAggregates(t *testing.T) {
	t.Parallel()
	frames := []FrameInfo{
		{Total: 10 * time.Millisecond},
		{Total: 20 * time.Millisecond},
		{Total: 30 * time.Millisecond},
	}
	m := MetricsFromFrames(frames)
	if m.MinFrameTime != 10*time.Millisecond {
		t.Errorf("min: want 10ms, got %v", m.MinFrameTime)
	}
	if m.MaxFrameTime != 30*time.Millisecond {
		t.Errorf("max: want 30ms, got %v", m.MaxFrameTime)
	}
	if m.AvgFrameTime != 20*time.Millisecond {
		t.Errorf("avg: want 20ms, got %v", m.AvgFrameTime)
	}
}

// ---------------------------------------------------------------------------
// Cursor blink tests
// ---------------------------------------------------------------------------

func TestCursorBlink_StartsVisible(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	if !rt.CursorBlinkVisible() {
		t.Error("expected cursor blink to start visible")
	}
}

func TestCursorBlink_TogglesAfter530ms(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)

	// Advance 530ms at EndFrame -> toggles.
	fc.Advance(530 * time.Millisecond)
	rt.EndFrame()
	if rt.CursorBlinkVisible() {
		t.Error("expected cursor blink to toggle to hidden after 530ms")
	}

	// Advance another 530ms -> toggles back.
	fc.Advance(530 * time.Millisecond)
	rt.EndFrame()
	if !rt.CursorBlinkVisible() {
		t.Error("expected cursor blink to toggle back to visible after 1060ms")
	}
}

func TestCursorBlink_DoesNotToggleBefore530ms(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)

	// Advance only 100ms -> should not toggle.
	fc.Advance(100 * time.Millisecond)
	rt.EndFrame()
	if !rt.CursorBlinkVisible() {
		t.Error("expected cursor blink to stay visible after only 100ms")
	}

	// Advance 400ms (total 500ms from start) -> still under 530ms.
	fc.Advance(400 * time.Millisecond)
	rt.EndFrame()
	if !rt.CursorBlinkVisible() {
		t.Error("expected cursor blink to stay visible after 500ms total")
	}
}

func TestCursorBlink_ResetRestartsBlink(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)

	// Toggle once.
	fc.Advance(530 * time.Millisecond)
	rt.EndFrame()
	if rt.CursorBlinkVisible() {
		t.Fatal("expected blink to toggle to hidden")
	}

	// Reset should restore visible and restart the interval.
	rt.Reset()
	if !rt.CursorBlinkVisible() {
		t.Fatal("expected blink visible after Reset")
	}
	fc.Advance(529 * time.Millisecond)
	rt.EndFrame()
	if !rt.CursorBlinkVisible() {
		t.Fatal("expected blink to remain visible until a full interval after Reset")
	}
}

func TestCursorBlink_VisibleAfterNoTimePassed(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)

	// EndFrame with no time passed -> should not toggle.
	rt.EndFrame()
	if !rt.CursorBlinkVisible() {
		t.Error("expected blink visible with no time passed")
	}
}

func TestCursorBlink_ResetShowsCursorAndRestartsTimer(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)

	fc.Advance(530 * time.Millisecond)
	rt.EndFrame()
	if rt.CursorBlinkVisible() {
		t.Fatal("expected blink hidden before reset")
	}

	fc.Advance(100 * time.Millisecond)
	rt.ResetCursorBlink()
	if !rt.CursorBlinkVisible() {
		t.Fatal("expected blink visible after reset")
	}

	fc.Advance(529 * time.Millisecond)
	rt.EndFrame()
	if !rt.CursorBlinkVisible() {
		t.Fatal("expected blink to remain visible until a full interval after reset")
	}

	fc.Advance(time.Millisecond)
	rt.EndFrame()
	if rt.CursorBlinkVisible() {
		t.Fatal("expected blink hidden after a full interval from reset")
	}
}

func TestCursorBlinkDue_ReturnsFalseBefore530ms(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)

	// No time passed — not due.
	if rt.CursorBlinkDue() {
		t.Error("CursorBlinkDue should be false with no time passed")
	}

	fc.Advance(400 * time.Millisecond)
	if rt.CursorBlinkDue() {
		t.Error("CursorBlinkDue should be false before 530ms")
	}
}

func TestCursorBlinkDue_ReturnsTrueAfter530ms(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)

	fc.Advance(530 * time.Millisecond)
	if !rt.CursorBlinkDue() {
		t.Error("CursorBlinkDue should be true after 530ms")
	}
}

func TestCursorBlinkDue_ResetsAfterToggle(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)

	// Advance 530ms and EndFrame (toggles blink, resets timer).
	fc.Advance(530 * time.Millisecond)
	rt.EndFrame()

	// Immediately after toggle, should not be due.
	if rt.CursorBlinkDue() {
		t.Error("CursorBlinkDue should be false immediately after EndFrame")
	}

	// After another 530ms, due again.
	fc.Advance(530 * time.Millisecond)
	if !rt.CursorBlinkDue() {
		t.Error("CursorBlinkDue should be true after 530ms from last toggle")
	}
}

func TestCursorBlinkDue_SchedulingPattern(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)

	// Simulate the app loop pattern:
	// if HasFocusedInput && CursorBlinkDue -> MarkDirty -> BeginFrame -> EndFrame
	type step struct {
		advance     time.Duration
		expectDue   bool
		expectBlink bool
		runEndFrame bool
	}
	steps := []step{
		{0, false, true, false},
		{200 * time.Millisecond, false, true, false},
		{400 * time.Millisecond, true, false, true}, // 600ms total, due! toggle to hidden
		{200 * time.Millisecond, false, false, false},
		{400 * time.Millisecond, true, true, true}, // 600ms since toggle, due! toggle back visible
		{0, false, true, false},
	}

	for i, s := range steps {
		fc.Advance(s.advance)
		if got := rt.CursorBlinkDue(); got != s.expectDue {
			t.Errorf("step %d: CursorBlinkDue() = %v, want %v", i, got, s.expectDue)
		}
		if s.runEndFrame {
			rt.EndFrame()
		}
		if got := rt.CursorBlinkVisible(); got != s.expectBlink {
			t.Errorf("step %d: CursorBlinkVisible() = %v, want %v", i, got, s.expectBlink)
		}
	}
}
