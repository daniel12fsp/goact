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

	lastUsedGB, lastTotalGB, lastPct, lastMetrics, lastErr int
	cached                                                 *ui.Node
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

	// High-usage blink: always re-render because blink state depends on wall time.
	pct := r.Percentage.Get()
	blinking := !hasErr && hasMetrics && pct >= 80
	if !blinking && r.UsedGB.Generation() == r.lastUsedGB && r.TotalGB.Generation() == r.lastTotalGB && r.Percentage.Generation() == r.lastPct && r.HasMetrics.Generation() == r.lastMetrics && r.Err.Generation() == r.lastErr && r.cached != nil {
		return r.cached
	}
	r.lastUsedGB = r.UsedGB.Generation()
	r.lastTotalGB = r.TotalGB.Generation()
	r.lastPct = r.Percentage.Generation()
	r.lastMetrics = r.HasMetrics.Generation()
	r.lastErr = r.Err.Generation()

	if hasErr || !hasMetrics {
		r.cached = errorRow("ram.svg")
		return r.cached
	}

	usedGB := r.UsedGB.Get()
	totalGB := r.TotalGB.Get()

	if totalGB == 0 {
		r.cached = ui.Row([]ui.Option{
			ui.WithStyle(ramSegmentStyle),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.JustifyContent(flex.JustifyCenter),
			ui.ItemHeight(barSegmentHeight),
			ui.WithInstanceKey("bar:ram"),
		},
			ui.Text("0%", ui.WithStyle(ramTextStyle), ui.ItemHeight(16)),
		)
		return r.cached
	}

	if pct < 80 {
		r.blinkOn = false
		r.lastBlink = time.Time{}
		label := fmt.Sprintf("%.1fG/%.1fG %d%%", usedGB, totalGB, pct)
		r.cached = metricRow("ram.svg", label,
			ramSegmentStyle, ramIconStyle, ramTextStyle,
			"bar:ram")
		return r.cached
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

	r.cached = metricRowWithStyles("ram.svg", label,
		ramSegmentStyle, iconStyle, textStyle,
		"bar:ram")
	return r.cached
}
