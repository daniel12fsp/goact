package app

import (
	"toolkit/component"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/styles"
)

// SampleScreenProps holds configurable properties for SampleScreen.
type SampleScreenProps struct{}

const (
	sampleScreenStyle      styles.ID = "sample-screen-muted-slate"
	sampleTransparentStyle styles.ID = "sample-transparent"
)

func init() {
	styles.DefaultRegistry().Register(sampleScreenStyle,
		styles.WithBackground(styles.NewColor(71, 85, 105, 255)),
	)
	styles.DefaultRegistry().Register(sampleTransparentStyle,
		styles.WithBackground(styles.NewColor(0, 0, 0, 0)),
		styles.WithForeground(styles.NewColor(0, 0, 0, 0)),
	)
}

// SampleScreen is a composite screen that renders SampleCount and SampleInput
// in a vertical (column) layout.
type SampleScreen struct {
	component.ComponentBase
	props component.PropsBox[SampleScreenProps]
	count *SampleCount
	input *SampleInput
}

// NewSampleScreen creates a SampleScreen with a SampleCount and SampleInput.
func NewSampleScreen() *SampleScreen {
	s := &SampleScreen{
		ComponentBase: component.NewComponentBase(),
		props:         *component.NewPropsBox(SampleScreenProps{}),
		count:         NewSampleCount(),
		input:         NewSampleInput(SampleInputProps{Placeholder: "type here"}),
	}
	s.Scope().AddChild(s.count.Scope())
	s.Scope().AddChild(s.input.Scope())
	return s
}

// Render returns the screen's render tree: a flex column filling the viewport
// with counter and input centered vertically and horizontally.
func (s *SampleScreen) Render() render.RenderNode {
	countNode := s.count.Render()
	countNode.Style = sampleTransparentStyle
	inputNode := s.input.Render()
	inputNode.Style = sampleTransparentStyle
	root := *flex.Must(flex.NewCol(
		flex.Child(&countNode).ItemWidth("240px").ItemHeight("36px"),
		flex.Child(&inputNode).ItemWidth("260px").ItemHeight("52px"),
	).JustifyContent("center").AlignItems("center").Node())
	root.Style = sampleScreenStyle
	return root
}

// DrawOps builds a slice of layout.DrawOp from the sample screen's
// render tree positioned within the given viewport. This is the same
// pipeline used by the snapshot path and feeds the X11 rasterizer.
func (s *SampleScreen) DrawOps(viewport flex.Rect) []layout.DrawOp {
	ops, _ := s.DrawOpsWithRegions(viewport)
	return ops
}

// DrawOpsWithRegions builds draw ops and returns hit regions for the
// event pipeline.
func (s *SampleScreen) DrawOpsWithRegions(viewport flex.Rect) ([]layout.DrawOp, []layout.HitRegion) {
	node := s.Render()
	return s.RenderToOps(&node, viewport)
}

// RenderToOps runs layout and builds draw ops from a pre-rendered node.
// Use this (with PropagateFocus between Render and this call) to inject
// focus state before layout.
func (s *SampleScreen) RenderToOps(node *render.RenderNode, viewport flex.Rect) ([]layout.DrawOp, []layout.HitRegion) {
	positioned, regions := layout.LayoutNode(node, viewport)
	return layout.BuildDrawOps(positioned), regions
}

// TargetForRegion returns the component that owns the given hit region.
// Input regions map to SampleInput; all others map to the screen.
// This enables per-component focus routing so PropagateFocus can find
// the correct Binding() for cursor rendering.
func (s *SampleScreen) TargetForRegion(r layout.HitRegion) core.Target {
	if r.InputBinding != nil && r.InputBinding == s.input.Binding() {
		return s.input
	}
	return s
}

// OnEvent delegates events to child components.
func (s *SampleScreen) OnEvent(evt core.Event) {
	s.count.OnEvent(evt)
	s.input.OnEvent(evt)
}

// HandleEvent implements core.Target for event dispatch.
func (s *SampleScreen) HandleEvent(evt core.Event) {
	s.OnEvent(evt)
}

// Count returns the SampleCount child for testing.
func (s *SampleScreen) Count() *SampleCount {
	return s.count
}

// Input returns the SampleInput child for testing.
func (s *SampleScreen) Input() *SampleInput {
	return s.input
}
