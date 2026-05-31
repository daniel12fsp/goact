package app

import (
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
)

// Render builds the complete flex tree for the bar:
//
//	Outer flex.Row with space-between
//	  └── Inner flex.Row with CPU -> Volume -> Datetime
func (b *Bar) Render() *render.RenderNode {
	cpuNode := b.cpu.Render()
	volNode := b.volume.Render()
	dtNode := b.datetime.Render()

	return flex.Must(flex.NewRow(
		flex.Child(flex.Must(flex.NewRow(
			flex.Child(cpuNode),
			flex.Child(volNode),
			flex.Child(dtNode),
		).Node())),
	).JustifyContent("space-between").Node())
}

// DrawOps builds a slice of layout.DrawOp from the bar's render tree
// positioned within the given viewport. This is the same pipeline used
// by the snapshot path and feeds the X11 rasterizer.
func (b *Bar) DrawOps(viewport flex.Rect) []layout.DrawOp {
	node := b.Render()
	positioned, _ := layout.LayoutNode(node, viewport)
	return layout.BuildDrawOps(positioned)
}
