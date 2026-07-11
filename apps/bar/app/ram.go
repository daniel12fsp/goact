package app

import (
	"fmt"
	"time"

	"toolkit/flex"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/ui"
)

// RAM renders memory usage with a blink state machine at >=80%.
type RAM struct {
	UsedGB     *signal.Signal[float64]
	TotalGB    *signal.Signal[float64]
	Percentage *signal.Signal[int]
	HasMetrics *signal.Signal[bool]
	Err        *signal.Signal[bool]

	lastBlink time.Time
	blinkOn   bool
}

// NewRAM creates a RAM component.
func NewRAM() *RAM {
	return &RAM{
		UsedGB:     signal.New(0.0),
		TotalGB:    signal.New(0.0),
		Percentage: signal.New(0),
		HasMetrics: signal.New(false),
		Err:        signal.New(false),
	}
}

// Render returns the RAM render tree per state machine.
func (r *RAM) Render(_ interface{}) *ui.Node {
	hasErr := r.Err.Get()
	hasMetrics := r.HasMetrics.Get()
	pct := r.Percentage.Get()

	if hasErr || !hasMetrics {
		return errorRow("ram.svg")
	}

	totalGB := r.TotalGB.Get()
	if totalGB == 0 {
		return ui.Row([]ui.Option{
			ui.WithStyle(ramSegmentStyle),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.JustifyContent(flex.JustifyCenter),
			ui.ItemHeight(barSegmentHeight),
			ui.WithInstanceKey("bar:ram"),
		},
			ui.Text("0%", ui.WithStyle(ramTextStyle), ui.ItemHeight(16)),
		)
	}

	usedGB := r.UsedGB.Get()

	if pct < 80 {
		r.blinkOn = false
		r.lastBlink = time.Time{}
		label := fmt.Sprintf("%.1fG/%.1fG %d%%", usedGB, totalGB, pct)
		return metricRow("ram.svg", label,
			ramSegmentStyle, ramIconStyle, ramTextStyle,
			"bar:ram")
	}

	now := time.Now()
	if r.lastBlink.IsZero() || now.Sub(r.lastBlink) >= 500*time.Millisecond {
		r.blinkOn = !r.blinkOn
		r.lastBlink = now
	}

	label := fmt.Sprintf("%.1fG/%.1fG %d%%", usedGB, totalGB, pct)
	var textStyle, iconStyle styles.Descriptor

	if r.blinkOn {
		textStyle = dimmedTextStyle
		iconStyle = ui.NewStyle(ui.Foreground(dangerDimRed), ui.Radius(0))
	} else {
		textStyle = opaqueRedTextStyle
		iconStyle = ui.NewStyle(ui.Foreground(dangerRed), ui.Radius(0))
	}

	return metricRowWithStyles("ram.svg", label,
		ramSegmentStyle, iconStyle, textStyle,
		"bar:ram")
}
