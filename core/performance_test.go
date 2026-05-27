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
