package app

import (
	"context"
	"fmt"
	"time"

	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// DiskSignals exposes Disk component signals for testing.
type DiskSignals struct {
	UsedGB     *signal.Signal[float64]
	TotalGB    *signal.Signal[float64]
	Percentage *signal.Signal[int]
	HasMetrics *signal.Signal[bool]
	Err        *signal.Signal[bool]
}

// Disk renders disk usage for a configured mount point.
type Disk struct {
	signals    DiskSignals
	svc        DiskService
	mountPoint string
	interval   time.Duration
	text       textMeasurer

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultDiskPollInterval is the default poll cadence (30s per spec).
const DefaultDiskPollInterval = 30 * time.Second

// DefaultDiskMountPoint is the default mount point to monitor.
const DefaultDiskMountPoint = "/"

// NewDisk creates a Disk component. Goroutine starts when Mount is called.
func NewDisk(svc DiskService, mountPoint string, pollInterval time.Duration) *Disk {
	d := &Disk{
		svc:        svc,
		mountPoint: mountPoint,
		interval:   pollInterval,
		text:       defaultTextMeasurer,
	}
	d.signals.UsedGB = signal.New(0.0)
	d.signals.TotalGB = signal.New(0.0)
	d.signals.Percentage = signal.New(0)
	d.signals.HasMetrics = signal.New(false)
	d.signals.Err = signal.New(false)
	if svc != nil {
		usedGB, totalGB, pct, err := svc.Disk(mountPoint)
		if err == nil {
			d.signals.UsedGB.Set(usedGB)
			d.signals.TotalGB.Set(totalGB)
			d.signals.Percentage.Set(pct)
			d.signals.HasMetrics.Set(true)
		}
		d.signals.Err.Set(err != nil)
	}
	return d
}

// Signals returns the test harness for signal access.
func (d *Disk) Signals() DiskSignals { return d.signals }

// Mount starts the background Disk poll goroutine.
func (d *Disk) Mount(ctx context.Context) error {
	d.ctx, d.cancel = context.WithCancel(ctx)
	if d.svc != nil {
		go d.poll()
	}
	return nil
}

// Unmount stops the poll goroutine.
func (d *Disk) Unmount() error {
	if d.cancel != nil {
		d.cancel()
	}
	return nil
}

// Render returns the Disk render tree per state machine.
func (d *Disk) Render() *ui.Node {
	hasErr := d.signals.Err.Get()
	hasMetrics := d.signals.HasMetrics.Get()

	// Error state.
	if hasErr || !hasMetrics {
		return errorRow(d.text, IconDiskSource)
	}

	totalGB := d.signals.TotalGB.Get()

	// ZeroTotal state.
	if totalGB == 0 {
		label := "0%"
		return ui.Row([]ui.Option{
			ui.WithStyle(diskSegmentStyle),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.JustifyContent(flex.JustifyCenter),
			ui.ItemWidth(textSegmentWidth(d.text, label)),
			ui.ItemHeight(barSegmentHeight),
			ui.WithInstanceKey("bar:disk"),
		},
			ui.Text(label, ui.WithStyle(diskTextStyle), ui.ItemWidth(metricTextWidth(d.text, label)), ui.ItemHeight(16)),
		)
	}

	// Normal state.
	usedGB := d.signals.UsedGB.Get()
	pct := d.signals.Percentage.Get()
	label := fmt.Sprintf("%.1fG/%.1fG %d%%", usedGB, totalGB, pct)
	return metricRow(d.text, IconDiskSource, label,
		diskSegmentStyle, diskIconStyle, diskTextStyle,
		"bar:disk")
}

func (d *Disk) poll() {
	ticker := time.NewTicker(d.interval)
	defer ticker.Stop()
	for {
		select {
		case <-d.ctx.Done():
			return
		case <-ticker.C:
			usedGB, totalGB, pct, err := d.svc.Disk(d.mountPoint)
			if err == nil {
				d.signals.UsedGB.Set(usedGB)
				d.signals.TotalGB.Set(totalGB)
				d.signals.Percentage.Set(pct)
				d.signals.HasMetrics.Set(true)
			}
			d.signals.Err.Set(err != nil)
		}
	}
}
