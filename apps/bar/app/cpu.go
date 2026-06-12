package app

import (
	"context"
	"fmt"
	"time"

	"toolkit/signal"
	"toolkit/ui"
)

// CPU renders CPU usage from signals and runs its own poll goroutine.
// First poll seeds the delta; second poll produces the first real value.
type CPU struct {
	Usage    *signal.Signal[float64]
	HasUsage *signal.Signal[bool]
	Err      *signal.Signal[bool]

	svc       CPUService
	interval  time.Duration
	text      textMeasurer
	pollCount int

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultCPUPollInterval is the default poll cadence (60s per spec).
const DefaultCPUPollInterval = 60 * time.Second

// NewCPU creates a CPU. Goroutine starts when Mount is called.
// Two initial fetches seed the delta so Render shows a real value immediately.
func NewCPU(svc CPUService, pollInterval time.Duration) *CPU {
	c := &CPU{
		svc:      svc,
		interval: pollInterval,
		text:     defaultTextMeasurer,
	}
	c.Usage = signal.New(0.0)
	c.HasUsage = signal.New(false)
	c.Err = signal.New(false)
	if svc != nil {
		// First call seeds the delta baseline.
		usage1, err1 := svc.CPU()
		c.paint(usage1, err1 != nil)
		// Second call produces the first real delta reading.
		if err1 == nil {
			usage2, err2 := svc.CPU()
			c.paint(usage2, err2 != nil)
		}
	}
	return c
}

// Mount starts the background CPU poll goroutine.
func (c *CPU) Mount(ctx context.Context) error {
	c.ctx, c.cancel = context.WithCancel(ctx)
	if c.svc != nil {
		go c.poll()
	}
	return nil
}

// Unmount stops the poll goroutine.
func (c *CPU) Unmount() error {
	if c.cancel != nil {
		c.cancel()
	}
	return nil
}

// Render returns the CPU render tree.
func (c *CPU) Render() *ui.Node {
	hasErr := c.Err.Get()
	hasUsage := c.HasUsage.Get()

	if hasErr || !hasUsage {
		return errorRow(c.text, IconCPUSource)
	}

	usage := c.Usage.Get()
	return metricRow(c.text, IconCPUSource, fmt.Sprintf("%.0f%%", usage),
		cpuSegmentStyle, cpuIconStyle, cpuTextStyle,
		"bar:cpu")
}

func (c *CPU) paint(usage float64, err bool) {
	c.Usage.Set(usage)
	c.Err.Set(err)
	if !err {
		c.pollCount++
		if c.pollCount >= 2 {
			c.HasUsage.Set(true)
		}
	}
}

func (c *CPU) poll() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			usage, err := c.svc.CPU()
			c.paint(usage, err != nil)
		}
	}
}
