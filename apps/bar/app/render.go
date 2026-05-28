package app

import (
	"toolkit/flex"
	"toolkit/layout"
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

// DrawOps builds a slice of layout.DrawOp from the bar's render tree
// positioned within the given viewport. This is the same pipeline used
// by the snapshot path and feeds the X11 rasterizer.
func (b *Bar) DrawOps(viewport flex.Rect) []layout.DrawOp {
	node := b.Render()
	positioned, _ := layout.LayoutNode(node, viewport)
	return layout.BuildDrawOps(positioned)
}
