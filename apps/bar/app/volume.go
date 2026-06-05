package app

import (
	"context"
	"fmt"
	"time"

	toolkitimage "toolkit/image"
	"toolkit/signal"
	"toolkit/ui"
)

var (
	volErrStyle = ui.NewStyle(ui.Foreground(ui.RGB(255, 0, 0)))
	volMutedFg  = ui.NewStyle(ui.Foreground(ui.RGB(255, 0, 0)))
)

// VolumeSignals exposes Volume segment signals for testing.
type VolumeSignals struct {
	Level *signal.Signal[float64]
	Muted *signal.Signal[bool]
	Err   *signal.Signal[bool]
}

// VolumeSegment renders volume level from signals and runs its own poll goroutine.
type VolumeSegment struct {
	signals  VolumeSignals
	svc      VolumeService
	icon     *toolkitimage.Component
	interval time.Duration

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultVolumePollInterval is the default poll cadence.
const DefaultVolumePollInterval = 500 * time.Millisecond

// NewVolumeSegment creates a VolumeSegment. Goroutine starts when Start is called.
func NewVolumeSegment(svc VolumeService, imgProvider toolkitimage.PixelProvider, pollInterval time.Duration) *VolumeSegment {
	s := &VolumeSegment{
		svc:      svc,
		icon:     toolkitimage.NewWithProvider(IconVolumeMutedSource, imgProvider),
		interval: pollInterval,
	}
	s.signals.Level = signal.New("vol.level", 0.0)
	s.signals.Muted = signal.New("vol.muted", false)
	s.signals.Err = signal.New("vol.err", false)
	return s
}

// Signals returns the test harness for signal access.
func (s *VolumeSegment) Signals() VolumeSignals { return s.signals }

// Icon returns the image component for test provider injection.
func (s *VolumeSegment) Icon() *toolkitimage.Component { return s.icon }

// Level returns the current volume level.
func (s *VolumeSegment) Level() float64 { return s.signals.Level.Get() }

// Muted returns the current mute state.
func (s *VolumeSegment) Muted() bool { return s.signals.Muted.Get() }

// HasErr returns whether there is a poll error.
func (s *VolumeSegment) HasErr() bool { return s.signals.Err.Get() }

// Start begins the background volume poll goroutine.
func (s *VolumeSegment) Start(ctx context.Context) {
	s.ctx, s.cancel = context.WithCancel(ctx)
	go s.poll()
}

// Close stops the poll goroutine.
func (s *VolumeSegment) Close() {
	if s.cancel != nil {
		s.cancel()
	}
}

// Render returns the volume segment render tree.
func (s *VolumeSegment) Render() *ui.Node {
	level := s.signals.Level.Get()
	muted := s.signals.Muted.Get()
	hasErr := s.signals.Err.Get()

	iconSource := iconForLevel(level, muted)
	s.icon.SetSource(iconSource)

	iconNode := s.icon.Render(nil)

	var textNode *ui.Node
	switch {
	case hasErr:
		textNode = ui.Text("ERR", ui.WithStyle(volErrStyle))
	case muted:
		textNode = ui.Text(fmt.Sprintf("%d%%", int(level)), ui.WithStyle(volMutedFg))
	default:
		textNode = ui.Text(fmt.Sprintf("%d%%", int(level)))
	}

	return ui.View([]any{iconNode, textNode})
}

func (s *VolumeSegment) poll() {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			level, muted, err := s.svc.Volume()
			s.signals.Level.Set(level)
			s.signals.Muted.Set(muted)
			s.signals.Err.Set(err != nil)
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
