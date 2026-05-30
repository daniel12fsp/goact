package layout

import (
	"fmt"
	"math"
	"sync"
)

// IntrinsicMeasurement holds deterministic content measurements required by
// CSS flex sizing. All values are in float64 pixels and must be finite and >= 0.
type IntrinsicMeasurement struct {
	// PreferredWidth is the preferred content width.
	PreferredWidth float64

	// PreferredHeight is the preferred content height.
	PreferredHeight float64

	// MinContentWidth is the minimum content width before overflow.
	MinContentWidth float64

	// MinContentHeight is the minimum content height before overflow.
	MinContentHeight float64

	// MaxContentWidth is the maximum content width when no wrapping occurs.
	MaxContentWidth float64

	// MaxContentHeight is the maximum content height when no wrapping occurs.
	MaxContentHeight float64

	// FirstBaseline is the first baseline offset from the content box top.
	FirstBaseline float64

	// HasBaseline reports whether the content exposes a real baseline.
	HasBaseline bool
}

// ErrInvalidMeasurement is returned when an IntrinsicMeasurement field is
// non-finite or negative.
type ErrInvalidMeasurement struct {
	Field string
	Value float64
}

func (e *ErrInvalidMeasurement) Error() string {
	return fmt.Sprintf("layout: invalid measurement %s = %v (must be finite and >= 0)", e.Field, e.Value)
}

// Validate checks that all numeric fields are finite and >= 0.
// Returns nil if valid, or an error describing the first invalid field.
func (m IntrinsicMeasurement) Validate() error {
	if math.IsNaN(m.PreferredWidth) || math.IsInf(m.PreferredWidth, 0) || m.PreferredWidth < 0 {
		return &ErrInvalidMeasurement{Field: "PreferredWidth", Value: m.PreferredWidth}
	}
	if math.IsNaN(m.PreferredHeight) || math.IsInf(m.PreferredHeight, 0) || m.PreferredHeight < 0 {
		return &ErrInvalidMeasurement{Field: "PreferredHeight", Value: m.PreferredHeight}
	}
	if math.IsNaN(m.MinContentWidth) || math.IsInf(m.MinContentWidth, 0) || m.MinContentWidth < 0 {
		return &ErrInvalidMeasurement{Field: "MinContentWidth", Value: m.MinContentWidth}
	}
	if math.IsNaN(m.MinContentHeight) || math.IsInf(m.MinContentHeight, 0) || m.MinContentHeight < 0 {
		return &ErrInvalidMeasurement{Field: "MinContentHeight", Value: m.MinContentHeight}
	}
	if math.IsNaN(m.MaxContentWidth) || math.IsInf(m.MaxContentWidth, 0) || m.MaxContentWidth < 0 {
		return &ErrInvalidMeasurement{Field: "MaxContentWidth", Value: m.MaxContentWidth}
	}
	if math.IsNaN(m.MaxContentHeight) || math.IsInf(m.MaxContentHeight, 0) || m.MaxContentHeight < 0 {
		return &ErrInvalidMeasurement{Field: "MaxContentHeight", Value: m.MaxContentHeight}
	}
	if math.IsNaN(m.FirstBaseline) || math.IsInf(m.FirstBaseline, 0) || m.FirstBaseline < 0 {
		return &ErrInvalidMeasurement{Field: "FirstBaseline", Value: m.FirstBaseline}
	}
	return nil
}

// Measurer provides deterministic intrinsic sizes and baselines for text,
// image, and custom render nodes without depending on renderer implementations.
type Measurer interface {
	// MeasureText returns intrinsic measurements for the given text string.
	// The text is measured against the toolkit bitmap font metrics.
	MeasureText(text string) IntrinsicMeasurement

	// MeasureImage returns intrinsic measurements for the given image source.
	MeasureImage(source string) (IntrinsicMeasurement, error)

	// MeasureCustom returns intrinsic measurements for a custom node payload.
	MeasureCustom(payload any) (IntrinsicMeasurement, error)
}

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

// SynthesizeBaseline returns a baseline offset for an item that does not have
// a real baseline. The CSS spec says items without a baseline synthesize one
// from their border box. We use the bottom of the content-box as the
// synthesized baseline, which equals the item's cross size.
//
// If the measurement has a real baseline (HasBaseline==true), the real value
// is returned unchanged.
func SynthesizeBaseline(m IntrinsicMeasurement, crossSize float64) float64 {
	if m.HasBaseline {
		return m.FirstBaseline
	}
	if crossSize < 0 {
		return 0
	}
	return crossSize
}
