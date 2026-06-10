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
	if err := validateField("PreferredWidth", m.PreferredWidth); err != nil {
		return err
	}
	if err := validateField("PreferredHeight", m.PreferredHeight); err != nil {
		return err
	}
	if err := validateField("MinContentWidth", m.MinContentWidth); err != nil {
		return err
	}
	if err := validateField("MinContentHeight", m.MinContentHeight); err != nil {
		return err
	}
	if err := validateField("MaxContentWidth", m.MaxContentWidth); err != nil {
		return err
	}
	if err := validateField("MaxContentHeight", m.MaxContentHeight); err != nil {
		return err
	}
	return validateField("FirstBaseline", m.FirstBaseline)
}

func validateField(name string, v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return &ErrInvalidMeasurement{Field: name, Value: v}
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
	MeasureCustom(payload interface{}) (IntrinsicMeasurement, error)
}

// MeasureCache is a bounded, concurrent-safe cache for measurement results.
// When the number of entries exceeds the maximum, all entries are cleared.
type MeasureCache[V any] struct {
	mu         sync.RWMutex
	maxEntries int
	data       map[string]V
}

// NewMeasureCache creates a cache that holds at most maxEntries before clearing.
func NewMeasureCache[V any](maxEntries int) *MeasureCache[V] {
	if maxEntries < 1 {
		maxEntries = 1
	}
	return &MeasureCache[V]{
		maxEntries: maxEntries,
		data:       make(map[string]V),
	}
}

// Get retrieves a value by key. The ok result indicates whether the key was found.
func (c *MeasureCache[V]) Get(key string) (value V, ok bool) {
	c.mu.RLock()
	v, ok := c.data[key]
	c.mu.RUnlock()
	return v, ok
}

// Put stores a value by key. If the cache is full after insertion, all entries
// are cleared and the new entry is the only survivor.
func (c *MeasureCache[V]) Put(key string, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data[key] = value

	if len(c.data) > c.maxEntries {
		// Clear on overflow; keep only the new entry.
		c.data = map[string]V{key: value}
	}
}

// Len returns the current number of entries.
func (c *MeasureCache[V]) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.data)
}

// Clear removes all entries from the cache.
func (c *MeasureCache[V]) Clear() {
	c.mu.Lock()
	c.data = make(map[string]V)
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
