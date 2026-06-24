package core

import (
	"sync"
	"time"
)

// Runtime tracks frame scheduling state for one render loop.
// It implements dirty tracking, backpressure (at most one pending render),
// and configurable max redraw Hz.
type Runtime struct {
	mu        sync.Mutex
	dirty     bool          // a signal or input changed since last frame
	pending   bool          // a frame has been requested and not yet consumed
	maxHz     float64       // max redraw frequency (0 = uncapped)
	minPeriod time.Duration // minimum interval between frames derived from maxHz
	lastFrame time.Time     // timestamp of the last completed frame
	clock     Clock         // time source for deterministic testing
	counters  FrameCounters

	// Cursor blink state: global toggle at ~530ms intervals.
	cursorBlinkVisible bool
	lastBlinkToggle    time.Time

	// Lifecycle state machine for runtime lifecycle tracking.
	lifecycle LifecycleStateMachine

	// Last presented frame pixel data, set by FrameLoop after Present
	// when the driver implements RasterTarget.
	lastImageWidth  int
	lastImageHeight int
	lastImagePixels []byte
}

// NewRuntime creates a Runtime with the given clock and max redraw Hz cap.
// A maxHz value <= 0 means uncapped (every dirty signal triggers a frame).
func NewRuntime(clock Clock, maxHz float64) *Runtime {
	period := time.Duration(0)
	if maxHz > 0 {
		period = time.Duration(float64(time.Second) / maxHz)
	}
	return &Runtime{
		clock:              clock,
		maxHz:              maxHz,
		minPeriod:          period,
		cursorBlinkVisible: true,
		lastBlinkToggle:    clock.Now(),
	}
}

// MarkDirty sets the dirty flag. On the first MarkDirty call after a frame
// completes, it also sets pending=true to indicate a frame is needed.
// Returns true if this call transitions from clean to pending (first dirty
// in the current cycle). Subsequent calls while pending return false.
func (r *Runtime) MarkDirty() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.dirty = true
	if !r.pending {
		r.pending = true
		return true
	}
	return false
}

// ShouldFrame returns true when it is time to process a frame:
// dirty is set, a frame is pending, and the minPeriod cap (if any) has elapsed.
func (r *Runtime) ShouldFrame() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.shouldFrameLocked()
}

func (r *Runtime) shouldFrameLocked() bool {
	if !r.dirty || !r.pending {
		return false
	}
	if r.minPeriod > 0 {
		elapsed := r.clock.Since(r.lastFrame)
		if elapsed < r.minPeriod {
			return false // under the Hz cap, not yet due
		}
	}
	return true
}

// BeginFrame checks whether work should proceed. Returns true if a frame
// should be processed (layout, render, hit-test, accessibility). Returns
// false for an idle/no-op frame. Clears the pending flag so a new MarkDirty
// can re-arm the scheduler.
func (r *Runtime) BeginFrame() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.shouldFrameLocked() {
		// Count every tick that doesn't produce a frame as idle,
		// including capped-but-dirty ticks. Keeps frame_index
		// strictly monotonic in diagnostics.
		r.counters.RecordIdle()
		// If we're not dirty, reset pending.
		// If capped but dirty, keep dirty+pending — we'll retry.
		if !r.dirty {
			r.pending = false
		}
		return false
	}
	r.pending = false
	// Consume the dirty flag for this frame now. Any MarkDirty call that happens
	// during frame work must survive EndFrame and schedule a follow-up frame.
	r.dirty = false
	return true
}

// EndFrame completes the current frame. It updates timing, records a frame,
// and toggles cursor blink every ~530ms. Dirty work raised during the frame
// remains pending for the next frame.
func (r *Runtime) EndFrame() {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.clock.Now()
	r.lastFrame = now
	r.counters.RecordFrame()

	// Toggle cursor blink every ~530ms.
	if r.clock.Since(r.lastBlinkToggle) >= 530*time.Millisecond {
		r.cursorBlinkVisible = !r.cursorBlinkVisible
		r.lastBlinkToggle = now
	}
}

// Counters returns a snapshot of the frame counters.
func (r *Runtime) Counters() FrameCounters {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.counters
}

// IsDirty reports whether the runtime has unprocessed changes.
func (r *Runtime) IsDirty() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.dirty
}

// IsPending reports whether a frame is already scheduled.
func (r *Runtime) IsPending() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.pending
}

// SetMaxHz changes the max redraw frequency at runtime.
// A value <= 0 disables the cap.
func (r *Runtime) SetMaxHz(hz float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.maxHz = hz
	if hz > 0 {
		r.minPeriod = time.Duration(float64(time.Second) / hz)
	} else {
		r.minPeriod = 0
	}
}

// Lifecycle returns the lifecycle state machine for this runtime.
func (r *Runtime) Lifecycle() *LifecycleStateMachine {
	return &r.lifecycle
}

// LifecycleState returns the current lifecycle state.
func (r *Runtime) LifecycleState() LifecycleState {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.lifecycle.State()
}

// CursorBlinkVisible returns whether the cursor blink is in the visible
// phase. Only meaningful for focused input fields.
func (r *Runtime) CursorBlinkVisible() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cursorBlinkVisible
}

// CursorBlinkDue returns true when the blink interval (530ms) has elapsed
// since the last toggle. Callers should schedule a frame (MarkDirty) when
// this returns true and a focused input field exists.
func (r *Runtime) CursorBlinkDue() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.clock.Since(r.lastBlinkToggle) >= 530*time.Millisecond
}

// ResetCursorBlink makes the cursor visible immediately and restarts the
// blink interval from the current clock time.
func (r *Runtime) ResetCursorBlink() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cursorBlinkVisible = true
	r.lastBlinkToggle = r.clock.Now()
}

// Reset clears all runtime state including counters and last image.
func (r *Runtime) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.dirty = false
	r.pending = false
	r.lastFrame = time.Time{}
	r.counters = FrameCounters{}
	r.lifecycle = LifecycleStateMachine{}
	r.cursorBlinkVisible = true
	r.lastBlinkToggle = r.clock.Now()
	r.lastImageWidth = 0
	r.lastImageHeight = 0
	r.lastImagePixels = nil
}

// SetLastImage stores the pixel data of the most recently presented frame.
// Called by the FrameLoop after driver.Present() when the driver implements
// RasterTarget.
func (r *Runtime) SetLastImage(width, height int, pixels []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastImageWidth = width
	r.lastImageHeight = height
	r.lastImagePixels = append([]byte(nil), pixels...)
}

// LastImage returns the pixel data of the most recently presented frame.
// Returns zero values when no frame has been presented or no RasterTarget
// is wired.
func (r *Runtime) LastImage() (width, height int, pixels []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.lastImageWidth, r.lastImageHeight, append([]byte(nil), r.lastImagePixels...)
}
