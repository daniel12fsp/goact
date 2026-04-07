package module

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGoroutineLimitUnderLoad(t *testing.T) {
	mod := &testModule{
		name: "stress",
		outputFunc: func(ctx context.Context) (*RenderTree, error) {
			time.Sleep(50 * time.Millisecond)
			return &RenderTree{Root: &Node{Type: NodeText, Text: "test"}}, nil
		},
	}

	sandbox := NewSandbox(Limits{
		MaxGoroutines:   5,
		Timeout:         2 * time.Second,
		UpdateFrequency: time.Millisecond,
	})
	wrapped := WrapModule(mod, sandbox)

	var wg sync.WaitGroup
	var successCount int64
	var errorCount int64

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := context.Background()
			for j := 0; j < 10; j++ {
				_, err := wrapped.Output(ctx)
				if err != nil {
					atomic.AddInt64(&errorCount, 1)
				} else {
					atomic.AddInt64(&successCount, 1)
				}
			}
		}()
	}

	wg.Wait()

	if errorCount == 0 {
		t.Error("Expected some requests to fail due to goroutine limit")
	}

	if successCount == 0 {
		t.Error("Expected some requests to succeed")
	}

	t.Logf("Success: %d, Errors: %d", successCount, errorCount)
}

func TestMemoryLimitWithLargeOutputs(t *testing.T) {
	mod := &testModule{
		name: "memory_stress",
		outputFunc: func(ctx context.Context) (*RenderTree, error) {
			largeText := make([]byte, 1024*1024)
			for i := range largeText {
				largeText[i] = 'a'
			}

			tree := &RenderTree{
				Root: &Node{
					Type: NodeText,
					Text: string(largeText),
				},
			}
			return tree, nil
		},
	}

	sandbox := NewSandbox(Limits{
		MemoryBytes:     10 * 1024 * 1024,
		Timeout:         5 * time.Second,
		UpdateFrequency: time.Millisecond,
	})
	wrapped := WrapModule(mod, sandbox)

	ctx := context.Background()
	for i := 0; i < 5; i++ {
		tree, err := wrapped.Output(ctx)
		if err != nil {
			t.Logf("Output %d: error=%v", i, err)
		} else {
			t.Logf("Output %d: text_len=%d", i, len(tree.Root.Text))
		}
	}
}

func TestUpdateFrequencyThrottling(t *testing.T) {
	callCount := int64(0)

	mod := &testModule{
		name: "throttle_test",
		outputFunc: func(ctx context.Context) (*RenderTree, error) {
			atomic.AddInt64(&callCount, 1)
			return &RenderTree{Root: &Node{Type: NodeText, Text: "test"}}, nil
		},
	}

	sandbox := NewSandbox(Limits{
		UpdateFrequency: 100 * time.Millisecond,
		Timeout:         1 * time.Second,
	})
	wrapped := WrapModule(mod, sandbox)

	ctx := context.Background()

	start := time.Now()
	for i := 0; i < 5; i++ {
		_, _ = wrapped.Output(ctx)
	}
	elapsed := time.Since(start)

	expectedMin := time.Duration(4) * sandbox.limits.UpdateFrequency
	if elapsed < expectedMin {
		t.Errorf("Throttling not working: elapsed=%v, expected>=%v", elapsed, expectedMin)
	}

	t.Logf("Made 5 calls in %v, call count: %d", elapsed, atomic.LoadInt64(&callCount))
}

func TestTimeoutEnforcement(t *testing.T) {
	mod := &testModule{
		name:         "slow_module",
		neverReturns: true,
	}

	sandbox := NewSandbox(Limits{
		Timeout:         100 * time.Millisecond,
		UpdateFrequency: time.Millisecond,
	})
	wrapped := WrapModule(mod, sandbox)

	ctx := context.Background()

	start := time.Now()
	_, err := wrapped.Output(ctx)
	elapsed := time.Since(start)

	if err == nil {
		t.Error("Expected timeout error")
	}

	if elapsed > 2*sandbox.limits.Timeout {
		t.Errorf("Timeout not enforced: elapsed=%v", elapsed)
	}

	t.Logf("Timeout after %v", elapsed)
}

func TestConcurrentModuleAccess(t *testing.T) {
	mod := &testModule{
		name: "concurrent_test",
		outputFunc: func(ctx context.Context) (*RenderTree, error) {
			time.Sleep(10 * time.Millisecond)
			return &RenderTree{Root: &Node{Type: NodeText, Text: "test"}}, nil
		},
	}

	sandbox := NewSandbox(Limits{
		MaxGoroutines:   50,
		Timeout:         5 * time.Second,
		UpdateFrequency: time.Millisecond,
	})
	wrapped := WrapModule(mod, sandbox)

	var wg sync.WaitGroup
	var errorCount int64

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := context.Background()
			for j := 0; j < 10; j++ {
				tree, err := wrapped.Output(ctx)
				if err != nil {
					atomic.AddInt64(&errorCount, 1)
				} else if tree == nil {
					t.Error("Unexpected nil tree")
				}
			}
		}()
	}

	wg.Wait()

	t.Logf("Concurrent test completed. Errors: %d", errorCount)
}

func TestBurstLoad(t *testing.T) {
	mod := &testModule{
		name: "burst_test",
		outputFunc: func(ctx context.Context) (*RenderTree, error) {
			return &RenderTree{Root: &Node{Type: NodeText, Text: "test"}}, nil
		},
	}

	sandbox := NewSandbox(Limits{
		MaxGoroutines:   10,
		Timeout:         5 * time.Second,
		UpdateFrequency: time.Millisecond,
	})
	wrapped := WrapModule(mod, sandbox)

	ctx := context.Background()

	var wg sync.WaitGroup
	var successCount int64
	var errorCount int64

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := wrapped.Output(ctx)
			if err != nil {
				atomic.AddInt64(&errorCount, 1)
			} else {
				atomic.AddInt64(&successCount, 1)
			}
		}()
	}

	wg.Wait()

	t.Logf("Burst load: success=%d, errors=%d", successCount, errorCount)

	if errorCount == 0 && successCount > 0 {
		t.Log("Some requests handled")
	}
}

func TestResourceExhaustionRecovery(t *testing.T) {
	mod := &testModule{
		name:   "exhaustion_test",
		panics: false,
	}

	sandbox := NewSandbox(Limits{
		MaxGoroutines:   2,
		Timeout:         1 * time.Second,
		UpdateFrequency: time.Millisecond,
	})

	wrapped := WrapModule(mod, sandbox)

	ctx := context.Background()

	for i := 0; i < 10; i++ {
		tree, err := wrapped.Output(ctx)
		if err != nil {
			t.Logf("Call %d: error (expected for overload): %v", i, err)
		} else {
			_ = tree
		}
	}

	if sandbox.PanicCount() > 0 {
		t.Errorf("Unexpected panic count: %d", sandbox.PanicCount())
	}
}

func TestLongRunningStability(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping long-running test")
	}

	callCount := int64(0)

	mod := &testModule{
		name: "long_running",
		outputFunc: func(ctx context.Context) (*RenderTree, error) {
			atomic.AddInt64(&callCount, 1)
			return &RenderTree{Root: &Node{Type: NodeText, Text: "test"}}, nil
		},
	}

	sandbox := NewSandbox(Limits{
		MaxGoroutines:   10,
		Timeout:         5 * time.Second,
		UpdateFrequency: 10 * time.Millisecond,
	})
	wrapped := WrapModule(mod, sandbox)

	ctx := context.Background()

	for i := 0; i < 100; i++ {
		_, err := wrapped.Output(ctx)
		if err != nil {
			t.Errorf("Call %d failed: %v", i, err)
		}
	}

	t.Logf("Completed %d calls without error", atomic.LoadInt64(&callCount))
}
