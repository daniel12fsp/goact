package components

import (
	"sync"
	"testing"
)

func TestRegistry_ConcurrentAccess_IsThreadSafe(t *testing.T) {
	r := NewRegistry()
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func(id WindowID) {
			defer wg.Done()
			r.Register(id, &mockComponent{})
			if _, ok := r.Lookup(id); !ok {
				t.Errorf("expected component for id %d", id)
			}
			r.Unregister(id)
		}(WindowID(i + 1))
	}
	wg.Wait()
	if got := r.Len(); got != 0 {
		t.Fatalf("expected empty registry, got %d", got)
	}
}
