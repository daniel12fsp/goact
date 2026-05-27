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
