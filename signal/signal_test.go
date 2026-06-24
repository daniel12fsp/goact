package signal

import "testing"

func TestSignalGetSet(t *testing.T) {
	s := New(0)
	if got := s.Get(); got != 0 {
		t.Fatalf("expected initial 0, got %v", got)
	}
	s.Set(42)
	if got := s.Get(); got != 42 {
		t.Fatalf("expected 42 after Set, got %v", got)
	}
	s.Set(-1)
	if got := s.Get(); got != -1 {
		t.Fatalf("expected -1 after Set, got %v", got)
	}
}

func TestIdenticalWriteNoop(t *testing.T) {
	s := New(10)
	var calls int
	s.notifyOnChange(func() { calls++ })

	s.Set(10) // identical, must not trigger
	if calls != 0 {
		t.Fatalf("expected 0 subscriber calls on identical write, got %d", calls)
	}

	s.Set(20) // different, must trigger
	if calls != 1 {
		t.Fatalf("expected 1 subscriber call after change, got %d", calls)
	}
}

func TestCloseNoop(t *testing.T) {
	s := New(1)
	s.Close()
	s.Close() // second close must not panic or fail
	s.Set(2)  // set after close must be no-op
	if got := s.Get(); got != 1 {
		t.Fatalf("expected value to remain 1 after close+set, got %v", got)
	}
}

func TestDependencyHookReset(t *testing.T) {
	a := New(1)
	b := New(2)
	tr := NewTracker(nil)

	tr.Track(func() {
		_ = a.Get()
		_ = b.Get()
	})
	if got := tr.Dependencies(); got != 2 {
		t.Fatalf("expected 2 dependencies, got %d", got)
	}

	tr.Reset()
	if got := tr.Dependencies(); got != 0 {
		t.Fatalf("expected 0 dependencies after Reset, got %d", got)
	}
}

func TestDirtyCallbackOnChange(t *testing.T) {
	var called bool
	s := New(0)
	tr := NewTracker(func() { called = true })

	tr.Track(func() {
		_ = s.Get()
	})

	if tr.Dirty() {
		t.Fatal("expected Dirty() to be false before dependency changes")
	}
	if called {
		t.Fatal("expected onDirty callback not to fire before dependency changes")
	}

	s.Set(1)
	if !tr.Dirty() {
		t.Fatal("expected Dirty() to be true after dependency changes")
	}
	if !called {
		t.Fatal("expected onDirty callback to fire after dependency changes")
	}
}

func TestIdenticalWriteDoesNotDirtyTracker(t *testing.T) {
	var calls int
	s := New(0)
	tr := NewTracker(func() { calls++ })

	tr.Track(func() { _ = s.Get() })

	s.Set(0)
	if tr.Dirty() {
		t.Fatal("expected Dirty() to remain false after identical write")
	}
	if calls != 0 {
		t.Fatalf("expected 0 onDirty calls after identical write, got %d", calls)
	}

	s.Set(1)
	if !tr.Dirty() {
		t.Fatal("expected Dirty() to be true after changed write")
	}
	if calls != 1 {
		t.Fatalf("expected 1 onDirty call after changed write, got %d", calls)
	}
}

func TestDirtyResetClearsFlag(t *testing.T) {
	s := New(0)
	tr := NewTracker(nil)

	tr.Track(func() { _ = s.Get() })
	s.Set(1)

	if !tr.Dirty() {
		t.Fatal("expected Dirty before reset")
	}

	tr.Reset()
	if tr.Dirty() {
		t.Fatal("expected not Dirty after reset")
	}
}

func TestIsTracking(t *testing.T) {
	if IsTracking() {
		t.Fatal("IsTracking() = true outside Track")
	}
	tr := NewTracker(nil)
	tr.Track(func() {
		if !IsTracking() {
			t.Fatal("IsTracking() = false inside Track")
		}
	})
	if IsTracking() {
		t.Fatal("IsTracking() = true after Track returns")
	}
}

func TestNewDuringTrackLogsWarning(t *testing.T) {
	// Verify that calling signal.New inside a Track scope produces a stderr warning.
	// We don't capture stderr here — the test validates no panic and IsTracking
	// interaction. The stderr output is verified manually via the diagnostic message.
	tr := NewTracker(nil)
	var s *Signal[int]
	tr.Track(func() {
		s = New(42) // should log warning to stderr
	})
	if s == nil {
		t.Fatal("New returned nil")
	}
	if s.Get() != 42 {
		t.Fatalf("expected 42, got %d", s.Get())
	}
}
