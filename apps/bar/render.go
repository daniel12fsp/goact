package bar

import (
	"toolkit/flex"
	"toolkit/render"
)

// Render builds the complete flex tree for the bar:
//
//	Outer flex.Row with JustifySpaceBetween
//	  └── Inner flex.Row with CPU -> Volume -> Datetime
func (b *Bar) Render() *render.RenderNode {
	cpuNode := b.cpu.Render()
	volNode := b.volume.Render()
	dtNode := b.datetime.Render()

	innerRow := flex.Row(cpuNode, volNode, dtNode)
	outerRow := flex.Row(innerRow)
	flex.WithContainer(outerRow, flex.WithJustifyContent(flex.JustifySpaceBetween))

	return outerRow
}
