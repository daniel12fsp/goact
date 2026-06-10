package app

import (
	"context"
	"fmt"
	"time"

	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// VolumeSignals exposes Volume component signals for testing.
type VolumeSignals struct {
	Level *signal.Signal[float64]
	Muted *signal.Signal[bool]
	Err   *signal.Signal[bool]
}

// Volume renders volume level from signals and runs its own poll goroutine.
// State machine: Error → MutedDisplay → LowVolume → MediumVolume → HighVolume.
type Volume struct {
	signals  VolumeSignals
	svc      VolumeService
	interval time.Duration
	text     textMeasurer

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultVolumePollInterval is the default poll cadence (2s per spec).
const DefaultVolumePollInterval = 2 * time.Second

// NewVolume creates a Volume. Goroutine starts when Mount is called.
func NewVolume(svc VolumeService, pollInterval time.Duration) *Volume {
	v := &Volume{
		svc:      svc,
		interval: pollInterval,
		text:     defaultTextMeasurer,
	}
	v.signals.Level = signal.New(0.0)
	v.signals.Muted = signal.New(false)
	v.signals.Err = signal.New(false)
	if svc != nil {
		level, muted, err := svc.Volume()
		if err == nil {
			v.signals.Level.Set(level)
			v.signals.Muted.Set(muted)
		}
		v.signals.Err.Set(err != nil)
	}
	return v
}

// Signals returns the test harness for signal access.
func (v *Volume) Signals() VolumeSignals { return v.signals }

// Mount starts the background volume poll goroutine.
func (v *Volume) Mount(ctx context.Context) error {
	v.ctx, v.cancel = context.WithCancel(ctx)
	if v.svc != nil {
		go v.poll()
	}
	return nil
}

// Unmount stops the poll goroutine.
func (v *Volume) Unmount() error {
	if v.cancel != nil {
		v.cancel()
	}
	return nil
}

// Render returns the volume render tree per state machine.
func (v *Volume) Render() *ui.Node {
	level := v.signals.Level.Get()
	muted := v.signals.Muted.Get()
	hasErr := v.signals.Err.Get()

	if hasErr {
		return errorRow(v.text, IconVolumeMutedSource)
	}

	iconSource := iconForLevel(level, muted)
	label := fmt.Sprintf("%d%%", int(level))
	textStyle := volumeTextStyle
	iconStyle := volumeIconStyle

	if muted || level == 0 {
		textStyle = mutedTextStyle
		iconStyle = ui.Extend(volumeIconStyle, ui.Foreground(dangerRed))
	}

	textNode := ui.Text(label, ui.WithStyle(textStyle), ui.ItemWidth(metricTextWidth(v.text, label)), ui.ItemHeight(16))

	return ui.Row([]ui.Option{
		ui.WithStyle(volumeSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.Gap(moduleInnerGap),
		ui.ItemWidth(iconTextSegmentWidth(v.text, label, moduleInnerGap)),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:volume"),
		ui.OnClick(func() {
			if v.svc != nil {
				v.svc.ToggleMute()
				v.svc.LaunchMixer()
				v.refresh()
			}
		}),
		ui.OnScrollUp(func() {
			if v.svc != nil {
				v.svc.AdjustVolume(+5)
				v.refresh()
			}
		}),
		ui.OnScrollDown(func() {
			if v.svc != nil {
				v.svc.AdjustVolume(-5)
				v.refresh()
			}
		}),
	},
		ui.Image(iconSource, ui.WithStyle(iconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize), ui.WithInstanceKey("bar:volume-icon")),
		textNode,
	)
}

// refresh immediately re-reads the current volume state from the service
// and updates signals so the visual responds without waiting for the next poll.
func (v *Volume) refresh() {
	level, muted, err := v.svc.Volume()
	if err == nil {
		v.signals.Level.Set(level)
		v.signals.Muted.Set(muted)
	}
	v.signals.Err.Set(err != nil)
}

func (v *Volume) poll() {
	ticker := time.NewTicker(v.interval)
	defer ticker.Stop()
	for {
		select {
		case <-v.ctx.Done():
			return
		case <-ticker.C:
			level, muted, err := v.svc.Volume()
			if err == nil {
				v.signals.Level.Set(level)
				v.signals.Muted.Set(muted)
			}
			v.signals.Err.Set(err != nil)
		}
	}
}

func iconForLevel(level float64, muted bool) string {
	if muted || level == 0 {
		return IconVolumeMutedSource
	}
	switch {
	case level < 30:
		return IconVolumeLowSource
	case level < 70:
		return IconVolumeMediumSource
	default:
		return IconVolumeHighSource
	}
}
