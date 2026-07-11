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
	signal.Batch(func() {
		c.Usage.Set(usage)
		c.Err.Set(err)
		if !err {
			c.pollCount++
			if c.pollCount >= 2 {
				c.HasUsage.Set(true)
			}
		}
	})
}

// Render returns the CPU render tree.
func (c *CPU) Render(_ interface{}) *ui.Node {
	hasErr := c.Err.Get()
	hasUsage := c.HasUsage.Get()

	if hasErr || !hasUsage {
		return errorRow("cpu.svg")
	}

	usage := c.Usage.Get()
	return metricRow("cpu.svg", fmt.Sprintf("%.0f%%", usage),
		cpuSegmentStyle, cpuIconStyle, cpuTextStyle,
		"bar:cpu")
}
