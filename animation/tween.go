// Package animation provides time-based easing primitives for UI transitions.
//
// Tweening is signal-friendly: Run drives an eased 0→1 progression by invoking
// onStep on each tick. Callers feed the eased progress into a reactive signal;
// the framework's signal tracker re-renders on every step.
package animation

import (
	"context"
	"time"
)

// Clock reports elapsed time. core.Clock satisfies this interface structurally.
// Inject a fake in tests for deterministic elapsed-time sampling.
type Clock interface {
	Now() time.Time
	Since(t time.Time) time.Duration
}

// EaseOutCubic maps a linear time fraction t (0..1) to a decelerating cubic
// progress (0..1). t outside [0,1] is clamped.
func EaseOutCubic(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return 1 - (1-t)*(1-t)*(1-t)
}

// Run drives an eased progression from 0 to 1 over duration, invoking onStep
// with the eased progress roughly every interval.
//
// onStep(1) is always delivered on completion unless ctx is cancelled first.
// ease may be nil (defaults to EaseOutCubic). duration <= 0 delivers a single
// onStep(ease(1)) and returns.
//
// The ticker cadence uses real time; elapsed time is sampled from clock so
// tests can control progression timing via an injected clock when paired with a
// short duration. Run returns when the tween completes or ctx is cancelled.
func Run(ctx context.Context, clock Clock, duration, interval time.Duration, ease func(float64) float64, onStep func(float64)) {
	if onStep == nil {
		return
	}
	if ease == nil {
		ease = EaseOutCubic
	}
	if duration <= 0 {
		onStep(ease(1))
		return
	}
	if clock == nil {
		return
	}
	start := clock.Now()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			elapsed := clock.Since(start)
			if elapsed >= duration {
				onStep(ease(1))
				return
			}
			onStep(ease(float64(elapsed) / float64(duration)))
		}
	}
}
