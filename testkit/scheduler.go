package testkit

import (
	"reflect"
	"sync"
	"time"

	"toolkit/core"
)

// Scheduler implements core.Scheduler for deterministic testing.
// Callbacks registered via RequestFrame are stored and can be
// triggered programmatically via Tick.
//
// Run blocks until Stop is called. In deterministic tests, Tick is
// called directly while Run is either used in a separate goroutine or
// replaced entirely.
type Scheduler struct {
	mu        sync.Mutex
	callbacks []func(time.Time)
	stopped   bool
	stopCh    chan struct{}
}

// NewScheduler creates a Scheduler with no pending callbacks.
func NewScheduler() *Scheduler {
	return &Scheduler{
		stopCh: make(chan struct{}),
	}
}

// RequestFrame stores fn for later execution via Tick.
func (s *Scheduler) RequestFrame(fn func(now time.Time)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.callbacks = append(s.callbacks, fn)
}

// CancelFrame removes fn from pending callbacks by comparing
// function pointers. No-op when fn is not found.
func (s *Scheduler) CancelFrame(fn func(now time.Time)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ptr := reflect.ValueOf(fn).Pointer()
	var kept []func(time.Time)
	for _, cb := range s.callbacks {
		if reflect.ValueOf(cb).Pointer() != ptr {
			kept = append(kept, cb)
		}
	}
	s.callbacks = kept
}

// Run blocks until Stop is called, then returns nil.
// Implements core.Scheduler.
func (s *Scheduler) Run() error {
	<-s.stopCh
	return nil
}

// Stop signals the Run method to return. Safe to call multiple times.
// Implements core.Scheduler.
func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.stopped {
		s.stopped = true
		close(s.stopCh)
	}
}

// Tick executes all pending callbacks with the given time.
// Callbacks are consumed; subsequent calls to Tick with no new
// RequestFrame calls result in no work.
func (s *Scheduler) Tick(now time.Time) {
	s.mu.Lock()
	pending := s.callbacks
	s.callbacks = nil
	s.mu.Unlock()

	for _, fn := range pending {
		fn(now)
	}
}

// PendingCount returns the number of pending callbacks.
func (s *Scheduler) PendingCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.callbacks)
}

// compile-time check
var _ core.Scheduler = (*Scheduler)(nil)
