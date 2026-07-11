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
	closed bool
	subs   map[any]func()
}

var batch struct {
	mu      sync.Mutex
	depth   int
	pending map[any]func()
}

// Batch coalesces signal notifications raised by fn. Subscribers affected by
// one or more Set calls run once after the outermost Batch exits. Nested
// batches are supported. If fn panics, pending notifications are still flushed
// before the panic continues.
func Batch(fn func()) {
	batch.mu.Lock()
	batch.depth++
	batch.mu.Unlock()

	defer func() {
		flush := endBatch()
		for _, fn := range flush {
			fn()
		}
	}()

	fn()
}

func endBatch() []func() {
	batch.mu.Lock()
	defer batch.mu.Unlock()

	batch.depth--
	if batch.depth > 0 || len(batch.pending) == 0 {
		return nil
	}

	flush := make([]func(), 0, len(batch.pending))
	for _, fn := range batch.pending {
		flush = append(flush, fn)
	}
	batch.pending = nil
	return flush
}

func notifySubscriber(key any, fn func()) {
	batch.mu.Lock()
	if batch.depth > 0 {
		if batch.pending == nil {
			batch.pending = make(map[any]func(), 1)
		}
		batch.pending[key] = fn
		batch.mu.Unlock()
		return
	}
	batch.mu.Unlock()

	fn()
}

func notifySubscribers(subs map[any]func()) {
	batch.mu.Lock()
	if batch.depth > 0 {
		if batch.pending == nil {
			batch.pending = make(map[any]func(), len(subs))
		}
		for key, fn := range subs {
			batch.pending[key] = fn
		}
		batch.mu.Unlock()
		return
	}
	batch.mu.Unlock()

	for _, fn := range subs {
		fn()
	}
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

// Set updates the value. No-op if closed or the new value equals the current value.
func (s *Signal[T]) Set(v T) {
	s.mu.Lock()
	if s.closed || s.value == v {
		s.mu.Unlock()
		return
	}
	s.value = v
	subCount := len(s.subs)
	if subCount == 0 {
		s.mu.Unlock()
		return
	}
	if subCount == 1 {
		var subKey any
		var subFn func()
		for key, fn := range s.subs {
			subKey = key
			subFn = fn
		}
		s.mu.Unlock()
		notifySubscriber(subKey, subFn)
		return
	}
	subs := make(map[any]func(), subCount)
	for key, fn := range s.subs {
		subs[key] = fn
	}
	s.mu.Unlock()
	notifySubscribers(subs)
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

// notifyOnChange registers fn to be called on every value change. Reusing key
// replaces the previous callback, preventing duplicate tracker subscriptions
// across renders.
func (s *Signal[T]) notifyOnChange(key any, fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	if s.subs == nil {
		s.subs = make(map[any]func())
	}
	s.subs[key] = fn
}
