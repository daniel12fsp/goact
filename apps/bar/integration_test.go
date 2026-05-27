package bar

import (
	"errors"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/testkit"

	hbar "toolkit/headless/bar"
)

// ──────────────────────────────────────────────
// Integration: Bar flex tree composition
// ──────────────────────────────────────────────

func TestBar_OrderCPUVolumeDatetime(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)

	rt := core.NewRuntime(clk, 0)
	bar := NewBar(cpuSvc, volSvc, clkSvc, rt)

	cpuSvc.SetCPU(42.0)
	volSvc.SetVolume(75.0)
	volSvc.SetMuted(false)

	bar.Poll()
	node := bar.Render()

	// Outer row must be a flex row with JustifySpaceBetween.
	if node.Kind != flex.KindRow {
		t.Errorf("outer node kind = %v, want %v", node.Kind, flex.KindRow)
	}
	c := flex.ContainerFor(node)
	if c.JustifyContent != flex.JustifySpaceBetween {
		t.Errorf("outer row JustifyContent = %v, want %v", c.JustifyContent, flex.JustifySpaceBetween)
	}

	// Outer row should have exactly 1 child (the inner row).
	if len(node.Children) != 1 {
		t.Fatalf("outer row has %d children, want 1", len(node.Children))
	}

	// Inner row.
	inner := &node.Children[0]
	if inner.Kind != flex.KindRow {
		t.Errorf("inner node kind = %v, want %v", inner.Kind, flex.KindRow)
	}

	// Inner row must have exactly 3 children: CPU, Volume, Datetime.
	if len(inner.Children) != 3 {
		t.Fatalf("inner row has %d children, want 3", len(inner.Children))
	}

	// ── Segment 0: CPU ──
	cpuNode := &inner.Children[0]
	if cpuNode.Kind != render.KindView {
		t.Errorf("CPU node kind = %v, want %v", cpuNode.Kind, render.KindView)
	}
	if len(cpuNode.Children) != 2 {
		t.Fatalf("CPU node has %d children, want 2", len(cpuNode.Children))
	}
	// CPU icon.
	if cpuNode.Children[0].Kind != render.KindImage {
		t.Errorf("CPU icon kind = %v, want %v", cpuNode.Children[0].Kind, render.KindImage)
	}
	if string(cpuNode.Children[0].Actions["source"]) != IconCPUSource {
		t.Errorf("CPU icon source = %q, want %q", string(cpuNode.Children[0].Actions["source"]), IconCPUSource)
	}
	// CPU text.
	if string(cpuNode.Children[1].Actions["content"]) != "42%" {
		t.Errorf("CPU text = %q, want %q", string(cpuNode.Children[1].Actions["content"]), "42%")
	}

	// ── Segment 1: Volume ──
	volNode := &inner.Children[1]
	if volNode.Kind != render.KindView {
		t.Errorf("Volume node kind = %v, want %v", volNode.Kind, render.KindView)
	}
	if len(volNode.Children) != 2 {
		t.Fatalf("Volume node has %d children, want 2", len(volNode.Children))
	}
	// Volume icon (high at 75%).
	if string(volNode.Children[0].Actions["source"]) != IconVolumeHighSource {
		t.Errorf("Volume icon source = %q, want %q", string(volNode.Children[0].Actions["source"]), IconVolumeHighSource)
	}
	// Volume text.
	if string(volNode.Children[1].Actions["content"]) != "75%" {
		t.Errorf("Volume text = %q, want %q", string(volNode.Children[1].Actions["content"]), "75%")
	}
	// Volume must have click action.
	if _, has := volNode.Actions["click"]; !has {
		t.Error("Volume node missing click action")
	}

	// ── Segment 2: Datetime ──
	dtNode := &inner.Children[2]
	if dtNode.Kind != render.KindView {
		t.Errorf("Datetime node kind = %v, want %v", dtNode.Kind, render.KindView)
	}
	if len(dtNode.Children) != 1 {
		t.Fatalf("Datetime node has %d children, want 1", len(dtNode.Children))
	}
	// Datetime text.
	if string(dtNode.Children[0].Actions["content"]) != "10:00AM" {
		t.Errorf("Datetime text = %q, want %q", string(dtNode.Children[0].Actions["content"]), "10:00AM")
	}
}

// ──────────────────────────────────────────────
// Integration: CPU error does not affect others
// ──────────────────────────────────────────────

func TestBar_CPUErrorDoesNotAffectOtherSegments(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 15, 30, 0, 0, time.UTC))
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)

	rt := core.NewRuntime(clk, 0)
	bar := NewBar(cpuSvc, volSvc, clkSvc, rt)

	// CPU errors, volume and datetime are normal.
	cpuSvc.SetError(errors.New("cpu poll failure"))
	volSvc.SetVolume(50.0)
	volSvc.SetMuted(false)

	bar.Poll()
	node := bar.Render()
	inner := &node.Children[0]

	// ── CPU: must show ERR ──
	cpuNode := &inner.Children[0]
	if len(cpuNode.Children) != 2 {
		t.Fatalf("CPU node has %d children, want 2", len(cpuNode.Children))
	}
	if string(cpuNode.Children[1].Actions["content"]) != "ERR" {
		t.Errorf("CPU text = %q, want %q", string(cpuNode.Children[1].Actions["content"]), "ERR")
	}
	// CPU icon must still be the CPU icon.
	if string(cpuNode.Children[0].Actions["source"]) != IconCPUSource {
		t.Errorf("CPU icon source = %q, want %q", string(cpuNode.Children[0].Actions["source"]), IconCPUSource)
	}

	// ── Volume: must be normal (50%, not ERR) ──
	volNode := &inner.Children[1]
	if len(volNode.Children) != 2 {
		t.Fatalf("Volume node has %d children, want 2", len(volNode.Children))
	}
	if string(volNode.Children[1].Actions["content"]) != "50%" {
		t.Errorf("Volume text = %q, want %q", string(volNode.Children[1].Actions["content"]), "50%")
	}
	// Volume icon must be medium at 50%.
	if string(volNode.Children[0].Actions["source"]) != IconVolumeMediumSource {
		t.Errorf("Volume icon source = %q, want %q", string(volNode.Children[0].Actions["source"]), IconVolumeMediumSource)
	}

	// ── Datetime: must be normal ──
	dtNode := &inner.Children[2]
	if len(dtNode.Children) != 1 {
		t.Fatalf("Datetime node has %d children, want 1", len(dtNode.Children))
	}
	if string(dtNode.Children[0].Actions["content"]) != "3:30PM" {
		t.Errorf("Datetime text = %q, want %q", string(dtNode.Children[0].Actions["content"]), "3:30PM")
	}
}

// ──────────────────────────────────────────────
// Integration: 30 Hz redraw cap with fake clock
// ──────────────────────────────────────────────

func TestBar_30HzRedrawCap(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 8, 0, 0, 0, time.UTC))
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)

	// Runtime with 30 Hz cap.
	rt := core.NewRuntime(clk, 30)
	bar := NewBar(cpuSvc, volSvc, clkSvc, rt)

	cpuSvc.SetCPU(50.0)
	volSvc.SetVolume(50.0)

	// Each Poll triggers MarkDirty. We call Poll, advance by a small amount,
	// and count how many frames actually begin over a 100ms window.
	// At 30 Hz (~33.33ms period), at most ~4 frames in 100ms.
	var frameCount int64
	const step = 8 * time.Millisecond
	const steps = 13 // 104 ms

	for i := 0; i < steps; i++ {
		bar.Poll() // always marks dirty
		if rt.BeginFrame() {
			frameCount++
			rt.EndFrame()
		}
		clk.Advance(step)
	}

	// At 30 Hz over 104ms: frames at 0ms, 33ms, 67ms, 100ms → at most 4.
	if frameCount > 5 {
		t.Errorf("expected ≤5 frames at 30 Hz over 104ms, got %d", frameCount)
	}
	if frameCount < 2 {
		t.Errorf("expected at least 2 frames at 30 Hz over 104ms, got %d", frameCount)
	}

	// Verify the runtime counters match.
	c := rt.Counters()
	if c.TotalFrames != frameCount {
		t.Errorf("runtime TotalFrames = %d, want %d", c.TotalFrames, frameCount)
	}
}

// ──────────────────────────────────────────────
// Integration: Bar implements core.Target
// ──────────────────────────────────────────────

func TestBar_ImplementsTarget(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClock()
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)
	rt := core.NewRuntime(clk, 0)
	bar := NewBar(cpuSvc, volSvc, clkSvc, rt)

	var _ core.Target = bar
}
