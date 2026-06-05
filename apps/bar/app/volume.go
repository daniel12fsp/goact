package app

import (
	"context"
	"fmt"
	"time"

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
type Volume struct {
	signals  VolumeSignals
	svc      VolumeService
	interval time.Duration

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultVolumePollInterval is the default poll cadence.
const DefaultVolumePollInterval = 500 * time.Millisecond

// NewVolume creates a Volume. Goroutine starts when Mount is called.
func NewVolume(svc VolumeService, pollInterval time.Duration) *Volume {
	v := &Volume{
		svc:      svc,
		interval: pollInterval,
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

// Render returns the volume render tree.
func (v *Volume) Render() *ui.Node {
	level := v.signals.Level.Get()
	muted := v.signals.Muted.Get()
	hasErr := v.signals.Err.Get()

	iconSource := iconForLevel(level, muted)

	var textNode *ui.Node
	switch {
	case hasErr:
		textNode = ui.Text("ERR", ui.WithStyle(errTextStyle), ui.ItemWidth(volumeValueWidth), ui.ItemHeight(16))
	case muted:
		textNode = ui.Text(fmt.Sprintf("%d%%", int(level)), ui.WithStyle(mutedTextStyle), ui.ItemWidth(volumeValueWidth), ui.ItemHeight(16))
	default:
		textNode = ui.Text(fmt.Sprintf("%d%%", int(level)), ui.WithStyle(metricTextStyle), ui.ItemWidth(volumeValueWidth), ui.ItemHeight(16))
	}

	return ui.Row(
		ui.WithStyle(volumeSegmentStyle),
		ui.AlignItems(ui.AlignCenter),
		ui.Gap(6),
		ui.ItemWidth(volumeSegmentWidth),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:volume"),
		ui.OnClick(func() {
			if v.svc != nil {
				v.svc.ToggleMute()
			}
		}),
		ui.OnScrollUp(func() {
			if v.svc != nil {
				v.svc.AdjustVolume(+5)
			}
		}),
		ui.OnScrollDown(func() {
			if v.svc != nil {
				v.svc.AdjustVolume(-5)
			}
		}),
		ui.Image(iconSource, ui.WithStyle(volumeIconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize), ui.WithInstanceKey("bar:volume-icon")),
		textNode,
	)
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
	case level <= 33:
		return IconVolumeLowSource
	case level <= 66:
		return IconVolumeMediumSource
	default:
		return IconVolumeHighSource
	}
}
