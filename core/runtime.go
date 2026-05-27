package core

import "time"

// Runtime tracks frame scheduling state for one render loop.
// It implements dirty tracking, backpressure (at most one pending render),
// and configurable max redraw Hz.
type Runtime struct {
	dirty     bool          // a signal or input changed since last frame
	pending   bool          // a frame has been requested and not yet consumed
	maxHz     float64       // max redraw frequency (0 = uncapped)
	minPeriod time.Duration // minimum interval between frames derived from maxHz
	lastFrame time.Time     // timestamp of the last completed frame
	clock     Clock         // time source for deterministic testing
	counters  FrameCounters
}

// NewRuntime creates a Runtime with the given clock and max redraw Hz cap.
// A maxHz value <= 0 means uncapped (every dirty signal triggers a frame).
func NewRuntime(clock Clock, maxHz float64) *Runtime {
	period := time.Duration(0)
	if maxHz > 0 {
		period = time.Duration(float64(time.Second) / maxHz)
	}
	return &Runtime{
		clock:     clock,
		maxHz:     maxHz,
		minPeriod: period,
	}
}

// MarkDirty sets the dirty flag. On the first MarkDirty call after a frame
// completes, it also sets pending=true to indicate a frame is needed.
// Returns true if this call transitions from clean to pending (first dirty
// in the current cycle). Subsequent calls while pending return false.
func (r *Runtime) MarkDirty() bool {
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
	if !r.ShouldFrame() {
		// If we're pending but capped, keep pending set — we'll retry.
		// If we're not dirty, reset pending and count idle.
		if !r.dirty {
			r.pending = false
			r.counters.RecordIdle()
		}
		return false
	}
	r.pending = false
	return true
}

// EndFrame completes the current frame. Resets dirty, updates timing,
// and records a frame in the counters.
func (r *Runtime) EndFrame() {
	r.lastFrame = r.clock.Now()
	r.dirty = false
	r.counters.RecordFrame()
}

// Counters returns a snapshot of the frame counters.
func (r *Runtime) Counters() FrameCounters { return r.counters }

// IsDirty reports whether the runtime has unprocessed changes.
func (r *Runtime) IsDirty() bool { return r.dirty }

// IsPending reports whether a frame is already scheduled.
func (r *Runtime) IsPending() bool { return r.pending }

// SetMaxHz changes the max redraw frequency at runtime.
// A value <= 0 disables the cap.
func (r *Runtime) SetMaxHz(hz float64) {
	r.maxHz = hz
	if hz > 0 {
		r.minPeriod = time.Duration(float64(time.Second) / hz)
	} else {
		r.minPeriod = 0
	}
}

// Reset clears all runtime state including counters.
func (r *Runtime) Reset() {
	r.dirty = false
	r.pending = false
	r.lastFrame = time.Time{}
	r.counters = FrameCounters{}
}
