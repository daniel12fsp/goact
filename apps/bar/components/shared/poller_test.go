package shared

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestPollerTriggerRunsSingleLoop(t *testing.T) {
	var p Poller
	ctx := context.Background()
	var refreshCount int32
	var updateCount int32

	p.Trigger(ctx, 10*time.Millisecond, time.Second, func() {
		atomic.AddInt32(&refreshCount, 1)
	}, func() {
		atomic.AddInt32(&updateCount, 1)
	})
	p.Trigger(ctx, 10*time.Millisecond, time.Second, func() {
		atomic.AddInt32(&refreshCount, 1)
	}, func() {
		atomic.AddInt32(&updateCount, 1)
	})

	time.Sleep(35 * time.Millisecond)
	p.Stop()

	if got := atomic.LoadInt32(&refreshCount); got < 2 {
		t.Fatalf("expected polling refreshes, got %d", got)
	}
	if got := atomic.LoadInt32(&updateCount); got < 2 {
		t.Fatalf("expected polling updates, got %d", got)
	}
}

func TestPollerStopAndRestart(t *testing.T) {
	var p Poller
	ctx := context.Background()
	var updates int32

	p.Trigger(ctx, 10*time.Millisecond, time.Second, nil, func() {
		atomic.AddInt32(&updates, 1)
	})
	time.Sleep(35 * time.Millisecond)
	beforeStop := atomic.LoadInt32(&updates)
	if beforeStop < 2 {
		t.Fatalf("expected updates before stop, got %d", beforeStop)
	}

	p.Stop()
	time.Sleep(30 * time.Millisecond)
	afterStop := atomic.LoadInt32(&updates)
	time.Sleep(30 * time.Millisecond)
	afterSettled := atomic.LoadInt32(&updates)
	if afterSettled != afterStop {
		t.Fatalf("expected updates to settle after stop, got %d then %d", afterStop, afterSettled)
	}

	p.Start(ctx)
	p.Trigger(ctx, 10*time.Millisecond, time.Second, nil, func() {
		atomic.AddInt32(&updates, 1)
	})
	time.Sleep(20 * time.Millisecond)
	afterRestart := atomic.LoadInt32(&updates)
	if afterRestart <= afterSettled {
		t.Fatalf("expected updates after restart, got before=%d after=%d", afterSettled, afterRestart)
	}

	p.Stop()
}
