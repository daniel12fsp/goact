// Package testkit provides testing utilities and helpers for deterministic
// UI toolkit tests.
package testkit

import "time"

// Clock implements core.Clock with manual time control.
// Use Advance() to move time forward in deterministic tests.
type Clock struct {
	now time.Time
}

// NewClock returns a Clock starting at the zero time.
func NewClock() *Clock {
	return &Clock{}
}

// NewClockAt returns a Clock starting at the given time.
func NewClockAt(t time.Time) *Clock {
	return &Clock{now: t}
}

// Now returns the current fake time.
func (c *Clock) Now() time.Time { return c.now }

// Since returns the elapsed time between t and the current fake time.
func (c *Clock) Since(t time.Time) time.Duration { return c.now.Sub(t) }

// Advance moves the clock forward by d. Negative durations are clamped to zero.
func (c *Clock) Advance(d time.Duration) {
	if d < 0 {
		d = 0
	}
	c.now = c.now.Add(d)
}

// Set sets the clock to an absolute time.
func (c *Clock) Set(t time.Time) { c.now = t }
