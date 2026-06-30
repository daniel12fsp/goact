package animation

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestEaseOutCubic(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want float64
	}{
		{-0.5, 0},
		{0, 0},
		{0.25, 1 - 0.75*0.75*0.75}, // 1 - 0.421875 = 0.578125
		{0.5, 1 - 0.5*0.5*0.5},     // 1 - 0.125 = 0.875
		{1, 1},
		{1.5, 1},
	}
	for _, c := range cases {
		if got := EaseOutCubic(c.in); got != c.want {
			t.Errorf("EaseOutCubic(%v) = %v, want %v", c.in, got, c.want)
		}
	}
	// Monotonic: easing never decreases as t increases.
	prev := -1.0
	for i := 0; i <= 100; i++ {
		v := EaseOutCubic(float64(i) / 100)
		if v < prev {
			t.Fatalf("EaseOutCubic not monotonic at %d%%: %v < %v", i, v, prev)
		}
		prev = v
	}
}

func TestRunZeroDurationDeliversFinal(t *testing.T) {
	t.Parallel()
	var got atomic.Value
	Run(context.Background(), realClock{}, 0, time.Millisecond, nil, func(p float64) {
		got.Store(p)
	})
	if v, ok := got.Load().(float64); !ok || v != 1 {
		t.Fatalf("Run zero-duration onStep = %v, want 1", got.Load())
	}
}

func TestRunCompletesAtOne(t *testing.T) {
	t.Parallel()
	var last atomic.Value
	done := make(chan struct{})
	go Run(context.Background(), realClock{}, 20*time.Millisecond, 2*time.Millisecond, nil, func(p float64) {
		last.Store(p)
		if p == 1 {
			close(done)
		}
	})
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not reach progress 1 within 1s")
	}
	if v, ok := last.Load().(float64); !ok || v != 1 {
		t.Fatalf("Run final progress = %v, want 1", last.Load())
	}
}

func TestRunCancelStops(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	called := atomic.Int32{}
	go Run(ctx, realClock{}, time.Second, 5*time.Millisecond, nil, func(float64) {
		called.Add(1)
	})
	cancel()
	time.Sleep(30 * time.Millisecond)
	before := called.Load()
	time.Sleep(40 * time.Millisecond)
	if after := called.Load(); after != before {
		t.Fatalf("onStep called after cancel: before=%d after=%d", before, after)
	}
}

func TestRunNilOnStepNoOp(t *testing.T) {
	t.Parallel()
	Run(context.Background(), realClock{}, 5*time.Millisecond, time.Millisecond, nil, nil)
}

type realClock struct{}

func (realClock) Now() time.Time                  { return time.Now() }
func (realClock) Since(t time.Time) time.Duration { return time.Since(t) }
