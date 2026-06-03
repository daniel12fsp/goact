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

	// Check for close request before processing this tick.
	if fl.requestedClose {
		fl.Stop()
		return
	}

	// Always poll platform events regardless of dirty state.
	if fl.driver != nil {
		_, _ = fl.driver.Poll()

		// Non-blocking drain of async platform events (e.g. X11 clipboard
		// SelectionNotify). Events are discarded here — the frame loop
		// integrates these through the same pipeline as polled events in
		// future tasks.
		if ch := fl.driver.Chan(); ch != nil {
			for {
				select {
				case <-ch:
					// Async event consumed (e.g. SelectionNotify).
					// Drained for future wiring into event pipeline.
				default:
					goto drainDone
				}
			}
		drainDone:
		}
	}

	// Schedule caret blink redraws while focused input exists. This keeps the
	// caret blinking even when the UI is otherwise idle.
	if !fl.runtime.IsDirty() && fl.blinkActive != nil && fl.blinkActive() && fl.runtime.CursorBlinkDue() {
		fl.runtime.MarkDirty()
	}

	// Capture counters before BeginFrame because BeginFrame may call RecordIdle
	// internally, which would change the counter state used for diagnostics.
	preCounters := fl.runtime.Counters()
	tickStart := now

	// Check if we should do frame work.
	if !fl.runtime.BeginFrame() {
		// No work needed this tick (idle frame).
		// Record diagnostics for skipped frame.
		if fl.diagnosticsHook != nil {
			totalDur := fl.runtime.clock.Since(tickStart)
			diag := FrameDiagnostics{
				FrameIndex:         preCounters.TotalFrames + preCounters.IdleFrames,
				TotalFrameDuration: totalDur,
				Rendered:           false,
				SkippedReason:      "clean",
			}
			fl.diagnosticsHook(diag)
		}
		return
	}

	// Invoke the onFrame hook for layout/render/hit-test/accessibility.
	// Time the UI work separately from total frame duration.
	var uiWorkStart time.Time
	if fl.onFrame != nil {
		uiWorkStart = fl.runtime.clock.Now()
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

	// Record diagnostics for rendered frame using pre-BeginFrame counters
	// (captured earlier as preCounters) so the index is consistent with idle.
	fl.runtime.EndFrame()

	if fl.diagnosticsHook != nil {
		totalDur := fl.runtime.clock.Since(tickStart)
		var uiDur time.Duration
		if fl.onFrame != nil {
			// onFrame was called, so uiWorkStart is valid even if the
			// clock started at zero time (IsZero is not a reliable check
			// because a zero time.Time is a valid start).
			uiDur = fl.runtime.clock.Since(uiWorkStart)
		}
		diag := FrameDiagnostics{
			FrameIndex:         preCounters.TotalFrames + preCounters.IdleFrames,
			TotalFrameDuration: totalDur,
			UIWorkDuration:     uiDur,
			Rendered:           true,
		}
		fl.diagnosticsHook(diag)
	}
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
