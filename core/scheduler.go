package core

import "time"

// Clock abstracts time sources for deterministic testing.
type Clock interface {
	Now() time.Time
	Since(t time.Time) time.Duration
}

// Scheduler schedules and drives frame work.
type Scheduler interface {
	// RequestFrame schedules a callback for the next frame.
	RequestFrame(fn func(now time.Time))
	// CancelFrame removes a pending frame callback.
	CancelFrame(fn func(now time.Time))
	// Run begins the event loop. It blocks until Stop is called.
	Run() error
	// Stop signals the event loop to exit.
	Stop()
}
