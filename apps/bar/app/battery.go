package app

import (
	"context"
	"fmt"
	"time"

	"toolkit/signal"
	"toolkit/ui"
)

// BatterySignals exposes Battery component signals for testing.
type BatterySignals struct {
	Capacity *signal.Signal[int]
	Status   *signal.Signal[string]
	HasInfo  *signal.Signal[bool]
	Err      *signal.Signal[bool]
}

// Battery renders battery state with blink at low capacity (<15%).
type Battery struct {
	signals   BatterySignals
	svc       BatteryService
	interval  time.Duration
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
	}
	b.signals.Capacity = signal.New(0)
	b.signals.Status = signal.New("")
	b.signals.HasInfo = signal.New(false)
	b.signals.Err = signal.New(false)
	if svc != nil {
		capacity, status, err := svc.Battery()
		if err == nil {
			b.signals.Capacity.Set(capacity)
			b.signals.Status.Set(status)
			b.signals.HasInfo.Set(status != "")
		}
		b.signals.Err.Set(err != nil)
	}
	return b
}

// Signals returns the test harness for signal access.
func (b *Battery) Signals() BatterySignals { return b.signals }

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
	hasInfo := b.signals.HasInfo.Get()
	status := b.signals.Status.Get()
	capacity := b.signals.Capacity.Get()

	// Unavailable state: no battery hardware.
	if !hasInfo || status == "" {
		return batteryRow(
			ui.Image("", ui.WithStyle(ui.NewStyle(ui.Foreground(batteryTextColor))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text("N/A", ui.WithStyle(unavailableTextStyle), ui.ItemWidth(batteryValueWidth), ui.ItemHeight(16)),
		)
	}

	icon := IconBatteryDischarging
	switch {
	case status == "Full" || capacity >= 100:
		icon = IconBatteryFull
	case status == "Charging":
		icon = IconBatteryCharging
	case capacity < 15:
		icon = IconBatteryLow
	}

	// Full state.
	if capacity >= 100 || status == "Full" {
		return batteryRow(
			ui.Image(icon, ui.WithStyle(ui.NewStyle(ui.Foreground(batteryTextColor))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(fmt.Sprintf("%d%%", capacity), ui.WithStyle(ui.NewStyle(ui.Foreground(batteryTextColor), ui.FontSize(12), ui.Bold)),
				ui.ItemWidth(batteryValueWidth), ui.ItemHeight(16)),
		)
	}

	// Charging state.
	if status == "Charging" && capacity < 100 {
		return batteryRow(
			ui.Image(icon, ui.WithStyle(ui.NewStyle(ui.Foreground(batteryTextColor))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(fmt.Sprintf("%d%%", capacity), ui.WithStyle(ui.NewStyle(ui.Foreground(batteryTextColor), ui.FontSize(12), ui.Bold)),
				ui.ItemWidth(batteryValueWidth), ui.ItemHeight(16)),
		)
	}

	// Low (<15%) — with blink.
	if capacity < 15 && status != "Charging" {
		now := time.Now()
		if b.lastBlink.IsZero() || now.Sub(b.lastBlink) >= 600*time.Millisecond {
			b.blinkOn = !b.blinkOn
			b.lastBlink = now
		}
		if b.blinkOn {
			return batteryRow(
				ui.Image(icon, ui.WithStyle(ui.NewStyle(ui.Foreground(whiteDim))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			)
		}
		return batteryRow(
			ui.Image(icon, ui.WithStyle(ui.NewStyle(ui.Foreground(dangerRed))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
		)
	}

	// Non-blink Low state.
	if capacity < 15 {
		return batteryRow(
			ui.Image(icon, ui.WithStyle(ui.NewStyle(ui.Foreground(dangerDark))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(fmt.Sprintf("%d%%", capacity), ui.WithStyle(ui.NewStyle(ui.Foreground(dangerDark), ui.FontSize(12), ui.Bold)),
				ui.ItemWidth(batteryValueWidth), ui.ItemHeight(16)),
		)
	}

	// Warning (15-29%).
	if capacity < 30 {
		return batteryRow(
			ui.Image(IconBatteryDischarging, ui.WithStyle(ui.NewStyle(ui.Foreground(warningAmber))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(fmt.Sprintf("%d%%", capacity), ui.WithStyle(ui.NewStyle(ui.Foreground(warningAmber), ui.FontSize(12), ui.Bold)),
				ui.ItemWidth(batteryValueWidth), ui.ItemHeight(16)),
		)
	}

	// Normal (>=30%, not charging, not full).
	return batteryRow(
		ui.Image(IconBatteryDischarging, ui.WithStyle(ui.NewStyle(ui.Foreground(batteryTextColor))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
		ui.Text(fmt.Sprintf("%d%%", capacity), ui.WithStyle(ui.NewStyle(ui.Foreground(batteryTextColor), ui.FontSize(12), ui.Bold)),
			ui.ItemWidth(batteryValueWidth), ui.ItemHeight(16)),
	)
}

// batteryRow is the battery-specific container row.
func batteryRow(children ...any) *ui.Node {
	args := []any{
		ui.WithStyle(batterySegmentStyle),
		ui.AlignItems(ui.AlignCenter),
		ui.Gap(4),
		ui.ItemWidth(batterySegmentWidth),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:battery"),
	}
	for _, c := range children {
		if c != nil {
			args = append(args, c)
		}
	}
	return ui.Row(args...)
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
				b.signals.Capacity.Set(capacity)
				b.signals.Status.Set(status)
				b.signals.HasInfo.Set(status != "")
			}
			b.signals.Err.Set(err != nil)
		}
	}
}
