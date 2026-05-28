package component

import "sync"

// Closer is the minimum interface for closing/resetting a resource.
// signal.Signal[T] satisfies this via its Close() method.
type Closer interface {
	Close()
}

// snapshotSignal is an internal pair of a signal name and its current-value getter.
type snapshotSignal struct {
	name   string
	getter func() string
}

// SignalSnapshot represents a named signal's value for test assertions.
type SignalSnapshot struct {
	Name  string
	Value string
}

// Scope manages component lifecycle: mount/unmount hooks, signal cleanup,
// child scope ordering, and worker goroutine tracking.
type Scope struct {
	mu           sync.Mutex
	isMounted    bool
	done         chan struct{}
	signals      []Closer
	children     []*Scope
	onMount      func()
	onUnmount    func()
	wg           sync.WaitGroup
	namedSignals []snapshotSignal
}

// NewScope creates a new lifecycle scope.
func NewScope() *Scope {
	return &Scope{
		done: make(chan struct{}),
	}
}

// AddSignal registers a closable resource (e.g. a signal) for cleanup on unmount.
// Signals are closed in reverse order during unmount, before WillUnmount fires.
func (s *Scope) AddSignal(c Closer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.signals = append(s.signals, c)
}

// registerNamedSignal stores a name/value-getter pair for snapshotting.
func (s *Scope) registerNamedSignal(name string, getter func() string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.namedSignals = append(s.namedSignals, snapshotSignal{name: name, getter: getter})
}

// SnapshotSignals returns the current values of all registered named signals.
// Each call evaluates getters, so the returned slice reflects the latest values.
func (s *Scope) SnapshotSignals() []SignalSnapshot {
	s.mu.Lock()
	entries := make([]snapshotSignal, len(s.namedSignals))
	copy(entries, s.namedSignals)
	s.mu.Unlock()

	snaps := make([]SignalSnapshot, len(entries))
	for i, e := range entries {
		snaps[i] = SignalSnapshot{Name: e.name, Value: e.getter()}
	}
	return snaps
}

// AddChild registers a child scope. During unmount, children are unmounted
// before the parent (depth-first, children first).
func (s *Scope) AddChild(child *Scope) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.children = append(s.children, child)
}

// SetOnMount sets the callback fired when the component is first mounted.
func (s *Scope) SetOnMount(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onMount = fn
}

// SetOnUnmount sets the callback fired when the component is being unmounted.
// This fires after signals are closed but before workers are awaited.
func (s *Scope) SetOnUnmount(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onUnmount = fn
}

// mounted returns whether the scope has been mounted.
func (s *Scope) mounted() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.isMounted
}

// setMounted marks the scope as mounted.
func (s *Scope) setMounted() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.isMounted = true
}

// Go launches fn as a goroutine tracked by the scope's WaitGroup.
// Unmount will await all tracked goroutines before returning.
func (s *Scope) Go(fn func()) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		fn()
	}()
}

// Unmount performs an orderly teardown:
//  1. Recursively unmount children (depth-first, children before parent).
//  2. Close registered signals (in reverse registration order).
//  3. Fire the WillUnmount (onUnmount) callback.
//  4. Await all tracked worker goroutines.
//  5. Close the done channel.
//
// Unmount is idempotent: subsequent calls are no-ops.
func (s *Scope) Unmount() {
	s.mu.Lock()
	if !s.isMounted {
		s.mu.Unlock()
		return
	}
	// Prevent re-entry
	s.isMounted = false

	// Snapshot children, signals, and unmount callback under lock.
	children := make([]*Scope, len(s.children))
	copy(children, s.children)
	signals := make([]Closer, len(s.signals))
	copy(signals, s.signals)
	onUnmount := s.onUnmount
	s.mu.Unlock()

	// 1. Unmount children first (depth-first tear-down)
	for _, child := range children {
		child.Unmount()
	}

	// 2. Close signals in reverse order
	for i := len(signals) - 1; i >= 0; i-- {
		signals[i].Close()
	}

	// 3. Fire WillUnmount callback
	if onUnmount != nil {
		onUnmount()
	}

	// 4. Await tracked workers
	s.wg.Wait()

	// 5. Signal done
	close(s.done)
}

// Done returns a channel that is closed when unmount completes.
func (s *Scope) Done() <-chan struct{} { return s.done }
