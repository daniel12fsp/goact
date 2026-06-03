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
	// diagnosticsHook is called after each Tick with frame diagnostics.
	// Set via SetDiagnosticsHook. When nil, no diagnostics are recorded.
	diagnosticsHook func(diag FrameDiagnostics)
	// blinkActive returns true when a focused text caret exists and blink
	// redraws should be scheduled even when no other UI state is dirty.
	blinkActive func() bool
	// closeRequested is set by RequestClose and checked in Tick.
	requestedClose bool
	stopped        bool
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

	if fl.requestedClose {
		fl.Stop()
		return
	}

	fl.pollAndDrain()

	// Schedule caret blink redraws while focused input exists.
	if !fl.runtime.IsDirty() && fl.blinkActive != nil && fl.blinkActive() && fl.runtime.CursorBlinkDue() {
		fl.runtime.MarkDirty()
	}

	preCounters := fl.runtime.Counters()
	tickStart := now

	if !fl.runtime.BeginFrame() {
		fl.recordDiagnostics(preCounters, tickStart, false, "clean", time.Duration(0))
		return
	}

	var uiWorkStart time.Time
	if fl.onFrame != nil {
		uiWorkStart = fl.runtime.clock.Now()
		fl.onFrame(now)
	}

	if fl.driver != nil {
		if err := fl.driver.Present(); err != nil {
			_ = err
		}
		if rt, ok := fl.driver.(RasterTarget); ok {
			w, h, pixels := rt.Image()
			fl.runtime.SetLastImage(w, h, pixels)
		}
	}

	fl.runtime.EndFrame()

	var uiDur time.Duration
	if fl.onFrame != nil {
		uiDur = fl.runtime.clock.Since(uiWorkStart)
	}
	fl.recordDiagnostics(preCounters, tickStart, true, "", uiDur)
}

func (fl *FrameLoop) pollAndDrain() {
	if fl.driver == nil {
		return
	}
	if _, err := fl.driver.Poll(); err != nil {
		_ = err
	}
	if ch := fl.driver.Chan(); ch != nil {
		for {
			select {
			case <-ch:
			default:
				return
			}
		}
	}
}

func (fl *FrameLoop) recordDiagnostics(preCounters FrameCounters, tickStart time.Time, rendered bool, skipReason string, uiDur time.Duration) {
	if fl.diagnosticsHook == nil {
		return
	}
	totalDur := fl.runtime.clock.Since(tickStart)
	diag := FrameDiagnostics{
		FrameIndex:         preCounters.TotalFrames + preCounters.IdleFrames,
		TotalFrameDuration: totalDur,
		Rendered:           rendered,
		SkippedReason:      skipReason,
		UIWorkDuration:     uiDur,
	}
	fl.diagnosticsHook(diag)
}

// OnFrame sets the callback invoked every frame when work should occur.
func (fl *FrameLoop) OnFrame(fn func(now time.Time)) {
	fl.onFrame = fn
}

// RequestClose signals the frame loop to stop on the next Tick.
// The close is normalised to a single LifecycleCloseRequested event.
func (fl *FrameLoop) RequestClose() {
	fl.requestedClose = true
}

// SetDiagnosticsHook registers a callback for per-frame diagnostics.
// Pass nil to disable. The callback receives one FrameDiagnostics per tick.
func (fl *FrameLoop) SetDiagnosticsHook(fn func(diag FrameDiagnostics)) {
	fl.diagnosticsHook = fn
}

// SetBlinkActiveFunc registers a predicate used to schedule idle caret-blink
// frames. Return true only while a focused text input is present.
func (fl *FrameLoop) SetBlinkActiveFunc(fn func() bool) {
	fl.blinkActive = fn
}

// Runtime returns the attached Runtime for external dirty signalling.
func (fl *FrameLoop) Runtime() *Runtime { return fl.runtime }
