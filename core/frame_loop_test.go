package core

import (
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// FrameLoop request-close and diagnostics tests
// ---------------------------------------------------------------------------

func TestFrameLoopRequestCloseStopsOnNextTick(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	// Request close before the first tick.
	fl.RequestClose()
	fl.Tick(fc.Now())

	// After close, the loop should be stopped.
	if !fl.stopped {
		t.Error("expected FrameLoop to be stopped after RequestClose")
	}
	// No work should have occurred.
	c := rt.Counters()
	if c.TotalFrames != 0 {
		t.Errorf("TotalFrames = %d, want 0 (no work after close)", c.TotalFrames)
	}
}

func TestFrameLoopRequestCloseDuringRunning(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	// Do one work frame.
	workCount := 0
	fl.OnFrame(func(now time.Time) {
		workCount++
	})
	rt.MarkDirty()
	fl.Tick(fc.Now())

	if workCount != 1 {
		t.Fatalf("onFrame called %d times, want 1", workCount)
	}

	// Request close, then tick again.
	fl.RequestClose()
	fl.Tick(fc.Now())

	if !fl.stopped {
		t.Error("expected FrameLoop stopped after RequestClose")
	}
	if workCount != 1 {
		t.Errorf("onFrame called %d times, want 1 (no more work after close)", workCount)
	}
}

func TestFrameLoopDiagnosticsHookSkippedFrame(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	var captured []FrameDiagnostics
	fl.SetDiagnosticsHook(func(diag FrameDiagnostics) {
		captured = append(captured, diag)
	})

	// One idle tick (no dirty).
	fl.Tick(fc.Now())

	if len(captured) != 1 {
		t.Fatalf("expected 1 diagnostic record, got %d", len(captured))
	}
	if captured[0].Rendered {
		t.Error("expected Rendered=false for idle frame")
	}
	if captured[0].SkippedReason != "clean" {
		t.Errorf("expected skipped reason 'clean', got %q", captured[0].SkippedReason)
	}
}

func TestFrameLoopSchedulesCaretBlinkFrameWhenDue(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}
	fl := NewFrameLoop(sched, rt, drv)
	fl.SetBlinkActiveFunc(func() bool { return true })

	frames := 0
	fl.OnFrame(func(now time.Time) { frames++ })

	fc.Advance(529 * time.Millisecond)
	fl.Tick(fc.Now())
	if frames != 0 {
		t.Fatalf("frames before blink due = %d, want 0", frames)
	}

	fc.Advance(time.Millisecond)
	fl.Tick(fc.Now())
	if frames != 1 {
		t.Fatalf("frames after blink due = %d, want 1", frames)
	}
	if rt.CursorBlinkVisible() {
		t.Fatal("CursorBlinkVisible() = true, want toggled false")
	}
}

func TestFrameLoopDoesNotScheduleCaretBlinkWithoutFocusedInput(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}
	fl := NewFrameLoop(sched, rt, drv)
	fl.SetBlinkActiveFunc(func() bool { return false })

	frames := 0
	fl.OnFrame(func(now time.Time) { frames++ })

	fc.Advance(530 * time.Millisecond)
	fl.Tick(fc.Now())
	if frames != 0 {
		t.Fatalf("frames with inactive blink = %d, want 0", frames)
	}
	if !rt.CursorBlinkVisible() {
		t.Fatal("CursorBlinkVisible() toggled without focused input")
	}
}

func TestFrameLoopDiagnosticsHookRenderedFrame(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	var captured []FrameDiagnostics
	fl.SetDiagnosticsHook(func(diag FrameDiagnostics) {
		captured = append(captured, diag)
	})

	// One dirty frame.
	rt.MarkDirty()
	fl.Tick(fc.Now())

	if len(captured) != 1 {
		t.Fatalf("expected 1 diagnostic record, got %d", len(captured))
	}
	if !captured[0].Rendered {
		t.Error("expected Rendered=true for dirty frame")
	}
	if captured[0].FrameIndex != 0 {
		t.Errorf("expected FrameIndex=0 (first frame), got %d", captured[0].FrameIndex)
	}
}

func TestFrameLoopRendersFollowUpWhenDirtyMarkedDuringFrame(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}
	fl := NewFrameLoop(sched, rt, drv)

	frames := 0
	fl.OnFrame(func(time.Time) {
		frames++
		if frames == 1 {
			rt.MarkDirty()
		}
	})

	rt.MarkDirty()
	fl.Tick(fc.Now())
	if frames != 1 {
		t.Fatalf("frames after first tick = %d, want 1", frames)
	}
	if !rt.IsDirty() || !rt.IsPending() {
		t.Fatal("dirty marked during frame must remain pending after EndFrame")
	}

	fl.Tick(fc.Now())
	if frames != 2 {
		t.Fatalf("frames after follow-up tick = %d, want 2", frames)
	}
}

func TestFrameLoopDiagnosticsHookMultipleFrames(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	var captured []FrameDiagnostics
	fl.SetDiagnosticsHook(func(diag FrameDiagnostics) {
		captured = append(captured, diag)
	})

	// Mix of dirty and idle ticks.
	rt.MarkDirty()
	fl.Tick(fc.Now()) // rendered
	fc.Advance(time.Millisecond)
	fl.Tick(fc.Now()) // idle
	fc.Advance(time.Millisecond)
	rt.MarkDirty()
	fl.Tick(fc.Now()) // rendered
	fc.Advance(time.Millisecond)
	fl.Tick(fc.Now()) // idle

	if len(captured) != 4 {
		t.Fatalf("expected 4 diagnostic records, got %d", len(captured))
	}

	// Check pattern: rendered, not rendered, rendered, not rendered.
	expected := []bool{true, false, true, false}
	for i, exp := range expected {
		if captured[i].Rendered != exp {
			t.Errorf("captured[%d].Rendered = %v, want %v", i, captured[i].Rendered, exp)
		}
	}
}

func TestFrameLoopDiagnosticsHookNilNoPanic(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	// Set nil hook (disable).
	fl.SetDiagnosticsHook(nil)

	// Should not panic on idle tick.
	fl.Tick(fc.Now())

	// Should not panic on dirty tick.
	rt.MarkDirty()
	fl.Tick(fc.Now())
}

func TestFrameLoopRequestCloseAfterStop(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	// Already stopped loop should handle RequestClose gracefully.
	fl.Stop()
	fl.RequestClose()

	// No panic expected.
	fl.Tick(fc.Now())
}

// ---------------------------------------------------------------------------
// Chan() drain tests
// ---------------------------------------------------------------------------

// chanDriver implements Driver with an injectable event channel.
type chanDriver struct {
	mockFrameDriver
	ch chan Event
}

func (d *chanDriver) Chan() <-chan Event { return d.ch }

// TestFrameLoopChanNil verifies that Tick handles nil Chan() without panic.
func TestFrameLoopChanNil(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &mockFrameDriver{} // Chan() returns nil
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	// Should not panic or block.
	fl.Tick(fc.Now())
}

// TestFrameLoopChanDrainNonBlocking verifies that Tick drains Chan()
// non-blockingly when events are queued.
func TestFrameLoopChanDrainNonBlocking(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &chanDriver{ch: make(chan Event, 10)}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	// Queue events on the async channel.
	drv.ch <- Event{Type: EventSelectionNotify}
	drv.ch <- Event{Type: EventSelectionNotify}

	// Tick should drain both events non-blockingly.
	fl.Tick(fc.Now())

	// Channel should be empty after drain.
	select {
	case <-drv.ch:
		t.Error("Chan() not drained by Tick")
	default:
		// Empty — expected.
	}
}

// TestFrameLoopChanDrainEmpty verifies Tick handles empty Chan() without issue.
func TestFrameLoopChanDrainEmpty(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &chanDriver{ch: make(chan Event, 10)}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	// Tick with empty channel should not block or panic.
	fl.Tick(fc.Now())
}

// TestFrameLoopChanDrainManyEvents verifies that many queued events are
// all drained in one tick.
func TestFrameLoopChanDrainManyEvents(t *testing.T) {
	t.Parallel()
	fc := &fakeClock{}
	rt := NewRuntime(fc, 0)
	drv := &chanDriver{ch: make(chan Event, 100)}
	sched := &mockScheduler{}

	fl := NewFrameLoop(sched, rt, drv)

	const count = 50
	for i := 0; i < count; i++ {
		drv.ch <- Event{Type: EventSelectionNotify}
	}

	fl.Tick(fc.Now())

	// All should be drained.
	select {
	case <-drv.ch:
		t.Error("Chan() not fully drained by Tick")
	default:
		// Empty — expected.
	}
}
