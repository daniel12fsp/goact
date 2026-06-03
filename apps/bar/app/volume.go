package app

import (
	"fmt"

	"toolkit/dsl"
	"toolkit/image"
	"toolkit/render"
	"toolkit/styles"

	hbar "toolkit/headless/bar"
)

// VolumeSegment is a bar segment that displays audio volume.
// It polls a VolumeService and renders the appropriate volume icon together
// with the level, mute state, or error indicator.
// The container carries click (toggle mute) and scroll (+/-5) actions
// for immediate interaction.
type VolumeSegment struct {
	svc      hbar.VolumeService
	level    float64
	muted    bool
	pollErr  error
	textNode *render.RenderNode
	iconNode *render.RenderNode
}

// NewVolumeSegment creates a VolumeSegment backed by the given service.
func NewVolumeSegment(svc hbar.VolumeService) *VolumeSegment {
	return &VolumeSegment{svc: svc}
}

// Poll fetches the latest volume reading from the underlying service.
func (s *VolumeSegment) Poll() {
	level, muted, err := s.svc.Volume()
	s.level = level
	s.muted = muted
	s.pollErr = err
}

// Level returns the last polled volume level as a percentage [0, 100].
func (s *VolumeSegment) Level() float64 { return s.level }

// Muted returns whether audio was muted on the last poll.
func (s *VolumeSegment) Muted() bool { return s.muted }

// Err returns the last poll error, or nil.
func (s *VolumeSegment) Err() error { return s.pollErr }

// iconForLevel returns the appropriate icon source based on volume level
// and mute state. Muted always returns the muted icon. Otherwise the
// icon is selected by threshold: 0→muted, 1-33→low, 34-66→medium, 67+→high.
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

// Render builds the render tree for the volume segment.
//
// Normal state: volume icon + integer percent text with no special styling.
// Muted   state: muted icon + integer percent text with red foreground.
// Error   state: muted icon + red "ERR" text with no background.
//
// The container carries click (volume:toggle) and scroll (+5/-5) actions.
func (s *VolumeSegment) Render() *render.RenderNode {
	iconSource := iconForLevel(s.level, s.muted)
	iconNode := dsl.Image(image.Props{Source: iconSource})
	s.iconNode = iconNode

	var textNode *render.RenderNode
	switch {
	case s.pollErr != nil:
		textNode = dsl.Text("ERR", dsl.WithStyle(
			styles.WithForeground(styles.NewColor(255, 0, 0, 255)),
		))
	case s.muted:
		textNode = dsl.Text(fmt.Sprintf("%d%%", int(s.level)), dsl.WithStyle(
			styles.WithForeground(styles.NewColor(255, 0, 0, 255)),
		))
	default:
		textNode = dsl.Text(fmt.Sprintf("%d%%", int(s.level)))
	}
	s.textNode = textNode

	return &render.RenderNode{
		Kind: render.KindView,
		Actions: map[string]render.ActionID{
			"click":       "volume:toggle",
			"scroll-up":   "volume:scroll+5",
			"scroll-down": "volume:scroll-5",
		},
		Children: []render.RenderNode{*iconNode, *textNode},
	}
}
