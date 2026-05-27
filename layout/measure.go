package layout

import (
	"sync"
)

// MeasureCache is a bounded, concurrent-safe cache for measurement results.
// When the number of entries exceeds the maximum, all entries are cleared.
type MeasureCache struct {
	mu    sync.RWMutex
	max   int
	data  map[string]any
}

// NewMeasureCache creates a cache that holds at most max entries before clearing.
func NewMeasureCache(max int) *MeasureCache {
	if max < 1 {
		max = 1
	}
	return &MeasureCache{
		max:  max,
		data: make(map[string]any),
	}
}

// Get retrieves a value by key. The ok result indicates whether the key was found.
func (c *MeasureCache) Get(key string) (value any, ok bool) {
	c.mu.RLock()
	v, ok := c.data[key]
	c.mu.RUnlock()
	return v, ok
}

// Put stores a value by key. If the cache is full after insertion, all entries
// are cleared and the new entry is the only survivor.
func (c *MeasureCache) Put(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data[key] = value

	if len(c.data) > c.max {
		// Clear on overflow; keep only the new entry.
		c.data = map[string]any{key: value}
	}
}

// Len returns the current number of entries.
func (c *MeasureCache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.data)
}

// Clear removes all entries from the cache.
func (c *MeasureCache) Clear() {
	c.mu.Lock()
	c.data = make(map[string]any)
	c.mu.Unlock()
}
