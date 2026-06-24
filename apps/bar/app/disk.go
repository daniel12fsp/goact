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
	hasErr := d.Err.Get()
	hasMetrics := d.HasMetrics.Get()

	if hasErr || !hasMetrics {
		return errorRow("disk.svg")
	}

	totalGB := d.TotalGB.Get()

	if totalGB == 0 {
		return ui.Row([]ui.Option{
			ui.WithStyle(diskSegmentStyle),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.JustifyContent(flex.JustifyCenter),
			ui.ItemHeight(barSegmentHeight),
			ui.WithInstanceKey("bar:disk"),
		},
			ui.Text("0%", ui.WithStyle(diskTextStyle), ui.ItemHeight(16)),
		)
	}

	usedGB := d.UsedGB.Get()
	pct := d.Percentage.Get()
	label := fmt.Sprintf("%.1fG/%.1fG %d%%", usedGB, totalGB, pct)
	return metricRow("disk.svg", label,
		diskSegmentStyle, diskIconStyle, diskTextStyle,
		"bar:disk")
}
