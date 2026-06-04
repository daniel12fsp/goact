package app

import (
	"fmt"

	"toolkit/render"
	"toolkit/ui"
)

var (
	volErrStyle = ui.NewStyle(ui.Foreground(ui.RGB(255, 0, 0)))
	volMutedFg  = ui.NewStyle(ui.Foreground(ui.RGB(255, 0, 0)))
)

type VolumeSegment struct {
	level   float64
	muted   bool
	pollErr error
}

func NewVolumeSegment() *VolumeSegment {
	return &VolumeSegment{}
}

func (s *VolumeSegment) Update(level float64, muted bool, err error) {
	s.level = level
	s.muted = muted
	s.pollErr = err
}

func (s *VolumeSegment) Level() float64 { return s.level }
func (s *VolumeSegment) Muted() bool    { return s.muted }
func (s *VolumeSegment) Err() error     { return s.pollErr }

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

func (s *VolumeSegment) renderNode() *ui.Node {
	iconSource := iconForLevel(s.level, s.muted)
	iconNode := ui.Image(iconSource)

	var textNode *ui.Node
	switch {
	case s.pollErr != nil:
		textNode = ui.Text("ERR", ui.WithStyle(volErrStyle))
	case s.muted:
		textNode = ui.Text(fmt.Sprintf("%d%%", int(s.level)), ui.WithStyle(volMutedFg))
	default:
		textNode = ui.Text(fmt.Sprintf("%d%%", int(s.level)))
	}

	return ui.View([]any{iconNode, textNode})
}

func (s *VolumeSegment) Render() *render.RenderNode {
	tree := ui.Convert(s.renderNode())
	root := &tree.Root
	root.Actions = map[string]render.ActionID{
		"click":       "volume:toggle",
		"scroll-up":   "volume:scroll+5",
		"scroll-down": "volume:scroll-5",
	}
	return root
}
