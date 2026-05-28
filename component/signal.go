package component

import (
	"fmt"
	"toolkit/signal"
)

// NewSignal creates a named reactive signal bound to the given scope.
// The signal is automatically registered for cleanup on scope Unmount and
// included in scope signal snapshots (see Scope.SnapshotSignals).
func NewSignal[T comparable](s *Scope, name string, initial T) *signal.Signal[T] {
	sig := signal.New(name, initial)
	s.AddSignal(sig)
	s.registerNamedSignal(name, func() string { return fmt.Sprintf("%v", sig.Get()) })
	return sig
}
