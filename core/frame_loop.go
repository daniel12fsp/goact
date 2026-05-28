package core

import "time"

// FrameLoop drives the frame cycle using a Scheduler and Runtime.
// Each tick it polls platform events, checks the Runtime for dirty work,
// and runs layout/render/hit-test/accessibility only when needed.
type FrameLoop struct {
	scheduler Scheduler
	runtime   *Runtime
	driver    Driver
	// onFrame is called every scheduler tick with the current time.
	// It gives integration code a hook to run work (layout, render, etc.)
	// inside the frame budget.
	onFrame func(now time.Time)
	stopped bool
}

// NewFrameLoop creates a FrameLoop that drives frames through the given
// scheduler, runtime, and driver.
func NewFrameLoop(sched Scheduler, rt *Runtime, driver Driver) *FrameLoop {
	return &FrameLoop{
		scheduler: sched,
		runtime:   rt,
		driver:    driver,
	}
}

// Run begins the event loop. It returns when Stop is called or the
// scheduler's Run method returns an error.
func (fl *FrameLoop) Run() error {
	fl.stopped = false
	return fl.scheduler.Run()
}

// Stop signals the loop to exit.
func (fl *FrameLoop) Stop() {
	fl.stopped = true
	fl.scheduler.Stop()
}

// Tick is called by the scheduler on every frame callback.
// It executes the frame step: poll events, check dirty, do work.
func (fl *FrameLoop) Tick(now time.Time) {
	if fl.stopped {
		return
	}

	// Always poll platform events regardless of dirty state.
	if fl.driver != nil {
		_ = fl.driver.Poll()
	}

	// Check if we should do frame work.
	if !fl.runtime.BeginFrame() {
		// No work needed this tick (idle frame).
		return
	}

	// Invoke the onFrame hook for layout/render/hit-test/accessibility.
	if fl.onFrame != nil {
		fl.onFrame(now)
	}

	// Present the frame.
	if fl.driver != nil {
		_ = fl.driver.Present()

		// After Present, capture pixel data if the driver implements
		// RasterTarget. This stores the presented frame's pixel buffer
		// on the Runtime for later snapshot capture.
		if rt, ok := fl.driver.(RasterTarget); ok {
			w, h, pixels := rt.Image()
			fl.runtime.SetLastImage(w, h, pixels)
		}
	}

	fl.runtime.EndFrame()
}

// OnFrame sets the callback invoked every frame when work should occur.
func (fl *FrameLoop) OnFrame(fn func(now time.Time)) {
	fl.onFrame = fn
}

// Runtime returns the attached Runtime for external dirty signalling.
func (fl *FrameLoop) Runtime() *Runtime { return fl.runtime }
