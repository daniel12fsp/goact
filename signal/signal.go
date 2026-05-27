package signal

import "sync"

// Signal holds a reactive comparable value.
type Signal[T comparable] struct {
	mu     sync.Mutex
	name   string
	value  T
	closed bool
	subs   []func()
}

// New creates a new signal with the given name and initial value.
func New[T comparable](name string, initial T) *Signal[T] {
	return &Signal[T]{name: name, value: initial}
}

// Named returns the signal's name.
func (s *Signal[T]) Named() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.name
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

// Set updates the value. No-op if closed or the new value equals the current value.
func (s *Signal[T]) Set(v T) {
	s.mu.Lock()
	if s.closed || s.value == v {
		s.mu.Unlock()
		return
	}
	s.value = v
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
