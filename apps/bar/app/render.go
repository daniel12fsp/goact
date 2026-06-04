package app

import (
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"

	hbar "toolkit/headless/bar"
)

type Bar struct {
	cpuSvc   hbar.CPUService
	volSvc   hbar.VolumeService
	clkSvc   hbar.ClockService
	cpu      *CPUSegment
	volume   *VolumeSegment
	datetime *DatetimeSegment
	runtime  *core.Runtime
}

func NewBar(cpuSvc hbar.CPUService, volSvc hbar.VolumeService, clkSvc hbar.ClockService, rt *core.Runtime) *Bar {
	return &Bar{
		cpuSvc:   cpuSvc,
		volSvc:   volSvc,
		clkSvc:   clkSvc,
		cpu:      NewCPUSegment(),
		volume:   NewVolumeSegment(),
		datetime: NewDatetimeSegment(),
		runtime:  rt,
	}
}

func (b *Bar) Poll() {
	usage, err := b.cpuSvc.CPU()
	b.cpu.Update(usage, err)

	level, muted, err := b.volSvc.Volume()
	b.volume.Update(level, muted, err)

	b.datetime.Update(b.clkSvc.Now())
	b.runtime.MarkDirty()
}

func (b *Bar) NodeIdentity() string              { return "bar" }
func (b *Bar) HandleEvent(evt core.Event)        {}
func (b *Bar) Runtime() *core.Runtime            { return b.runtime }
func (b *Bar) CPUSegment() *CPUSegment           { return b.cpu }
func (b *Bar) VolumeSegment() *VolumeSegment     { return b.volume }
func (b *Bar) DatetimeSegment() *DatetimeSegment { return b.datetime }

func (b *Bar) Render() *render.RenderNode {
	return b.buildTree()
}

// buildTree assembles the full flex tree using ui constructs and converts once.
func (b *Bar) buildTree() *render.RenderNode {
	root := ui.Row(
		ui.JustifyContent(ui.JustifySpaceBetween),
		ui.Row(
			b.cpu.renderNode(),
			b.volume.renderNode(),
			b.datetime.renderNode(),
		),
	)
	tree := ui.Convert(root)

	// Add volume actions to the volume segment node after conversion.
	// Inner Row has 3 children: CPU, Volume, Datetime.
	innerRow := &tree.Root.Children[0]
	if len(innerRow.Children) >= 2 {
		volView := &innerRow.Children[1]
		volView.Actions = map[string]render.ActionID{
			"click":       "volume:toggle",
			"scroll-up":   "volume:scroll+5",
			"scroll-down": "volume:scroll-5",
		}
	}

	return &tree.Root
}

func (b *Bar) DrawOps(viewport flex.Rect) []layout.DrawOp {
	node := b.Render()
	positioned, _ := layout.LayoutNode(node, viewport)
	return layout.BuildDrawOps(positioned)
}
