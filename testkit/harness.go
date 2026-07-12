package testkit

import (
	"time"

	"toolkit/core"
	"toolkit/render"
)

// Harness bundles deterministic testkit components for convenient setup
// in table-driven and scenario-based tests.
//
// Create one via NewHarness, advance time via Tick, and inspect state
// through the exported fields.
type Harness struct {
	Clock     *Clock
	Scheduler *Scheduler
	Driver    *Driver
	Renderer  *Renderer
	Runtime   *core.Runtime

	// FrameLoop is created lazily when NewHarnessWithFrameLoop is used.
	FrameLoop *core.FrameLoop

	width  int
	height int
}

// NewHarness creates a Harness with the given surface dimensions and
// default 60 FPS. All internal components are freshly created.
func NewHarness(width, height int) *Harness {
	clk := NewClock()
	sched := NewScheduler()
	drv := NewDriver(width, height)
	ren := NewRenderer()
	rt := core.NewRuntime(clk, 60)

	return &Harness{
		Clock:     clk,
		Scheduler: sched,
		Driver:    drv,
		Renderer:  ren,
		Runtime:   rt,
		width:     width,
		height:    height,
	}
}

// NewHarnessWithFPS creates a Harness with a custom FPS target.
func NewHarnessWithFPS(width, height int, fps float64) *Harness {
	clk := NewClock()
	sched := NewScheduler()
	drv := NewDriver(width, height)
	ren := NewRenderer()
	rt := core.NewRuntime(clk, fps)

	return &Harness{
		Clock:     clk,
		Scheduler: sched,
		Driver:    drv,
		Renderer:  ren,
		Runtime:   rt,
		width:     width,
		height:    height,
	}
}

// NewHarnessWithFrameLoop creates a Harness with a FrameLoop wired
// to the scheduler, runtime, and driver. The FrameLoop is accessible
// via the FrameLoop field.
func NewHarnessWithFrameLoop(width, height int, fps float64) *Harness {
	h := NewHarnessWithFPS(width, height, fps)
	fl := core.NewFrameLoop(h.Scheduler, h.Runtime, h.Driver)
	h.FrameLoop = fl
	return h
}

// Tick advances the clock by d, then calls Scheduler.Tick with the
// new time. This is the primary way to drive deterministic frame
// progression in tests.
func (h *Harness) Tick(d time.Duration) {
	h.Clock.Advance(d)
	h.Scheduler.Tick(h.Clock.Now())
}

// RecordFrame records a render frame with the given draw ops and delta.
// Convenience method that delegates to the Renderer.
func (h *Harness) RecordFrame(delta float64, ops []render.DrawOp) {
	h.Renderer.RecordFrame(render.Frame{
		Delta:   delta,
		DrawOps: ops,
	})
}

// BuildSnapshot returns a RuntimeSnapshot populated from the current
// runtime diagnostics state.
func (h *Harness) BuildSnapshot() core.RuntimeSnapshot {
	return core.NewSnapshotBuilder(h.Clock.Now()).
		WithDiagnostics(h.Runtime).
		Build()
}

// Width returns the configured surface width.
func (h *Harness) Width() int { return h.width }

// Height returns the configured surface height.
func (h *Harness) Height() int { return h.height }
