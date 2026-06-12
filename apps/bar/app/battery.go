package app

import (
	"context"
	"fmt"
	"time"

	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// Battery renders battery state with blink at low capacity (<15%).
type Battery struct {
	Capacity  *signal.Signal[int]
	Status    *signal.Signal[string]
	HasInfo   *signal.Signal[bool]
	Err       *signal.Signal[bool]
	svc       BatteryService
	interval  time.Duration
	text      textMeasurer
	lastBlink time.Time
	blinkOn   bool

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultBatteryPollInterval is the default poll cadence (30s per spec).
const DefaultBatteryPollInterval = 30 * time.Second

// NewBattery creates a Battery component. Goroutine starts when Mount is called.
func NewBattery(svc BatteryService, pollInterval time.Duration) *Battery {
	b := &Battery{
		svc:      svc,
		interval: pollInterval,
		text:     defaultTextMeasurer,
	}
	b.Capacity = signal.New(0)
	b.Status = signal.New("")
	b.HasInfo = signal.New(false)
	b.Err = signal.New(false)
	if svc != nil {
		capacity, status, err := svc.Battery()
		if err == nil {
			b.Capacity.Set(capacity)
			b.Status.Set(status)
			b.HasInfo.Set(status != "")
		}
		b.Err.Set(err != nil)
	}
	return b
}

// Mount starts the background Battery poll goroutine.
func (b *Battery) Mount(ctx context.Context) error {
	b.ctx, b.cancel = context.WithCancel(ctx)
	if b.svc != nil {
		go b.poll()
	}
	return nil
}

// Unmount stops the poll goroutine.
func (b *Battery) Unmount() error {
	if b.cancel != nil {
		b.cancel()
	}
	return nil
}

// Render returns the Battery render tree per state machine.
func (b *Battery) Render() *ui.Node {
	hasInfo := b.HasInfo.Get()
	status := b.Status.Get()
	capacity := b.Capacity.Get()

	// Unavailable state: no battery hardware.
	if !hasInfo || status == "" {
		label := "N/A"
		return batteryRow(b.text, label,
			ui.Image("", ui.WithStyle(batteryIconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(label, ui.WithStyle(unavailableTextStyle), ui.ItemWidth(metricTextWidth(b.text, label)), ui.ItemHeight(16)),
		)
	}

	icon := "battery-discharging.svg"
	switch {
	case status == "Full" || capacity >= 100:
		icon = "battery-full.svg"
	case status == "Charging":
		icon = "battery-charging.svg"
	case capacity < 15:
		icon = "battery-low.svg"
	}

	// Full state.
	if capacity >= 100 || status == "Full" {
		label := fmt.Sprintf("%d%%", capacity)
		return batteryRow(b.text, label,
			ui.Image(icon, ui.WithStyle(batteryIconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(label, ui.WithStyle(batteryTextStyle), ui.ItemWidth(metricTextWidth(b.text, label)), ui.ItemHeight(16)),
		)
	}

	// Charging state.
	if status == "Charging" && capacity < 100 {
		label := fmt.Sprintf("%d%%", capacity)
		return batteryRow(b.text, label,
			ui.Image(icon, ui.WithStyle(batteryIconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(label, ui.WithStyle(batteryTextStyle), ui.ItemWidth(metricTextWidth(b.text, label)), ui.ItemHeight(16)),
		)
	}

	// Low (<15%) — blink icon only; keep percentage readable.
	if capacity < 15 && status != "Charging" {
		now := time.Now()
		if b.lastBlink.IsZero() || now.Sub(b.lastBlink) >= 600*time.Millisecond {
			b.blinkOn = !b.blinkOn
			b.lastBlink = now
		}
		iconStyle := ui.NewStyle(ui.Foreground(dangerRed))
		if b.blinkOn {
			iconStyle = ui.NewStyle(ui.Foreground(whiteDim))
		}
		label := fmt.Sprintf("%d%%", capacity)
		return batteryRow(b.text, label,
			ui.Image(icon, ui.WithStyle(iconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(label, ui.WithStyle(batteryTextStyle), ui.ItemWidth(metricTextWidth(b.text, label)), ui.ItemHeight(16)),
		)
	}

	// Non-blink Low state.
	if capacity < 15 {
		label := fmt.Sprintf("%d%%", capacity)
		return batteryRow(b.text, label,
			ui.Image(icon, ui.WithStyle(ui.NewStyle(ui.Foreground(dangerDark))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(label, ui.WithStyle(batteryTextStyle), ui.ItemWidth(metricTextWidth(b.text, label)), ui.ItemHeight(16)),
		)
	}

	// Warning (15-29%).
	if capacity < 30 {
		label := fmt.Sprintf("%d%%", capacity)
		return batteryRow(b.text, label,
			ui.Image("battery-discharging.svg", ui.WithStyle(ui.NewStyle(ui.Foreground(warningAmber))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(label, ui.WithStyle(batteryTextStyle), ui.ItemWidth(metricTextWidth(b.text, label)), ui.ItemHeight(16)),
		)
	}

	// Normal (>=30%, not charging, not full).
	label := fmt.Sprintf("%d%%", capacity)
	return batteryRow(b.text, label,
		ui.Image("battery-discharging.svg", ui.WithStyle(batteryIconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
		ui.Text(label, ui.WithStyle(batteryTextStyle), ui.ItemWidth(metricTextWidth(b.text, label)), ui.ItemHeight(16)),
	)
}

// batteryRow is the battery-specific container row.
func batteryRow(text textMeasurer, label string, children ...ui.NodeChild) *ui.Node {
	opts := []ui.Option{
		ui.WithStyle(batterySegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.Gap(moduleInnerGap),
		ui.ItemWidth(iconTextSegmentWidth(text, label, moduleInnerGap)),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:battery"),
	}
	return ui.Row(opts, children...)
}

func (b *Battery) poll() {
	ticker := time.NewTicker(b.interval)
	defer ticker.Stop()
	for {
		select {
		case <-b.ctx.Done():
			return
		case <-ticker.C:
			capacity, status, err := b.svc.Battery()
			if err == nil {
				b.Capacity.Set(capacity)
				b.Status.Set(status)
				b.HasInfo.Set(status != "")
			}
			b.Err.Set(err != nil)
		}
	}
}
