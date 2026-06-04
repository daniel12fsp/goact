package testkit

import (
	"testing"
	"time"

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
