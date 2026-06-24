package core

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestMemoReturnsCachedWithinTTL(t *testing.T) {
	t.Parallel()

	calls := 0
	m := NewMemo(func() (int, error) {
		calls++
		return calls, nil
	}, time.Hour)

	v1, err := m.Get()
	if err != nil || v1 != 1 {
		t.Fatalf("Get #1 = (%d, %v), want (1, nil)", v1, err)
	}

	v2, err := m.Get()
	if err != nil || v2 != 1 {
		t.Fatalf("Get #2 = (%d, %v), want (1, nil)", v2, err)
	}

	if calls != 1 {
		t.Fatalf("fetch called %d times, want 1", calls)
	}
}

func TestMemoRefreshesAfterTTL(t *testing.T) {
	t.Parallel()

	calls := 0
	m := NewMemo(func() (int, error) {
		calls++
		return calls, nil
	}, 10*time.Millisecond)

	v1, _ := m.Get()
	if v1 != 1 {
		t.Fatalf("Get #1 = %d, want 1", v1)
	}

	time.Sleep(15 * time.Millisecond)

	v2, _ := m.Get()
	if v2 != 2 {
		t.Fatalf("Get #2 = %d, want 2", v2)
	}

	if calls != 2 {
		t.Fatalf("fetch called %d times, want 2", calls)
	}
}

func TestMemoInvalidate(t *testing.T) {
	t.Parallel()

	calls := 0
	m := NewMemo(func() (int, error) {
		calls++
		return calls, nil
	}, time.Hour)

	m.Get() // 1
	m.Invalidate()
	m.Get() // 2

	if calls != 2 {
		t.Fatalf("fetch called %d times, want 2", calls)
	}
}

func TestMemoZeroTTLAlwaysFetches(t *testing.T) {
	t.Parallel()

	calls := 0
	m := NewMemo(func() (int, error) {
		calls++
		return calls, nil
	}, 0)

	for i := 0; i < 3; i++ {
		m.Get()
	}

	if calls != 3 {
		t.Fatalf("fetch called %d times, want 3", calls)
	}
}

func TestMemoErrorNotCached(t *testing.T) {
	t.Parallel()

	failCount := 0
	m := NewMemo(func() (int, error) {
		failCount++
		if failCount <= 2 {
			return 0, errors.New("transient")
		}
		return 42, nil
	}, time.Hour)

	_, err1 := m.Get()
	if err1 == nil {
		t.Fatal("Get #1: want error")
	}

	_, err2 := m.Get()
	if err2 == nil {
		t.Fatal("Get #2: want error")
	}

	v3, err3 := m.Get()
	if err3 != nil || v3 != 42 {
		t.Fatalf("Get #3 = (%d, %v), want (42, nil)", v3, err3)
	}

	if failCount != 3 {
		t.Fatalf("fetch called %d times, want 3", failCount)
	}
}

func TestMemoConcurrentAccess(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	calls := 0
	m := NewMemo(func() (int, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		time.Sleep(5 * time.Millisecond)
		return calls, nil
	}, time.Hour)

	var wg sync.WaitGroup
	const n = 10
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := m.Get()
			if err != nil || v == 0 {
				t.Errorf("Get = (%d, %v)", v, err)
			}
		}()
	}
	wg.Wait()

	mu.Lock()
	c := calls
	mu.Unlock()
	if c != 1 {
		t.Fatalf("fetch called %d times with %d concurrent calls, want 1", c, n)
	}
}

func TestMemoStale(t *testing.T) {
	t.Parallel()

	m := NewMemo(func() (int, error) { return 1, nil }, 10*time.Millisecond)

	if !m.Stale() {
		t.Fatal("Stale = false before first fetch, want true")
	}

	m.Get()
	if m.Stale() {
		t.Fatal("Stale = true immediately after fetch, want false")
	}

	time.Sleep(15 * time.Millisecond)
	if !m.Stale() {
		t.Fatal("Stale = false after TTL, want true")
	}
}

func BenchmarkMemoGetHit(b *testing.B) {
	m := NewMemo(func() (int, error) { return 42, nil }, time.Hour)
	m.Get() // prime cache

	b.ResetTimer()
	for b.Loop() {
		m.Get()
	}
}

func BenchmarkMemoGetMiss(b *testing.B) {
	m := NewMemo(func() (int, error) { return 42, nil }, 0)

	b.ResetTimer()
	for b.Loop() {
		m.Get()
	}
}
