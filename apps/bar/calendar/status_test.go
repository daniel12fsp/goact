package calendar

import (
	"testing"
	"time"
)

func TestStatusTransitions(t *testing.T) {
	t.Parallel()
	m := newStatusMachine(3)
	if got := m.Status(); got != StatusIdle {
		t.Fatalf("initial = %v, want Idle", got)
	}

	m.Begin()
	if !m.Status().IsGreen() {
		t.Errorf("after Begin = %v, want green", m.Status())
	}

	m.Success(time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC))
	if m.Status() != StatusOK {
		t.Errorf("after Success = %v, want OK", m.Status())
	}

	// Two transient failures stay yellow (below threshold 3).
	m.TransientError()
	if !m.Status().IsYellow() {
		t.Errorf("after 1 transient = %v, want yellow", m.Status())
	}
	m.TransientError()
	if !m.Status().IsYellow() {
		t.Errorf("after 2 transient = %v, want yellow", m.Status())
	}
	// Third crosses the chronic threshold → red.
	m.TransientError()
	if !m.Status().IsRed() {
		t.Errorf("after 3 transient = %v, want red", m.Status())
	}

	// A success clears the streak back to green.
	m.Success(time.Now())
	if !m.Status().IsGreen() {
		t.Errorf("after recovery = %v, want green", m.Status())
	}
}

func TestStatusFatalIsImmediateRed(t *testing.T) {
	t.Parallel()
	m := newStatusMachine(3)
	m.Begin()
	m.FatalError()
	if !m.Status().IsRed() {
		t.Fatalf("after FatalError = %v, want red", m.Status())
	}
}

func TestStatusLastOK(t *testing.T) {
	t.Parallel()
	m := newStatusMachine(3)
	if !m.LastOK().IsZero() {
		t.Fatal("LastOK should be zero before first success")
	}
	ts := time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC)
	m.Success(ts)
	if !m.LastOK().Equal(ts) {
		t.Errorf("LastOK = %s, want %s", m.LastOK(), ts)
	}
}
