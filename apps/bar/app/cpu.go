package app

import (
	"fmt"

	"toolkit/render"
	"toolkit/ui"
)

var cpuErrStyle = ui.NewStyle(
	ui.Foreground(ui.RGB(255, 0, 0)),
)

type CPUSegment struct {
	usage   float64
	pollErr error
}

func NewCPUSegment() *CPUSegment {
	return &CPUSegment{}
}

func (s *CPUSegment) Update(usage float64, err error) {
	s.usage = usage
	s.pollErr = err
}

func (s *CPUSegment) Usage() float64 { return s.usage }
func (s *CPUSegment) Err() error     { return s.pollErr }

func (s *CPUSegment) renderNode() *ui.Node {
	iconNode := ui.Image(IconCPUSource)

	var textNode *ui.Node
	if s.pollErr != nil {
		textNode = ui.Text("ERR", ui.WithStyle(cpuErrStyle))
	} else {
		textNode = ui.Text(fmt.Sprintf("%d%%", int(s.usage)))
	}

	return ui.View([]any{iconNode, textNode})
}

func (s *CPUSegment) Render() *render.RenderNode {
	tree := ui.Convert(s.renderNode())
	return &tree.Root
}
