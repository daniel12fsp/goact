package signal

import (
	"fmt"
	"os"
	"sync"
)

// Signal holds a reactive comparable value.
type Signal[T comparable] struct {
	mu     sync.Mutex
	value  T
	gen    int
	closed bool
	subs   []func()
}

// New creates a new signal with the given initial value.
//
// If a Tracker is active (e.g. during Render), New logs a diagnostic warning
// to stderr — creating signals during render causes state loss on re-render.
// Signals should be created in component constructors, not in Render methods.
func New[T comparable](initial T) *Signal[T] {
	if IsTracking() {
		fmt.Fprintf(os.Stderr, "[signal] WARNING: signal.New called during active render tracking scope. "+
			"Creating signals during Render() causes state loss on re-render. "+
			"Create signals in component constructors (e.g. NewSampleCount), not in Render().\n")
	}
	return &Signal[T]{value: initial}
}

// Get returns the current value and registers a dependency if a tracker is active.
func (s *Signal[T]) Get() T {
	s.mu.Lock()
	v := s.value
	// Release lock before trackDep to avoid deadlock:
	// trackDep -> notifyOnChange acquires s.mu.
	s.mu.Unlock()
	trackDep(s)
	return v
}

// Generation returns a monotonically-increasing counter that changes on every
// successful Set. Components can use this to detect whether a signal changed
// since the last render and skip re-rendering when unchanged.
func (s *Signal[T]) Generation() int {
	s.mu.Lock()
	g := s.gen
	s.mu.Unlock()
	return g
}

// Set updates the value. No-op if closed or the new value equals the current value.
func (s *Signal[T]) Set(v T) {
	s.mu.Lock()
	if s.closed || s.value == v {
		s.mu.Unlock()
		return
	}
	s.value = v
	s.gen++
	subs := make([]func(), len(s.subs))
	copy(subs, s.subs)
	s.mu.Unlock()
	for _, fn := range subs {
		fn()
	}
}

// Close marks the signal as closed and clears subscribers. No-op if already closed.
func (s *Signal[T]) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	s.subs = nil
}

// notifyOnChange registers fn to be called on every value change.
func (s *Signal[T]) notifyOnChange(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.subs = append(s.subs, fn)
	}
}
