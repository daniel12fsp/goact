package core

import (
	"sync"
	"time"
)

// Memo is a thread-safe value memo that caches the result of a fetch function
// for a configurable TTL. Concurrent callers receive the cached value while
// it is fresh. Errors are not cached; they trigger a retry on the next Get.
type Memo[T any] struct {
	mu    sync.Mutex
	fetch func() (T, error)
	ttl   time.Duration

	value     T
	err       error
	fetchedAt time.Time
}

// NewMemo creates a Memo that calls fetch when the cached value is stale.
// ttl is the duration the cached value is considered fresh. Zero ttl means
// every Get calls fetch (no caching).
func NewMemo[T any](fetch func() (T, error), ttl time.Duration) *Memo[T] {
	return &Memo[T]{
		fetch: fetch,
		ttl:   ttl,
	}
}

// Get returns the cached value if it is still fresh, otherwise calls fetch,
// caches a successful result, and returns it. Errors are never cached — the
// next Get will call fetch again. Concurrent callers are serialised by the
// internal mutex; only one fetch runs at a time.
func (m *Memo[T]) Get() (T, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.ttl > 0 && !m.fetchedAt.IsZero() && time.Since(m.fetchedAt) < m.ttl {
		return m.value, nil
	}

	val, err := m.fetch()
	if err != nil {
		var zero T
		return zero, err
	}

	m.value = val
	m.err = nil
	m.fetchedAt = time.Now()
	return m.value, nil
}

// Invalidate clears the cached value. The next call to Get will call fetch.
func (m *Memo[T]) Invalidate() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fetchedAt = time.Time{}
}

// Stale reports whether the cached value has exceeded its TTL
// (or has never been fetched). Always true when ttl is zero.
func (m *Memo[T]) Stale() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ttl <= 0 || m.fetchedAt.IsZero() || time.Since(m.fetchedAt) >= m.ttl
}
