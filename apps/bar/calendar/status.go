package calendar

import (
	"sync"
	"time"
)

// Status is the calendar sync health shown as a dot on the bar.
type Status int

const (
	// StatusIdle is the pre-first-sync state (gray dot, no data yet).
	StatusIdle Status = iota
	// StatusSyncing means a sync is in flight (green).
	StatusSyncing
	// StatusOK means the last sync succeeded (green).
	StatusOK
	// StatusDegraded means a transient failure occurred, e.g. network (yellow).
	StatusDegraded
	// StatusFailed means a chronic/blocking error: config/parse fault or
	// chronicThreshold consecutive transient failures (red).
	StatusFailed
)

// IsGreen reports whether the dot renders green (syncing or healthy).
func (s Status) IsGreen() bool { return s == StatusSyncing || s == StatusOK }

// IsYellow reports the transient/degraded state.
func (s Status) IsYellow() bool { return s == StatusDegraded }

// IsRed reports the chronic/failed state.
func (s Status) IsRed() bool { return s == StatusFailed }

// DefaultChronicThreshold is the number of consecutive transient failures that
// flips the dot from yellow to red.
const DefaultChronicThreshold = 3

// statusMachine tracks sync health with hysteresis: transient blips stay yellow
// until they either recover or cross the chronic threshold.
type statusMachine struct {
	mu               sync.Mutex
	status           Status
	consecutive      int
	chronicThreshold int
	lastOK           time.Time
	inFlight         bool
}

func newStatusMachine(threshold int) *statusMachine {
	if threshold <= 0 {
		threshold = DefaultChronicThreshold
	}
	return &statusMachine{status: StatusIdle, chronicThreshold: threshold}
}

// Begin marks a sync as in flight (green). Reentrancy: a second Begin is a no-op.
func (s *statusMachine) Begin() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inFlight = true
	s.status = StatusSyncing
}

// Success records a completed sync and clears any failure streak.
func (s *statusMachine) Success(at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inFlight = false
	s.consecutive = 0
	s.status = StatusOK
	if at.IsZero() {
		at = time.Now()
	}
	s.lastOK = at
}

// TransientError records a recoverable failure (network/timeout). Stays yellow
// until the chronic threshold is crossed, then flips red.
func (s *statusMachine) TransientError() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inFlight = false
	s.consecutive++
	if s.consecutive >= s.chronicThreshold {
		s.status = StatusFailed
		return
	}
	s.status = StatusDegraded
}

// FatalError records a blocking fault (config/parse). Immediately red and
// sticky until a successful sync clears it.
func (s *statusMachine) FatalError() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inFlight = false
	s.consecutive = s.chronicThreshold
	s.status = StatusFailed
}

func (s *statusMachine) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

func (s *statusMachine) LastOK() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastOK
}
