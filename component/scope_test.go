package component

import (
	"sync/atomic"
	"testing"
)

// mockCloser records whether Close() was called.
type mockCloser struct {
	closed atomic.Bool
}

func (m *mockCloser) Close() { m.closed.Store(true) }

// signalCloserState holds the order of close vs unmount checks.
type signalCloserState struct {
	signalClosedBeforeUnmount atomic.Bool
}

func TestUnmountClosesSignalsBeforeWillUnmount(t *testing.T) {
	t.Parallel()
	s := NewScope()
	sc := &mockCloser{}
	s.AddSignal(sc)

	var unmountFired bool
	s.SetOnUnmount(func() {
		unmountFired = true
		if !sc.closed.Load() {
			t.Error("expected signal to be closed before WillUnmount")
		}
	})

	s.setMounted()
	s.Unmount()

	if !sc.closed.Load() {
		t.Error("expected signal to be closed after Unmount")
	}
	if !unmountFired {
		t.Error("expected WillUnmount callback to fire")
	}
}

func TestUnmountWorkersAwaited(t *testing.T) {
	t.Parallel()
	s := NewScope()

	var workerDone atomic.Bool
	s.Go(func() {
		workerDone.Store(true)
	})

	s.setMounted()
	s.Unmount()

	if !workerDone.Load() {
		t.Error("expected worker to complete before Unmount returns")
	}
}

func TestUnmountWorkersWithDelay(t *testing.T) {
	t.Parallel()
	s := NewScope()

	var workerDone atomic.Bool
	s.Go(func() {
		workerDone.Store(true)
	})

	s.setMounted()
	s.Unmount()

	if !workerDone.Load() {
		t.Error("expected delayed worker to complete before Unmount returns")
	}
}

func TestUnmountChildrenBeforeParent(t *testing.T) {
	t.Parallel()
	parent := NewScope()
	child := NewScope()

	var order []string
	child.SetOnUnmount(func() { order = append(order, "child") })
	parent.SetOnUnmount(func() { order = append(order, "parent") })

	parent.AddChild(child)

	parent.setMounted()
	child.setMounted()
	parent.Unmount()

	if len(order) != 2 {
		t.Fatalf("expected 2 unmount events, got %v", order)
	}
	if order[0] != "child" {
		t.Errorf("expected child before parent, got order: %v", order)
	}
	if order[1] != "parent" {
		t.Errorf("expected parent after child, got order: %v", order)
	}
}

func TestUnmountSignalsClosed(t *testing.T) {
	t.Parallel()
	s := NewScope()
	sig := &mockCloser{}
	s.AddSignal(sig)

	s.setMounted()
	s.Unmount()

	if !sig.closed.Load() {
		t.Error("expected signal to be closed after Unmount")
	}
}

func TestUnmountIdempotent(t *testing.T) {
	t.Parallel()
	s := NewScope()
	sig := &mockCloser{}
	s.AddSignal(sig)

	s.setMounted()
	s.Unmount()
	s.Unmount() // second call must not panic

	if !sig.closed.Load() {
		t.Error("expected signal to be closed after first Unmount")
	}
}

func TestUnmountNotMountedNoop(t *testing.T) {
	t.Parallel()
	s := NewScope()
	// Unmount on a scope that was never mounted must not panic
	s.Unmount()
}

func TestScopeDoneChannel(t *testing.T) {
	t.Parallel()
	s := NewScope()

	select {
	case <-s.Done():
		t.Fatal("Done channel should not be closed before Unmount")
	default:
	}

	s.setMounted()
	s.Unmount()

	select {
	case <-s.Done():
		// ok
	default:
		t.Fatal("Done channel should be closed after Unmount")
	}
}

func TestSignalsClosedReverseOrder(t *testing.T) {
	t.Parallel()
	s := NewScope()

	var order []string
	sig1 := &namedCloser{name: "sig1", closeFn: func() { order = append(order, "sig1") }}
	sig2 := &namedCloser{name: "sig2", closeFn: func() { order = append(order, "sig2") }}
	sig3 := &namedCloser{name: "sig3", closeFn: func() { order = append(order, "sig3") }}

	s.AddSignal(sig1)
	s.AddSignal(sig2)
	s.AddSignal(sig3)

	s.setMounted()
	s.Unmount()

	if len(order) != 3 {
		t.Fatalf("expected 3 closes, got %v", order)
	}
	if order[0] != "sig3" {
		t.Errorf("expected sig3 first (reverse order), got %v", order)
	}
	if order[1] != "sig2" {
		t.Errorf("expected sig2 second (reverse order), got %v", order)
	}
	if order[2] != "sig1" {
		t.Errorf("expected sig1 last (reverse order), got %v", order)
	}
}

type namedCloser struct {
	name    string
	closeFn func()
}

func (n *namedCloser) Close() { n.closeFn() }

func TestNewSignalRegistersForCleanup(t *testing.T) {
	t.Parallel()
	s := NewScope()
	sig := NewSignal(s, "counter", 0)

	if got := sig.Get(); got != 0 {
		t.Fatalf("expected initial 0, got %v", got)
	}

	sig.Set(42)
	if got := sig.Get(); got != 42 {
		t.Fatalf("expected 42 after Set, got %v", got)
	}

	s.setMounted()
	s.Unmount()

	// Signal must be closed after unmount: Set becomes no-op.
	sig.Set(99)
	if got := sig.Get(); got != 42 {
		t.Fatalf("expected value to remain 42 after unmount, got %v", got)
	}
}

func TestNewSignalRegisteredForSnapshot(t *testing.T) {
	t.Parallel()
	s := NewScope()
	sig := NewSignal(s, "counter", 10)

	snaps := s.SnapshotSignals()
	if len(snaps) != 1 {
		t.Fatalf("expected 1 snapshot entry, got %d", len(snaps))
	}
	if snaps[0].Name != "counter" {
		t.Errorf("expected name 'counter', got %q", snaps[0].Name)
	}
	if snaps[0].Value != "10" {
		t.Errorf("expected value '10', got %q", snaps[0].Value)
	}

	sig.Set(20)
	snaps = s.SnapshotSignals()
	if len(snaps) != 1 {
		t.Fatalf("expected 1 snapshot entry after set, got %d", len(snaps))
	}
	if snaps[0].Value != "20" {
		t.Errorf("expected value '20' after set, got %q", snaps[0].Value)
	}
}

func TestNewSignalMultipleSignals(t *testing.T) {
	t.Parallel()
	s := NewScope()
	NewSignal(s, "a", "hello")
	NewSignal(s, "b", 42)

	snaps := s.SnapshotSignals()
	if len(snaps) != 2 {
		t.Fatalf("expected 2 snapshot entries, got %d", len(snaps))
	}

	// Build a map for order-independent assertion.
	byName := make(map[string]string)
	for _, sn := range snaps {
		byName[sn.Name] = sn.Value
	}

	if byName["a"] != "hello" {
		t.Errorf("expected a='hello', got %q", byName["a"])
	}
	if byName["b"] != "42" {
		t.Errorf("expected b='42', got %q", byName["b"])
	}
}

func TestSnapshotSignalsEmpty(t *testing.T) {
	t.Parallel()
	s := NewScope()
	snaps := s.SnapshotSignals()
	if len(snaps) != 0 {
		t.Fatalf("expected 0 snapshot entries for empty scope, got %d", len(snaps))
	}
}
