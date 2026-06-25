package app

import (
	"fmt"

	"toolkit/signal"
	"toolkit/ui"
)

// CPU renders CPU usage from signals.
// Update is called by App.RunPollers. Two initial calls seed the delta.
type CPU struct {
	Usage    *signal.Signal[float64]
	HasUsage *signal.Signal[bool]
	Err      *signal.Signal[bool]

	pollCount int

	lastUsage, lastHasUsage, lastErr int
	cached                           *ui.Node
}

// NewCPU creates a CPU component.
func NewCPU() *CPU {
	return &CPU{
		Usage:    signal.New(0.0),
		HasUsage: signal.New(false),
		Err:      signal.New(false),
	}
}

// Update applies a new CPU reading. The first two calls seed the delta;
// HasUsage becomes true on the second successful call.
func (c *CPU) Update(usage float64, err bool) {
	c.Usage.Set(usage)
	c.Err.Set(err)
	if !err {
		c.pollCount++
		if c.pollCount >= 2 {
			c.HasUsage.Set(true)
		}
	}
}

// Render returns the CPU render tree.
func (c *CPU) Render(_ interface{}) *ui.Node {
	if c.Usage.Generation() == c.lastUsage && c.HasUsage.Generation() == c.lastHasUsage && c.Err.Generation() == c.lastErr && c.cached != nil {
		return c.cached
	}
	c.lastUsage = c.Usage.Generation()
	c.lastHasUsage = c.HasUsage.Generation()
	c.lastErr = c.Err.Generation()

	hasErr := c.Err.Get()
	hasUsage := c.HasUsage.Get()

	if hasErr || !hasUsage {
		c.cached = errorRow("cpu.svg")
		return c.cached
	}

	usage := c.Usage.Get()
	c.cached = metricRow("cpu.svg", fmt.Sprintf("%.0f%%", usage),
		cpuSegmentStyle, cpuIconStyle, cpuTextStyle,
		"bar:cpu")
	return c.cached
}
