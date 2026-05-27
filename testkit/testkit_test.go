package testkit

import (
	"testing"
	"time"

	"toolkit/core"
	"toolkit/render"
)

// ──────────────────────────────────────────────
// Clock tests
// ──────────────────────────────────────────────

func TestClockManualTick(t *testing.T) {
	t.Parallel()
	clk := NewClock()

	// Zero time initially.
	if !clk.Now().IsZero() {
		t.Errorf("expected zero time, got %v", clk.Now())
	}

	// Advance by 10ms.
	clk.Advance(10 * time.Millisecond)
	// Measure elapsed from start to confirm advance worked.
	start := time.Time{}
	if elapsed := clk.Now().Sub(start); elapsed != 10*time.Millisecond {
		t.Errorf("expected elapsed 10ms, got %v", elapsed)
	}

	// Since reports correctly.
	before := clk.Now()
	clk.Advance(5 * time.Millisecond)
	if clk.Since(before) != 5*time.Millisecond {
		t.Errorf("Since: want 5ms, got %v", clk.Since(before))
	}
}

func TestClockNewClockAt(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 5, 26, 12, 0, 0, 0, time.UTC)
	clk := NewClockAt(base)
	if !clk.Now().Equal(base) {
		t.Errorf("expected %v, got %v", base, clk.Now())
	}
}

func TestClockAdvanceNegativeClamped(t *testing.T) {
	t.Parallel()
	clk := NewClock()
	clk.Advance(-10 * time.Millisecond)
	if !clk.Now().IsZero() {
		t.Errorf("expected zero time after negative advance, got %v", clk.Now())
	}
}

func TestClockSetAbsolute(t *testing.T) {
	t.Parallel()
	clk := NewClock()
	t1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clk.Set(t1)
	if !clk.Now().Equal(t1) {
		t.Errorf("expected %v, got %v", t1, clk.Now())
	}
}

// ──────────────────────────────────────────────
// Driver tests
// ──────────────────────────────────────────────

func TestDriverInitAndClose(t *testing.T) {
	t.Parallel()
	d := NewDriver(800, 600)

	target, err := d.Init()
	if err != nil {
		t.Fatalf("Init: unexpected error: %v", err)
	}
	if target == nil {
		t.Fatal("Init: expected non-nil target")
	}

	// Size should match what we configured.
	w, h := d.Size()
	if w != 800 || h != 600 {
		t.Errorf("Size: want (800,600), got (%d,%d)", w, h)
	}

	if err := d.Close(); err != nil {
		t.Errorf("Close: unexpected error: %v", err)
	}

	called := d.Called()
	if !called.Init {
		t.Error("expected Init to be called")
	}
	if !called.Close {
		t.Error("expected Close to be called")
	}
}

func TestDriverPollAndPresent(t *testing.T) {
	t.Parallel()
	d := NewDriver(640, 480)

	if err := d.Poll(); err != nil {
		t.Errorf("Poll: unexpected error: %v", err)
	}
	if err := d.Present(); err != nil {
		t.Errorf("Present: unexpected error: %v", err)
	}

	called := d.Called()
	if !called.Poll {
		t.Error("expected Poll to be called")
	}
	if !called.Present {
		t.Error("expected Present to be called")
	}
}

func TestDriverQueueAndRecordEvents(t *testing.T) {
	t.Parallel()
	d := NewDriver(100, 100)

	d.QueueEvent(core.Event{Type: core.EventClick})
	d.QueueEvent(core.Event{Type: core.EventKeyDown})
	d.QueueEvent(core.Event{Type: core.EventPointer})

	evts := d.RecordedEvents()
	if len(evts) != 3 {
		t.Fatalf("expected 3 events, got %d", len(evts))
	}
	if evts[0].Type != core.EventClick {
		t.Errorf("event[0].Type: want %q, got %q", core.EventClick, evts[0].Type)
	}
	if evts[1].Type != core.EventKeyDown {
		t.Errorf("event[1].Type: want %q, got %q", core.EventKeyDown, evts[1].Type)
	}
	if evts[2].Type != core.EventPointer {
		t.Errorf("event[2].Type: want %q, got %q", core.EventPointer, evts[2].Type)
	}

	// After recording, queue should be empty.
	if remaining := d.RecordedEvents(); len(remaining) != 0 {
		t.Errorf("expected empty event queue after RecordedEvents, got %d events", len(remaining))
	}
}

func TestDriverReset(t *testing.T) {
	t.Parallel()
	d := NewDriver(800, 600)
	d.Init()
	d.Poll()
	d.Present()

	d.Reset()

	// After reset, no calls should be recorded.
	called := d.Called()
	if called.Init || called.Poll || called.Present || called.Close {
		t.Error("expected all call flags false after Reset")
	}

	// Event queue should be empty.
	if evts := d.RecordedEvents(); len(evts) != 0 {
		t.Errorf("expected empty event queue after Reset, got %d events", len(evts))
	}
}

func TestDriverErrorInjection(t *testing.T) {
	t.Parallel()
	d := NewDriver(100, 100)

	d.SetInitError(ErrTest)
	d.SetPollError(ErrTest)
	d.SetPresentError(ErrTest)

	_, err := d.Init()
	if err != ErrTest {
		t.Errorf("Init: want ErrTest, got %v", err)
	}

	if err := d.Poll(); err != ErrTest {
		t.Errorf("Poll: want ErrTest, got %v", err)
	}

	if err := d.Present(); err != ErrTest {
		t.Errorf("Present: want ErrTest, got %v", err)
	}
}

// ──────────────────────────────────────────────
// Renderer tests
// ──────────────────────────────────────────────

func TestRendererRecordsFrames(t *testing.T) {
	t.Parallel()
	r := NewRenderer()

	if r.FrameCount() != 0 {
		t.Errorf("expected 0 frames initially, got %d", r.FrameCount())
	}

	r.RecordFrame(render.Frame{Delta: 0.016})
	r.RecordFrame(render.Frame{Delta: 0.017})
	r.RecordFrame(render.Frame{Delta: 0.015})

	if r.FrameCount() != 3 {
		t.Fatalf("expected 3 frames, got %d", r.FrameCount())
	}

	// Check last frame.
	last := r.LastFrame()
	if last.Delta != 0.015 {
		t.Errorf("LastFrame.Delta: want 0.015, got %v", last.Delta)
	}

	// Check specific frame.
	f := r.Frames()[1]
	if f.Delta != 0.017 {
		t.Errorf("frames[1].Delta: want 0.017, got %v", f.Delta)
	}
}

func TestRendererReset(t *testing.T) {
	t.Parallel()
	r := NewRenderer()
	r.RecordFrame(render.Frame{Delta: 0.016})
	r.RecordFrame(render.Frame{Delta: 0.017})
	r.Reset()

	if r.FrameCount() != 0 {
		t.Errorf("expected 0 frames after Reset, got %d", r.FrameCount())
	}
	if r.LastFrame().Delta != 0 {
		t.Errorf("expected zero-value frame after Reset")
	}
}

func TestRendererFrameDrawOps(t *testing.T) {
	t.Parallel()
	r := NewRenderer()

	frame := render.Frame{
		Delta: 0.016,
		DrawOps: []render.DrawOp{
			{Kind: render.KindView, Z: 0},
			{Kind: render.KindText, Z: 1},
			{Kind: render.KindImage, Z: 2},
		},
	}
	r.RecordFrame(frame)

	ops := r.FrameDrawOps(0)
	if len(ops) != 3 {
		t.Fatalf("expected 3 draw ops, got %d", len(ops))
	}
	if ops[0] != "DrawOp{Kind:1,Z:0}" {
		t.Errorf("ops[0]: want %q, got %q", "DrawOp{Kind:1,Z:0}", ops[0])
	}
	if ops[1] != "DrawOp{Kind:2,Z:1}" {
		t.Errorf("ops[1]: want %q, got %q", "DrawOp{Kind:2,Z:1}", ops[1])
	}
	if ops[2] != "DrawOp{Kind:3,Z:2}" {
		t.Errorf("ops[2]: want %q, got %q", "DrawOp{Kind:3,Z:2}", ops[2])
	}

	// Out of range index returns nil.
	if ops := r.FrameDrawOps(99); ops != nil {
		t.Errorf("expected nil for out-of-range index, got %v", ops)
	}
	if ops := r.FrameDrawOps(-1); ops != nil {
		t.Errorf("expected nil for negative index, got %v", ops)
	}
}

func TestRendererAllDrawOps(t *testing.T) {
	t.Parallel()
	r := NewRenderer()

	r.RecordFrame(render.Frame{
		Delta: 0.016,
		DrawOps: []render.DrawOp{
			{Kind: render.KindView, Z: 0},
		},
	})
	r.RecordFrame(render.Frame{
		Delta: 0.017,
		DrawOps: []render.DrawOp{
			{Kind: render.KindText, Z: 1},
		},
	})

	all := r.AllDrawOps()
	if len(all) != 2 {
		t.Fatalf("expected 2 draw ops across frames, got %d", len(all))
	}
	if all[0] != "DrawOp{Kind:1,Z:0}" {
		t.Errorf("all[0]: want %q, got %q", "DrawOp{Kind:1,Z:0}", all[0])
	}
	if all[1] != "DrawOp{Kind:2,Z:1}" {
		t.Errorf("all[1]: want %q, got %q", "DrawOp{Kind:2,Z:1}", all[1])
	}
}

// ──────────────────────────────────────────────
// Snapshot tests
// ──────────────────────────────────────────────

func TestSnapshotTextSnapshot(t *testing.T) {
	t.Parallel()
	ts := core.TextSnapshot{Lines: []string{"hello", "world"}}
	if ts.String() != "hello\nworld" {
		t.Errorf("TextSnapshot.String: want %q, got %q", "hello\nworld", ts.String())
	}

	empty := core.TextSnapshot{}
	if empty.String() != "" {
		t.Errorf("empty TextSnapshot.String: want empty, got %q", empty.String())
	}
}

func TestSnapshotBuilder(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	rt := core.NewRuntime(NewClock(), 60)
	rt.MarkDirty()
	rt.BeginFrame()
	rt.EndFrame()

	snap := core.NewSnapshotBuilder(now).
		WithFocus(nil).
		WithSignals(core.SignalSnapshot{Name: "test", Value: "val"}).
		WithInputs(core.InputSnapshot{Text: "hi", Cursor: 2}).
		WithTexts([]string{"visible"}).
		WithDrawOps([]string{"View"}).
		WithDiagnostics(rt).
		Build()

	if snap.Time != now {
		t.Errorf("Time: want %v, got %v", now, snap.Time)
	}
	if snap.Focus.Focused != "<nil>" {
		t.Errorf("Focus: want %q, got %q", "<nil>", snap.Focus.Focused)
	}
	if len(snap.Signals) != 1 || snap.Signals[0].Name != "test" {
		t.Errorf("Signals: want [test], got %v", snap.Signals)
	}
	if snap.Inputs[0].Text != "hi" {
		t.Errorf("Inputs[0].Text: want %q, got %q", "hi", snap.Inputs[0].Text)
	}
	if snap.Texts.String() != "visible" {
		t.Errorf("Texts: want %q, got %q", "visible", snap.Texts.String())
	}
	if len(snap.DrawOps.Ops) != 1 || snap.DrawOps.Ops[0] != "View" {
		t.Errorf("DrawOps: want [View], got %v", snap.DrawOps.Ops)
	}
	if snap.Diagnostics.TotalFrames != 1 {
		t.Errorf("Diagnostics.TotalFrames: want 1, got %d", snap.Diagnostics.TotalFrames)
	}
}

func TestSnapshotEqual(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rt := core.NewRuntime(NewClock(), 60)
	rt.MarkDirty()
	rt.BeginFrame()
	rt.EndFrame()

	a := core.NewSnapshotBuilder(now).
		WithFocus(nil).
		WithSignals(core.SignalSnapshot{Name: "x", Value: "1"}).
		WithTexts([]string{"hello"}).
		WithDrawOps([]string{"View"}).
		WithDiagnostics(rt).
		Build()

	b := core.NewSnapshotBuilder(now).
		WithFocus(nil).
		WithSignals(core.SignalSnapshot{Name: "x", Value: "1"}).
		WithTexts([]string{"hello"}).
		WithDiagnostics(rt).
		Build()
	// b missing draw ops — should not be equal.
	b.DrawOps = core.DrawOpSnapshot{Ops: []string{"View"}}

	if !core.SnapshotEqual(a, b) {
		t.Error("expected Snapshots to be equal")
	}

	// Different text should be detected.
	c := a
	c.Texts = core.TextSnapshot{Lines: []string{"world"}}
	if core.SnapshotEqual(a, c) {
		t.Error("expected different text to make snapshots unequal")
	}
}

// ──────────────────────────────────────────────
// Diagnostics tests
// ──────────────────────────────────────────────

func TestDiagnosticsSnapshot(t *testing.T) {
	t.Parallel()
	clk := NewClock()
	rt := core.NewRuntime(clk, 60)

	rt.MarkDirty()
	rt.BeginFrame()
	rt.EndFrame()

	diag := NewDiagnostics(rt)
	snap := diag.Snapshot()
	if snap.TotalFrames != 1 {
		t.Errorf("TotalFrames: want 1, got %d", snap.TotalFrames)
	}
	if snap.FrameBudget != core.FrameBudget {
		t.Errorf("FrameBudget: want %v, got %v", core.FrameBudget, snap.FrameBudget)
	}
}

func TestDiagnosticsFormat(t *testing.T) {
	t.Parallel()
	rt := core.NewRuntime(NewClock(), 0)
	diag := NewDiagnostics(rt)
	s := diag.Format()
	if len(s) == 0 {
		t.Error("expected non-empty diagnostics string")
	}
}

func TestAssertFrameCount(t *testing.T) {
	t.Parallel()
	clk := NewClock()
	rt := core.NewRuntime(clk, 60)

	if err := AssertFrameCount(rt, 0); err != nil {
		t.Errorf("expected no error for 0 frames, got: %v", err)
	}

	rt.MarkDirty()
	rt.BeginFrame()
	rt.EndFrame()

	if err := AssertFrameCount(rt, 1); err != nil {
		t.Errorf("expected no error for 1 frame, got: %v", err)
	}
	if err := AssertFrameCount(rt, 0); err == nil {
		t.Error("expected error for mismatched frame count")
	}
}

// ──────────────────────────────────────────────
// Integration: fake adapter event-to-frame smoke test
// ──────────────────────────────────────────────

func TestFakeAdapterEventToFrameSmoke(t *testing.T) {
	t.Parallel()
	d := NewDriver(800, 600)
	r := NewRenderer()

	// Queue an event through the fake driver.
	d.QueueEvent(core.Event{Type: core.EventClick, Data: "click-data"})

	// Simulate a frame: poll events, do work, present.
	if err := d.Poll(); err != nil {
		t.Fatalf("Poll: %v", err)
	}

	// Record a frame as the renderer would.
	r.RecordFrame(render.Frame{
		Delta: 0.016,
		DrawOps: []render.DrawOp{
			{Kind: render.KindView, Z: 0},
			{Kind: render.KindText, Z: 1},
		},
	})

	if err := d.Present(); err != nil {
		t.Fatalf("Present: %v", err)
	}

	// Check poll/present were called.
	called := d.Called()
	if !called.Poll {
		t.Error("expected Poll to be called")
	}
	if !called.Present {
		t.Error("expected Present to be called")
	}

	// Check the queued event is consumed.
	evts := d.RecordedEvents()
	if len(evts) != 1 {
		t.Fatalf("expected 1 recorded event, got %d", len(evts))
	}
	if evts[0].Type != core.EventClick {
		t.Errorf("event type: want %q, got %q", core.EventClick, evts[0].Type)
	}

	// Check renderer captured the frame.
	if r.FrameCount() != 1 {
		t.Fatalf("expected 1 frame, got %d", r.FrameCount())
	}

	ops := r.FrameDrawOps(0)
	if len(ops) != 2 {
		t.Fatalf("expected 2 draw ops, got %d", len(ops))
	}
	if ops[0] != "DrawOp{Kind:1,Z:0}" {
		t.Errorf("ops[0]: want %q, got %q", "DrawOp{Kind:1,Z:0}", ops[0])
	}
	if ops[1] != "DrawOp{Kind:2,Z:1}" {
		t.Errorf("ops[1]: want %q, got %q", "DrawOp{Kind:2,Z:1}", ops[1])
	}
}

// ──────────────────────────────────────────────
// Clock + Runtime integration test
// ──────────────────────────────────────────────

func TestClockWithRuntime(t *testing.T) {
	t.Parallel()
	clk := NewClock()
	rt := core.NewRuntime(clk, 60) // 60 Hz → ~16.67ms min period

	// At t=0, lastFrame is zero. Since(lastFrame) = 0 < minPeriod.
	// First frame not allowed until we advance past minPeriod.

	// Advance 17ms to exceed the 16.67ms min period.
	clk.Advance(17 * time.Millisecond)
	rt.MarkDirty()
	if !rt.BeginFrame() {
		t.Fatal("expected BeginFrame to return true after advancing past minPeriod")
	}
	rt.EndFrame()

	if err := AssertFrameCount(rt, 1); err != nil {
		t.Fatal(err)
	}

	// Advance 5ms — under 60 Hz period, should not produce a frame.
	clk.Advance(5 * time.Millisecond)
	rt.MarkDirty()
	if rt.BeginFrame() {
		t.Fatal("expected BeginFrame to return false before minPeriod")
	}

	// Advance another 15ms — total 20ms since last frame, over the 16.67ms period.
	clk.Advance(15 * time.Millisecond)
	rt.MarkDirty()
	if !rt.BeginFrame() {
		t.Fatal("expected BeginFrame to return true after minPeriod")
	}
	rt.EndFrame()

	if err := AssertFrameCount(rt, 2); err != nil {
		t.Fatal(err)
	}
}

// ErrTest is used in tests that verify error injection.
// Defined here to avoid importing a shared test-only package.
var ErrTest = &errTest{}

type errTest struct{}

func (e *errTest) Error() string { return "test error" }
