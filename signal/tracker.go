package signal

import "sync"

var (
	globalMu sync.Mutex
	active   *Tracker
)

// dep is the interface signals satisfy for dependency tracking.
type dep interface {
	notifyOnChange(any, func())
}

// trackDep registers a signal dependency with the active tracker, if any.
func trackDep(d dep) {
	globalMu.Lock()
	t := active
	globalMu.Unlock()
	if t == nil {
		return
	}
	t.mu.Lock()
	if t.deps == nil {
		t.deps = make(map[dep]struct{})
	}
	if _, ok := t.deps[d]; ok {
		t.mu.Unlock()
		return
	}
	t.deps[d] = struct{}{}
	t.mu.Unlock()

	d.notifyOnChange(t, func() {
		t.mu.Lock()
		t.dirty = true
		t.mu.Unlock()
		if t.onDirty != nil {
			t.onDirty()
		}
	})
}

// Tracker hooks into signal reads and writes for dependency registration
// and dirty notification.
type Tracker struct {
	mu      sync.Mutex
	deps    map[dep]struct{}
	dirty   bool
	onDirty func()
}

// NewTracker creates a tracker. onDirty is called when a tracked dependency
// changes value.
func NewTracker(onDirty func()) *Tracker {
	return &Tracker{onDirty: onDirty}
}

// Track runs fn while this tracker is active. Any signal.Get calls inside fn
// register the signal as a dependency. After fn returns, tracking stops.
func (t *Tracker) Track(fn func()) {
	globalMu.Lock()
	prev := active
	active = t
	globalMu.Unlock()

	defer func() {
		globalMu.Lock()
		active = prev
		globalMu.Unlock()
	}()

	fn()
}

// Reset clears all tracked dependencies and resets the dirty flag.
func (t *Tracker) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.deps = nil
	t.dirty = false
}

// Dependencies returns the number of tracked signal dependencies.
func (t *Tracker) Dependencies() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.deps)
}

// IsTracking reports whether a signal.Tracker is currently active.
// Creating signals while tracking is active (e.g. during Render) is usually
// a bug — signals should be created in component constructors, not on every
// render frame.
func IsTracking() bool {
	globalMu.Lock()
	defer globalMu.Unlock()
	return active != nil
}

// Dirty returns whether a tracked dependency changed since the last Reset.
func (t *Tracker) Dirty() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.dirty
}
