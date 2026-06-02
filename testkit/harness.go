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

	// Xvfb is created when NewHarnessWithXvfb is used.
	// Call Start/Close on the harness lifecycle methods.
	Xvfb *XvfbHarness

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

// RunConfig creates a RuntimeConfig wired to this harness's components.
// The LaunchConfig is populated with the harness surface dimensions
// as pixel size expressions. The caller must provide a non-nil AppDefinition.
func (h *Harness) RunConfig(app core.AppDefinition, snapshot bool) core.RuntimeConfig {
	lc := core.LaunchConfig{
		Width:  core.ParseSizeExpr(intToStr(h.width), core.AxisWidth),
		Height: core.ParseSizeExpr(intToStr(h.height), core.AxisHeight),
		Mode:   core.ModeHeadless,
	}
	if snapshot {
		lc.Snapshot = true
	}
	// Resolve size expressions immediately so Validate works.
	lc.Width.ResolvedPixels = h.width
	lc.Height.ResolvedPixels = h.height

	return core.RuntimeConfig{
		App:          app,
		LaunchConfig: lc,
		Driver:       h.Driver,
		Scheduler:    h.Scheduler,
		Clock:        h.Clock,
	}
}

// NewHarnessWithXvfb creates a Harness and an XvfbHarness with the
// given policy. The returned Harness has its Xvfb field set so that
// lifecycle helpers (Start, Close) handle Xvfb automatically.
//
// The caller must call h.Start() to initialise the Xvfb display and
// h.Close() after the test completes to clean up.
func NewHarnessWithXvfb(width, height int, policy XvfbPolicy) *Harness {
	h := NewHarness(width, height)
	h.Xvfb = NewXvfbHarness(policy)
	return h
}

// StartXvfb initialises the Xvfb display according to the harness
// policy. It is safe to call even when Xvfb is nil (no-op).
// Returns an error if the XvfbHarness was not created or Start fails.
func (h *Harness) StartXvfb() error {
	if h.Xvfb == nil {
		return nil
	}
	return h.Xvfb.Start()
}

// CloseXvfb stops the Xvfb process if one was started by the harness.
// Safe to call multiple times or when Xvfb is nil.
func (h *Harness) CloseXvfb() error {
	if h.Xvfb == nil {
		return nil
	}
	return h.Xvfb.Close()
}

// Width returns the configured surface width.
func (h *Harness) Width() int { return h.width }

// Height returns the configured surface height.
func (h *Harness) Height() int { return h.height }

// intToStr is a small helper that avoids importing strconv in test harness.
func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	buf := make([]byte, 0, 12)
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	for n > 0 {
		buf = append(buf, byte('0'+n%10))
		n /= 10
	}
	if neg {
		buf = append(buf, '-')
	}
	// Reverse
	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return string(buf)
}

// AssertRequiredDependency checks that dep is non-nil. If nil, it
// returns ErrMissingDependency with the given name.
// This is used by harness validation to fail before side effects.
func AssertRequiredDependency(name string, dep any) error {
	if dep == nil {
		return ErrMissingDependency(name)
	}
	return nil
}

// ErrMissingDependency is returned by AssertRequiredDependency when
// a required dependency is nil.
func ErrMissingDependency(name string) error {
	return &missingDependencyError{name: name}
}

type missingDependencyError struct {
	name string
}

func (e *missingDependencyError) Error() string {
	return "testkit: missing required dependency " + e.name
}
