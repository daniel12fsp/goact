package app

import (
	"context"
	"fmt"
	"time"

	"toolkit/signal"
	"toolkit/ui"
)

var (
	volErrStyle = ui.NewStyle(ui.Foreground(ui.RGB(255, 0, 0)))
	volMutedFg  = ui.NewStyle(ui.Foreground(ui.RGB(255, 0, 0)))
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
	return v
}

// Signals returns the test harness for signal access.
func (v *Volume) Signals() VolumeSignals { return v.signals }

// Mount starts the background volume poll goroutine.
func (v *Volume) Mount(ctx context.Context) error {
	v.ctx, v.cancel = context.WithCancel(ctx)
	go v.poll()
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
		textNode = ui.Text("ERR", ui.WithStyle(volErrStyle))
	case muted:
		textNode = ui.Text(fmt.Sprintf("%d%%", int(level)), ui.WithStyle(volMutedFg))
	default:
		textNode = ui.Text(fmt.Sprintf("%d%%", int(level)))
	}

	return ui.View([]any{ui.Image(iconSource), textNode},
		ui.OnClick(func() { v.svc.ToggleMute() }),
		ui.OnScrollUp(func() { v.svc.AdjustVolume(+5) }),
		ui.OnScrollDown(func() { v.svc.AdjustVolume(-5) }),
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
			v.signals.Level.Set(level)
			v.signals.Muted.Set(muted)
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
