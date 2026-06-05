package app

import (
	"context"
	"fmt"
	"time"

	"toolkit/signal"
	"toolkit/ui"
)

// CPUSignals exposes CPU component signals for testing.
type CPUSignals struct {
	Usage *signal.Signal[float64]
	Err   *signal.Signal[bool]
}

// CPU renders CPU usage from signals and runs its own poll goroutine.
type CPU struct {
	signals  CPUSignals
	svc      CPUService
	interval time.Duration

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultCPUPollInterval is the default poll cadence.
const DefaultCPUPollInterval = 2 * time.Second

// NewCPU creates a CPU. Goroutine starts when Mount is called.
func NewCPU(svc CPUService, pollInterval time.Duration) *CPU {
	c := &CPU{
		svc:      svc,
		interval: pollInterval,
	}
	c.signals.Usage = signal.New(0.0)
	c.signals.Err = signal.New(false)
	if svc != nil {
		usage, err := svc.CPU()
		if err == nil {
			c.signals.Usage.Set(usage)
		}
		c.signals.Err.Set(err != nil)
	}
	return c
}

func (c *CPU) Signals() CPUSignals { return c.signals }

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
	usage := c.signals.Usage.Get()
	hasErr := c.signals.Err.Get()

	var textNode *ui.Node
	if hasErr {
		textNode = ui.Text("ERR", ui.WithStyle(errTextStyle), ui.ItemWidth(cpuValueWidth), ui.ItemHeight(16))
	} else {
		textNode = ui.Text(fmt.Sprintf("%d%%", int(usage)), ui.WithStyle(metricTextStyle), ui.ItemWidth(cpuValueWidth), ui.ItemHeight(16))
	}

	return ui.Row(
		ui.WithStyle(cpuSegmentStyle),
		ui.AlignItems(ui.AlignCenter),
		ui.Gap(6),
		ui.ItemWidth(cpuSegmentWidth),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:cpu"),
		ui.Image(IconCPUSource, ui.WithStyle(cpuIconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize), ui.WithInstanceKey("bar:cpu-icon")),
		textNode,
	)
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
			if err == nil {
				c.signals.Usage.Set(usage)
			}
			c.signals.Err.Set(err != nil)
		}
	}
}
