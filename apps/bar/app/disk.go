package app

import (
	"fmt"

	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// Disk renders disk usage for a configured mount point.
type Disk struct {
	UsedGB     *signal.Signal[float64]
	TotalGB    *signal.Signal[float64]
	Percentage *signal.Signal[int]
	HasMetrics *signal.Signal[bool]
	Err        *signal.Signal[bool]

	lastUsedGB, lastTotalGB, lastPct, lastMetrics, lastErr int
	cached                                                 *ui.Node
}

// NewDisk creates a Disk component.
func NewDisk() *Disk {
	return &Disk{
		UsedGB:     signal.New(0.0),
		TotalGB:    signal.New(0.0),
		Percentage: signal.New(0),
		HasMetrics: signal.New(false),
		Err:        signal.New(false),
	}
}

// Render returns the Disk render tree per state machine.
func (d *Disk) Render(_ interface{}) *ui.Node {
	if d.UsedGB.Generation() == d.lastUsedGB && d.TotalGB.Generation() == d.lastTotalGB && d.Percentage.Generation() == d.lastPct && d.HasMetrics.Generation() == d.lastMetrics && d.Err.Generation() == d.lastErr && d.cached != nil {
		return d.cached
	}
	d.lastUsedGB = d.UsedGB.Generation()
	d.lastTotalGB = d.TotalGB.Generation()
	d.lastPct = d.Percentage.Generation()
	d.lastMetrics = d.HasMetrics.Generation()
	d.lastErr = d.Err.Generation()

	hasErr := d.Err.Get()
	hasMetrics := d.HasMetrics.Get()

	if hasErr || !hasMetrics {
		d.cached = errorRow("disk.svg")
		return d.cached
	}

	totalGB := d.TotalGB.Get()

	if totalGB == 0 {
		d.cached = ui.Row([]ui.Option{
			ui.WithStyle(diskSegmentStyle),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.JustifyContent(flex.JustifyCenter),
			ui.ItemHeight(barSegmentHeight),
			ui.WithInstanceKey("bar:disk"),
		},
			ui.Text("0%", ui.WithStyle(diskTextStyle), ui.ItemHeight(16)),
		)
		return d.cached
	}

	usedGB := d.UsedGB.Get()
	pct := d.Percentage.Get()
	label := fmt.Sprintf("%.1fG/%.1fG %d%%", usedGB, totalGB, pct)
	d.cached = metricRow("disk.svg", label,
		diskSegmentStyle, diskIconStyle, diskTextStyle,
		"bar:disk")
	return d.cached
}
