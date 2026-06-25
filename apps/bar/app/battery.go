package app

import (
	"fmt"
	"time"

	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// Battery renders battery state with blink at low capacity (<15%).
const batteryStatusCharging = "Charging"

type Battery struct {
	Capacity *signal.Signal[int]
	Status   *signal.Signal[string]
	HasInfo  *signal.Signal[bool]
	Err      *signal.Signal[bool]

	lastBlink time.Time
	blinkOn   bool

	lastCap, lastStatus, lastInfo, lastBattErr int
	cached                                     *ui.Node
}

// NewBattery creates a Battery component.
func NewBattery() *Battery {
	return &Battery{
		Capacity: signal.New(0),
		Status:   signal.New(""),
		HasInfo:  signal.New(false),
		Err:      signal.New(false),
	}
}

func (b *Battery) sameGeneration() bool {
	return b.Capacity.Generation() == b.lastCap && b.Status.Generation() == b.lastStatus && b.HasInfo.Generation() == b.lastInfo && b.Err.Generation() == b.lastBattErr
}

func (b *Battery) saveGeneration() {
	b.lastCap = b.Capacity.Generation()
	b.lastStatus = b.Status.Generation()
	b.lastInfo = b.HasInfo.Generation()
	b.lastBattErr = b.Err.Generation()
}

// Render returns the Battery render tree per state machine.
func (b *Battery) Render(_ interface{}) *ui.Node {
	if b.tryReturnCached() {
		return b.cached
	}
	return b.renderUncached()
}

func (b *Battery) tryReturnCached() bool {
	hasInfo := b.HasInfo.Get()
	status := b.Status.Get()
	capacity := b.Capacity.Get()
	blinking := hasInfo && status != "" && capacity < 15 && status != batteryStatusCharging
	if blinking {
		b.saveGeneration()
		return false
	}
	if !b.sameGeneration() || b.cached == nil {
		b.saveGeneration()
		return false
	}
	return true
}

func (b *Battery) renderUncached() *ui.Node {
	hasInfo := b.HasInfo.Get()
	status := b.Status.Get()
	capacity := b.Capacity.Get()

	if !hasInfo || status == "" {
		label := "N/A"
		b.cached = batteryRow(
			ui.Image("", ui.WithStyle(batteryIconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(label, ui.WithStyle(unavailableTextStyle), ui.ItemHeight(16)),
		)
		return b.cached
	}

	icon := "battery-discharging.svg"
	switch {
	case status == "Full" || capacity >= 100:
		icon = "battery-full.svg"
	case status == batteryStatusCharging:
		icon = "battery-charging.svg"
	case capacity < 15:
		icon = "battery-low.svg"
	}

	if capacity >= 100 || status == "Full" {
		label := fmt.Sprintf("%d%%", capacity)
		b.cached = batteryRow(
			ui.Image(icon, ui.WithStyle(batteryIconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(label, ui.WithStyle(batteryTextStyle), ui.ItemHeight(16)),
		)
		return b.cached
	}

	if status == batteryStatusCharging && capacity < 100 {
		label := fmt.Sprintf("%d%%", capacity)
		b.cached = batteryRow(
			ui.Image(icon, ui.WithStyle(batteryIconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(label, ui.WithStyle(batteryTextStyle), ui.ItemHeight(16)),
		)
		return b.cached
	}

	if capacity < 15 && status != batteryStatusCharging {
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
		b.cached = batteryRow(
			ui.Image(icon, ui.WithStyle(iconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(label, ui.WithStyle(batteryTextStyle), ui.ItemHeight(16)),
		)
		return b.cached
	}

	if capacity < 15 {
		label := fmt.Sprintf("%d%%", capacity)
		b.cached = batteryRow(
			ui.Image(icon, ui.WithStyle(ui.NewStyle(ui.Foreground(dangerDark))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(label, ui.WithStyle(batteryTextStyle), ui.ItemHeight(16)),
		)
		return b.cached
	}

	if capacity < 30 {
		label := fmt.Sprintf("%d%%", capacity)
		b.cached = batteryRow(
			ui.Image("battery-discharging.svg", ui.WithStyle(ui.NewStyle(ui.Foreground(warningAmber))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text(label, ui.WithStyle(batteryTextStyle), ui.ItemHeight(16)),
		)
		return b.cached
	}

	label := fmt.Sprintf("%d%%", capacity)
	b.cached = batteryRow(
		ui.Image("battery-discharging.svg", ui.WithStyle(batteryIconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
		ui.Text(label, ui.WithStyle(batteryTextStyle), ui.ItemHeight(16)),
	)
	return b.cached
}

func batteryRow(children ...ui.NodeChild) *ui.Node {
	return ui.Row([]ui.Option{
		ui.WithStyle(batterySegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.Gap(moduleInnerGap),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:battery"),
	}, children...)
}
