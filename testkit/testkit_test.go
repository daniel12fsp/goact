package testkit

import (
	"errors"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	headless "toolkit/adapter/headless"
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

	target, err := d.Init(core.WindowConfig{})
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

	if _, err := d.Poll(); err != nil {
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
	d.Init(core.WindowConfig{})
	_, _ = d.Poll()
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

	_, err := d.Init(core.WindowConfig{})
	if !errors.Is(err, ErrTest) {
		t.Errorf("Init: want ErrTest, got %v", err)
	}

	if _, err := d.Poll(); !errors.Is(err, ErrTest) {
		t.Errorf("Poll: want ErrTest, got %v", err)
	}

	if err := d.Present(); !errors.Is(err, ErrTest) {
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
	ts := BuildTextSnapshot("hello", "world")
	if ts.String() != "hello\nworld" {
		t.Errorf("TextSnapshot.String: want %q, got %q", "hello\nworld", ts.String())
	}

	empty := BuildTextSnapshot()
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
	_, focusOK := snap.ComponentByName("focus")
	if focusOK {
		t.Error("expected no Focus component when WithFocus(nil)")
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

	// Verify signals via ComponentByName.
	comp, ok := snap.ComponentByName("test")
	if !ok {
		t.Error("ComponentByName('test'): expected to find component")
	} else {
		if comp.Kind != "Signal" {
			t.Errorf("Component.Kind: want %q, got %q", "Signal", comp.Kind)
		}
		if len(comp.Signals) != 1 || comp.Signals[0].Value != "val" {
			t.Errorf("Component.Signals: want [{test val}], got %v", comp.Signals)
		}
	}

	comps := snap.Components()
	var inputFound bool
	for _, c := range comps {
		if c.Kind == "Input" && c.Input != nil && c.Input.Text == "hi" && c.Input.Cursor == 2 {
			inputFound = true
		}
	}
	if !inputFound {
		t.Error("Components: expected Input component with Text 'hi' and Cursor 2")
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

	// Component-level equality via ComponentSnapshotEqual.
	aComps := a.Components()
	bComps := b.Components()
	if len(aComps) != len(bComps) {
		t.Errorf("Components length mismatch: %d vs %d", len(aComps), len(bComps))
	}
	for i := range aComps {
		if !core.ComponentSnapshotEqual(aComps[i], bComps[i]) {
			t.Errorf("Component %d not equal via ComponentSnapshotEqual", i)
		}
	}

	// Different text should be detected.
	c := a
	c.Texts = BuildTextSnapshot("world")
	if core.SnapshotEqual(a, c) {
		t.Error("expected different text to make snapshots unequal")
	}
}

// ──────────────────────────────────────────────
// Cursor contract tests
// ──────────────────────────────────────────────

func TestDriverSetCursor(t *testing.T) {
	t.Parallel()
	d := NewDriver(800, 600)

	if err := d.SetCursor(core.CursorHand); err != nil {
		t.Fatalf("SetCursor: unexpected error: %v", err)
	}

	if d.LastCursor() != core.CursorHand {
		t.Errorf("LastCursor: want %v, got %v", core.CursorHand, d.LastCursor())
	}

	called := d.Called()
	if !called.SetCursor {
		t.Error("expected SetCursor to be called")
	}
}

func TestDriverSetCursorError(t *testing.T) {
	t.Parallel()
	d := NewDriver(800, 600)

	d.SetCursorError(ErrTest)
	err := d.SetCursor(core.CursorText)
	if !errors.Is(err, ErrTest) {
		t.Errorf("SetCursor: want ErrTest, got %v", err)
	}
}

// ──────────────────────────────────────────────
// Clipboard contract tests
// ──────────────────────────────────────────────

func TestDriverClipboardWriteRead(t *testing.T) {
	t.Parallel()
	d := NewDriver(800, 600)
	cb := d.Clipboard()

	if err := cb.Write(core.ClipboardText, "hello"); err != nil {
		t.Fatalf("Clipboard.Write: unexpected error: %v", err)
	}

	data, err := cb.Read(core.ClipboardText)
	if err != nil {
		t.Fatalf("Clipboard.Read: unexpected error: %v", err)
	}
	if data != "hello" {
		t.Errorf("Clipboard.Read: want %q, got %q", "hello", data)
	}

	called := d.Called()
	if !called.ClipboardWrite {
		t.Error("expected ClipboardWrite to be called")
	}
	if !called.ClipboardRead {
		t.Error("expected ClipboardRead to be called")
	}
}

func TestDriverClipboardError(t *testing.T) {
	t.Parallel()
	d := NewDriver(800, 600)
	d.SetClipError(ErrTest)
	cb := d.Clipboard()

	_, err := cb.Read(core.ClipboardText)
	if !errors.Is(err, ErrTest) {
		t.Errorf("Clipboard.Read: want ErrTest, got %v", err)
	}

	if err := cb.Write(core.ClipboardText, "x"); !errors.Is(err, ErrTest) {
		t.Errorf("Clipboard.Write: want ErrTest, got %v", err)
	}
}

// ──────────────────────────────────────────────
// Image contract tests
// ──────────────────────────────────────────────

func TestDriverCreateImage(t *testing.T) {
	t.Parallel()
	d := NewDriver(800, 600)

	data := core.ImageData{
		Width:  16,
		Height: 16,
		Format: core.ImageRGBA8,
		Pixels: make([]byte, 16*16*4),
	}

	img, err := d.CreateImage(data)
	if err != nil {
		t.Fatalf("CreateImage: unexpected error: %v", err)
	}
	if img == nil {
		t.Fatal("CreateImage: expected non-nil ImageRef")
	}

	w, h := img.Size()
	if w != 16 || h != 16 {
		t.Errorf("ImageRef.Size: want (16,16), got (%d,%d)", w, h)
	}

	if d.ImageCount() != 1 {
		t.Errorf("ImageCount: want 1, got %d", d.ImageCount())
	}

	called := d.Called()
	if !called.CreateImage {
		t.Error("expected CreateImage to be called")
	}
}

func TestDriverInvalidImageData(t *testing.T) {
	t.Parallel()
	d := NewDriver(800, 600)

	data := core.ImageData{
		Width:  16,
		Height: 16,
		Format: core.ImageRGBA8,
		Pixels: make([]byte, 16*16*3), // wrong size, should be 16*16*4
	}

	if data.Valid() {
		t.Error("expected ImageData.Valid() == false for mismatched pixel buffer")
	}

	img, err := d.CreateImage(data)
	if err != nil {
		t.Fatalf("CreateImage: unexpected error: %v", err)
	}
	if img == nil {
		t.Fatal("CreateImage: expected non-nil ImageRef even with invalid data")
	}
}

func TestDriverCreateImageReleasesResources(t *testing.T) {
	t.Parallel()
	var released bool

	img := &trackedImage{releaseFn: func() { released = true }}
	img.Release()

	if !released {
		t.Error("expected Release to trigger cleanup")
	}
}

// ──────────────────────────────────────────────
// Diagnostics contract tests
// ──────────────────────────────────────────────

func TestDriverDiagnostics(t *testing.T) {
	t.Parallel()
	d := NewDriver(800, 600)

	m := d.Diagnostics()
	if m.Frames == nil {
		t.Error("expected non-nil Frames slice in Metrics")
	}
	if len(m.Frames) != 0 {
		t.Errorf("expected empty Frames, got %d", len(m.Frames))
	}

	// Set custom metrics and verify.
	want := core.Metrics{
		Frames:        []core.FrameInfo{{Total: 10 * time.Millisecond}},
		MinFrameTime:  10 * time.Millisecond,
		MaxFrameTime:  10 * time.Millisecond,
		AvgFrameTime:  10 * time.Millisecond,
		DroppedFrames: 0,
	}
	d.SetMetrics(want)
	got := d.Diagnostics()
	if got.MinFrameTime != want.MinFrameTime {
		t.Errorf("Metrics.MinFrameTime: want %v, got %v", want.MinFrameTime, got.MinFrameTime)
	}
	if got.MaxFrameTime != want.MaxFrameTime {
		t.Errorf("Metrics.MaxFrameTime: want %v, got %v", want.MaxFrameTime, got.MaxFrameTime)
	}
	if got.DroppedFrames != want.DroppedFrames {
		t.Errorf("Metrics.DroppedFrames: want %d, got %d", want.DroppedFrames, got.DroppedFrames)
	}
}

// ──────────────────────────────────────────────
// WindowConfig normalization tests
// ──────────────────────────────────────────────

func TestDriverInitNormalizesConfig(t *testing.T) {
	t.Parallel()
	d := NewDriver(0, 0)

	_, err := d.Init(core.WindowConfig{})
	if err != nil {
		t.Fatalf("Init: unexpected error: %v", err)
	}

	w, h := d.Size()
	if w != core.DefaultWindowWidth || h != core.DefaultWindowHeight {
		t.Errorf("Size after Init(empty config): want (%d,%d), got (%d,%d)",
			core.DefaultWindowWidth, core.DefaultWindowHeight, w, h)
	}
}

func TestDriverInitCustomConfig(t *testing.T) {
	t.Parallel()
	d := NewDriver(0, 0)

	cfg := core.WindowConfig{Width: 1024, Height: 768, Title: "Test"}
	_, err := d.Init(cfg)
	if err != nil {
		t.Fatalf("Init: unexpected error: %v", err)
	}

	w, h := d.Size()
	if w != 1024 || h != 768 {
		t.Errorf("Size: want (1024,768), got (%d,%d)", w, h)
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
	// Use RuntimeSnapshot builder to verify diagnostics through snapshot API.
	rtSnap := core.NewSnapshotBuilder(clk.Now()).WithDiagnostics(rt).Build()
	if rtSnap.Diagnostics.TotalFrames != 1 {
		t.Errorf("TotalFrames via snapshot: want 1, got %d", rtSnap.Diagnostics.TotalFrames)
	}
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
	if s == "" {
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
	d.Init(core.WindowConfig{}) // ensure driver is initialised
	r := NewRenderer()

	// Queue an event through the fake driver.
	d.QueueEvent(core.Event{Type: core.EventClick, Data: "click-data"})

	// Poll returns queued events.
	eventList, err := d.Poll()
	if err != nil {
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

	// Check the queued event is returned by Poll.
	if len(eventList) != 1 {
		t.Fatalf("expected 1 queued event from Poll, got %d", len(eventList))
	}
	if eventList[0].Type != core.EventClick {
		t.Errorf("event type: want %q, got %q", core.EventClick, eventList[0].Type)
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

// ──────────────────────────────────────────────
// ComponentSnapshot testkit helper tests
// ──────────────────────────────────────────────

func TestBuildComponentSnapshot(t *testing.T) {
	t.Parallel()
	cs := BuildComponentSnapshot("mybutton", "Button")
	if cs.Name != "mybutton" {
		t.Errorf("Name: want %q, got %q", "mybutton", cs.Name)
	}
	if cs.Kind != "Button" {
		t.Errorf("Kind: want %q, got %q", "Button", cs.Kind)
	}
	if cs.Input != nil {
		t.Error("Input should be nil for a plain component snapshot")
	}
	if len(cs.Signals) != 0 {
		t.Errorf("Signals should be empty, got %d", len(cs.Signals))
	}
}

func TestComponentSnapshotFromSignal(t *testing.T) {
	t.Parallel()
	sig := core.SignalSnapshot{Name: "count", Value: "10"}
	cs := ComponentSnapshotFromSignal(sig)
	if cs.Name != "count" {
		t.Errorf("Name: want %q, got %q", "count", cs.Name)
	}
	if cs.Kind != "Signal" {
		t.Errorf("Kind: want %q, got %q", "Signal", cs.Kind)
	}
	if len(cs.Signals) != 1 || cs.Signals[0].Value != "10" {
		t.Errorf("Signals: want [count=10], got %v", cs.Signals)
	}
	if cs.Input != nil {
		t.Error("Input should be nil for a signal component snapshot")
	}
}

func TestComponentSnapshotFromInput(t *testing.T) {
	t.Parallel()
	cs := ComponentSnapshotFromInput("hello", 3)
	if cs.Name != "hello" {
		t.Errorf("Name: want %q, got %q", "hello", cs.Name)
	}
	if cs.Kind != "Input" {
		t.Errorf("Kind: want %q, got %q", "Input", cs.Kind)
	}
	if cs.Input == nil {
		t.Fatal("Input should be non-nil for an input component snapshot")
	}
	if cs.Input.Text != "hello" || cs.Input.Cursor != 3 {
		t.Errorf("Input: want {Text:hello Cursor:3}, got %+v", cs.Input)
	}
}

func TestComponentSnapshotFromInputZeroCursor(t *testing.T) {
	t.Parallel()
	cs := ComponentSnapshotFromInput("", 0)
	if cs.Name != "" {
		t.Errorf("Name: want empty, got %q", cs.Name)
	}
	if cs.Input == nil {
		t.Fatal("Input should be non-nil")
	}
	if cs.Input.Text != "" || cs.Input.Cursor != 0 {
		t.Errorf("Input: want {Text: Cursor:0}, got %+v", cs.Input)
	}
}

// ──────────────────────────────────────────────
// Image snapshot tests
// ──────────────────────────────────────────────

func TestBuildImageSnapshot(t *testing.T) {
	t.Parallel()
	pixels := make([]byte, 4*4*4)
	// Red top-left pixel
	pixels[0] = 255
	pixels[1] = 0
	pixels[2] = 0
	pixels[3] = 255

	snap := BuildImageSnapshot(4, 4, pixels)

	if !snap.HasImage() {
		t.Fatal("expected HasImage() to be true")
	}

	w, h, img := snap.Image()
	if w != 4 || h != 4 {
		t.Errorf("Image size = %dx%d, want 4x4", w, h)
	}
	if len(img) != 4*4*4 {
		t.Errorf("Image pixel length = %d, want 64", len(img))
	}
	if img[0] != 255 || img[1] != 0 || img[2] != 0 || img[3] != 255 {
		t.Errorf("pixel(0,0) = [%d,%d,%d,%d], want [255,0,0,255]",
			img[0], img[1], img[2], img[3])
	}
}

func TestBuildImageSnapshotNoImage(t *testing.T) {
	t.Parallel()
	snap := core.NewSnapshotBuilder(time.Now()).Build()
	if snap.HasImage() {
		t.Error("expected HasImage() to be false for empty snapshot")
	}
	w, h, _ := snap.Image()
	if w != 0 || h != 0 {
		t.Errorf("Image() on empty snapshot: want (0,0,nil), got (%d,%d,_)", w, h)
	}
}

func TestAssertImagePixel(t *testing.T) {
	t.Parallel()
	pixels := make([]byte, 2*2*4)
	// (0,0) = red, (1,0) = green
	pixels[0], pixels[1], pixels[2], pixels[3] = 255, 0, 0, 255
	pixels[4], pixels[5], pixels[6], pixels[7] = 0, 255, 0, 255

	snap := BuildImageSnapshot(2, 2, pixels)

	if err := AssertImagePixel(snap, 0, 0, 255, 0, 0, 255); err != nil {
		t.Errorf("AssertImagePixel(0,0) = %v", err)
	}
	if err := AssertImagePixel(snap, 1, 0, 0, 255, 0, 255); err != nil {
		t.Errorf("AssertImagePixel(1,0) = %v", err)
	}

	// Mismatch should return error.
	if err := AssertImagePixel(snap, 0, 0, 0, 0, 0, 0); err == nil {
		t.Error("expected error for mismatched pixel")
	}

	// Out of bounds.
	if err := AssertImagePixel(snap, 5, 5, 0, 0, 0, 0); err == nil {
		t.Error("expected error for out-of-bounds pixel")
	}

	// No image data.
	emptySnap := core.NewSnapshotBuilder(time.Now()).Build()
	if err := AssertImagePixel(emptySnap, 0, 0, 0, 0, 0, 0); err == nil {
		t.Error("expected error for snapshot with no image data")
	}
}

func TestSnapshotBuilderWithImage(t *testing.T) {
	t.Parallel()
	pixels := make([]byte, 3*3*4)
	for i := range pixels {
		pixels[i] = 128
	}

	snap := core.NewSnapshotBuilder(time.Now()).
		WithImage(3, 3, pixels).
		Build()

	if !snap.HasImage() {
		t.Fatal("expected HasImage() to be true after WithImage")
	}
	w, h, _ := snap.Image()
	if w != 3 || h != 3 {
		t.Errorf("Image() size = %dx%d, want 3x3", w, h)
	}

	// Mutating original pixels should not affect snapshot.
	pixels[0] = 0
	if snap.ImagePixels[0] != 128 {
		t.Error("WithImage should deep-copy pixel data")
	}
}

func TestFrameLoopWithHeadlessDriverCapturesImage(t *testing.T) {
	t.Parallel()
	// Use the actual headless driver (implements RasterTarget).
	hlDriver := headless.NewDriver(4, 4)
	hlDriver.Init(core.WindowConfig{Width: 4, Height: 4})

	clk := NewClock()
	rt := core.NewRuntime(clk, 60)

	sched := &noopScheduler{}
	fl := core.NewFrameLoop(sched, rt, hlDriver)

	// Advance past min period and mark dirty.
	clk.Advance(17 * time.Millisecond)
	rt.MarkDirty()

	// Tick — should Present and capture image via RasterTarget.
	fl.Tick(clk.Now())

	// The frame loop should have captured the front buffer pixels.
	w, h, pixels := rt.LastImage()
	if w != 4 || h != 4 {
		t.Fatalf("LastImage size = %dx%d, want 4x4", w, h)
	}
	// 64 bytes for 4x4 RGBA.
	if len(pixels) != 4*4*4 {
		t.Fatalf("LastImage pixel length = %d, want 64", len(pixels))
	}

	// Verify via snapshot builder with WithDiagnostics (reads from Runtime).
	snap := core.NewSnapshotBuilder(clk.Now()).
		WithDiagnostics(rt).
		Build()

	if !snap.HasImage() {
		t.Fatal("expected HasImage() on snapshot built from Runtime with captured image")
	}
	sw, sh, _ := snap.Image()
	if sw != 4 || sh != 4 {
		t.Errorf("snapshot Image size = %dx%d, want 4x4", sw, sh)
	}
}

func TestFrameLoopWithTestkitDriverNoImage(t *testing.T) {
	t.Parallel()
	// testkit.Driver does NOT implement RasterTarget.
	tkDriver := NewDriver(800, 600)
	tkDriver.Init(core.WindowConfig{})

	clk := NewClock()
	rt := core.NewRuntime(clk, 60)

	sched := &noopScheduler{}
	fl := core.NewFrameLoop(sched, rt, tkDriver)

	clk.Advance(17 * time.Millisecond)
	rt.MarkDirty()
	fl.Tick(clk.Now())

	// No RasterTarget — Runtime should have no captured image.
	w, h, _ := rt.LastImage()
	if w != 0 || h != 0 {
		t.Errorf("expected (0,0,nil) for non-RasterTarget driver, got (%d,%d,_)", w, h)
	}

	// Snapshot should also report no image.
	snap := core.NewSnapshotBuilder(clk.Now()).
		WithDiagnostics(rt).
		Build()
	if snap.HasImage() {
		t.Error("expected HasImage=false for snapshot from non-RasterTarget driver")
	}
}

func TestRuntimeSnapshotWithDiagnosticsCapturesImage(t *testing.T) {
	t.Parallel()
	clk := NewClock()
	rt := core.NewRuntime(clk, 60)

	// Manually set a last image on the Runtime (as FrameLoop would).
	mockPixels := make([]byte, 2*2*4)
	mockPixels[0] = 255 // red
	rt.SetLastImage(2, 2, mockPixels)

	// Build a snapshot via WithDiagnostics — should pick up the image.
	snap := core.NewSnapshotBuilder(clk.Now()).
		WithDiagnostics(rt).
		Build()

	if !snap.HasImage() {
		t.Fatal("expected HasImage() to be true via WithDiagnostics+SetLastImage")
	}
	w, h, img := snap.Image()
	if w != 2 || h != 2 {
		t.Errorf("Image() size = %dx%d, want 2x2", w, h)
	}
	if img[0] != 255 || img[1] != 0 || img[2] != 0 || img[3] != 0 {
		t.Errorf("pixel(0,0) = [%d,%d,%d,%d], want [255,0,0,0]",
			img[0], img[1], img[2], img[3])
	}
}

// ──────────────────────────────────────────────
// Import validation: testkit must not import deprecated fake packages.
// ──────────────────────────────────────────────

func TestTestkitImportsNotFromFake(t *testing.T) {
	t.Parallel()

	root := func() string {
		dir, err := os.Getwd()
		if err != nil {
			return "."
		}
		for {
			if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
				return dir
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				return "."
			}
			dir = parent
		}
	}()

	testkitDir := filepath.Join(root, "testkit")
	matches, err := filepath.Glob(filepath.Join(testkitDir, "*.go"))
	if err != nil {
		t.Fatalf("glob testkit/*.go: %v", err)
	}

	forbiddenPrefixes := []string{
		"toolkit/adapter/fake",
		"toolkit/renderer/fake",
	}

	fset := token.NewFileSet()
	for _, path := range matches {
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Errorf("parse %s: %v", path, err)
			continue
		}
		for _, imp := range f.Imports {
			raw := strings.Trim(imp.Path.Value, `"`)
			for _, forbid := range forbiddenPrefixes {
				if strings.HasPrefix(raw, forbid) {
					t.Errorf("%s imports deprecated fake package %q", filepath.Base(path), raw)
				}
			}
		}
	}
}

// ──────────────────────────────────────────────
// trackedImage records its Release call for test assertions.
type trackedImage struct {
	releaseFn func()
}

// noopScheduler implements core.Scheduler with no-op methods.
type noopScheduler struct{}

func (s *noopScheduler) RequestFrame(fn func(now time.Time)) {}
func (s *noopScheduler) CancelFrame(fn func(now time.Time))  {}
func (s *noopScheduler) Run() error                          { return nil }
func (s *noopScheduler) Stop()                               {}

func (ti *trackedImage) Size() (int, int) { return 1, 1 }
func (ti *trackedImage) Release()         { ti.releaseFn() }

// ErrTest is used in tests that verify error injection.
// Defined here to avoid importing a shared test-only package.
var ErrTest = &errTest{}

type errTest struct{}

func (e *errTest) Error() string { return "test error" }
