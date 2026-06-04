package app

import (
	"fmt"

	"toolkit/signal"
	"toolkit/ui"
)

var (
	volErrStyle = ui.NewStyle(ui.Foreground(ui.RGB(255, 0, 0)))
	volMutedFg  = ui.NewStyle(ui.Foreground(ui.RGB(255, 0, 0)))
)

// VolumeSegment renders volume level from signals.
type VolumeSegment struct {
	level *signal.Signal[float64]
	muted *signal.Signal[bool]
	err   *signal.Signal[bool]
}

// NewVolumeSegment creates a VolumeSegment bound to the given signals.
func NewVolumeSegment(level *signal.Signal[float64], muted, err *signal.Signal[bool]) *VolumeSegment {
	return &VolumeSegment{level: level, muted: muted, err: err}
}

// Level returns the current volume level for testing.
func (s *VolumeSegment) Level() float64 { return s.level.Get() }

// Muted returns the current mute state for testing.
func (s *VolumeSegment) Muted() bool { return s.muted.Get() }

// HasErr returns whether there is a poll error for testing.
func (s *VolumeSegment) HasErr() bool { return s.err.Get() }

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

// Render returns the volume segment render tree.
func (s *VolumeSegment) Render() *ui.Node {
	level := s.level.Get()
	muted := s.muted.Get()
	hasErr := s.err.Get()

	iconSource := iconForLevel(level, muted)
	iconNode := ui.Image(iconSource)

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
