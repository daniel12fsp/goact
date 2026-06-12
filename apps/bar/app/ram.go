package app

import (
	"context"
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

	svc       RAMService
	interval  time.Duration
	text      textMeasurer
	lastBlink time.Time
	blinkOn   bool

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultRAMPollInterval is the default poll cadence (2s per spec).
const DefaultRAMPollInterval = 2 * time.Second

// NewRAM creates a RAM component. Goroutine starts when Mount is called.
func NewRAM(svc RAMService, pollInterval time.Duration) *RAM {
	r := &RAM{
		svc:      svc,
		interval: pollInterval,
		text:     defaultTextMeasurer,
	}
	r.UsedGB = signal.New(0.0)
	r.TotalGB = signal.New(0.0)
	r.Percentage = signal.New(0)
	r.HasMetrics = signal.New(false)
	r.Err = signal.New(false)
	if svc != nil {
		usedGB, totalGB, pct, err := svc.RAM()
		if err == nil {
			r.UsedGB.Set(usedGB)
			r.TotalGB.Set(totalGB)
			r.Percentage.Set(pct)
			r.HasMetrics.Set(true)
		}
		r.Err.Set(err != nil)
	}
	return r
}

// Mount starts the background RAM poll goroutine.
func (r *RAM) Mount(ctx context.Context) error {
	r.ctx, r.cancel = context.WithCancel(ctx)
	if r.svc != nil {
		go r.poll()
	}
	return nil
}

// Unmount stops the poll goroutine.
func (r *RAM) Unmount() error {
	if r.cancel != nil {
		r.cancel()
	}
	return nil
}

// Render returns the RAM render tree per state machine.
func (r *RAM) Render() *ui.Node {
	hasErr := r.Err.Get()
	hasMetrics := r.HasMetrics.Get()

	// Error state.
	if hasErr || !hasMetrics {
		return errorRow(r.text, IconRAMSource)
	}

	usedGB := r.UsedGB.Get()
	totalGB := r.TotalGB.Get()
	pct := r.Percentage.Get()

	// ZeroTotal state.
	if totalGB == 0 {
		label := "0%"
		return ui.Row([]ui.Option{
			ui.WithStyle(ramSegmentStyle),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.JustifyContent(flex.JustifyCenter),
			ui.ItemWidth(textSegmentWidth(r.text, label)),
			ui.ItemHeight(barSegmentHeight),
			ui.WithInstanceKey("bar:ram"),
		},
			ui.Text(label, ui.WithStyle(ramTextStyle), ui.ItemWidth(metricTextWidth(r.text, label)), ui.ItemHeight(16)),
		)
	}

	// Normal / Blink states.
	if pct < 80 {
		// Normal state — reset blink.
		r.blinkOn = false
		r.lastBlink = time.Time{}
		label := fmt.Sprintf("%.1fG/%.1fG %d%%", usedGB, totalGB, pct)
		return metricRow(r.text, IconRAMSource, label,
			ramSegmentStyle, ramIconStyle, ramTextStyle,
			"bar:ram")
	}

	// Blink state: evaluate at render time.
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

	return metricRowWithStyles(r.text, IconRAMSource, label,
		ramSegmentStyle, iconStyle, textStyle,
		"bar:ram")
}

func (r *RAM) poll() {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-r.ctx.Done():
			return
		case <-ticker.C:
			usedGB, totalGB, pct, err := r.svc.RAM()
			if err == nil {
				r.UsedGB.Set(usedGB)
				r.TotalGB.Set(totalGB)
				r.Percentage.Set(pct)
				r.HasMetrics.Set(true)
			}
			r.Err.Set(err != nil)
		}
	}
}
