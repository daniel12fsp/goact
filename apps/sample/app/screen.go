package app

import (
	"toolkit/component"
	"toolkit/core"
	"toolkit/cursor"
	"toolkit/dsl"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/styles"
)

// SampleScreenProps holds configurable properties for SampleScreen.
type SampleScreenProps struct{}

const (
	sampleScreenStyle         styles.ID = "sample-screen-slate"
	sampleTransparentStyle    styles.ID = "sample-transparent"
	sampleCardStyle           styles.ID = "sample-card-polished"
	sampleCounterPanelStyle   styles.ID = "sample-counter-panel"
	sampleCounterDisplayStyle styles.ID = "sample-counter-display"
	sampleInputIdleStyle      styles.ID = "sample-input-idle"
	sampleInputHoverStyle     styles.ID = "sample-input-hover"
	sampleInputFocusStyle     styles.ID = "sample-input-focus"
	sampleButtonIdleStyle     styles.ID = "sample-button-idle"
	sampleButtonHoverStyle    styles.ID = "sample-button-hover"
	sampleButtonActiveStyle   styles.ID = "sample-button-active"
	sampleButtonMinusStyle    styles.ID = "sample-button-minus"
	sampleGuideTileStyle      styles.ID = "sample-guide-tile"
	sampleGuideTextStyle      styles.ID = "sample-guide-text"
	sampleGuideMutedStyle     styles.ID = "sample-guide-muted"
)

func init() {
	styles.DefaultRegistry().Register(sampleScreenStyle,
		styles.WithBackground(styles.NewColor(45, 55, 72, 255)),
	)
	styles.DefaultRegistry().Register(sampleTransparentStyle,
		styles.WithBackground(styles.NewColor(0, 0, 0, 0)),
		styles.WithForeground(styles.NewColor(0, 0, 0, 0)),
	)
	styles.DefaultRegistry().Register(sampleCardStyle,
		styles.WithBackground(styles.NewColor(30, 41, 59, 242)),
		styles.WithVerticalGradient(styles.NewColor(51, 65, 85, 246), styles.NewColor(24, 34, 50, 246)),
		styles.WithBorder(styles.NewColor(100, 116, 139, 180), 1),
		styles.WithRadius(8),
		styles.WithShadow(0, 10, 18, styles.NewColor(0, 0, 0, 96)),
		styles.WithPadding(12),
	)
	styles.DefaultRegistry().Register(sampleCounterPanelStyle,
		styles.WithBackground(styles.NewColor(15, 23, 42, 210)),
		styles.WithVerticalGradient(styles.NewColor(30, 41, 59, 240), styles.NewColor(15, 23, 42, 240)),
		styles.WithBorder(styles.NewColor(148, 163, 184, 88), 1),
		styles.WithRadius(8),
		styles.WithPadding(8),
	)
	styles.DefaultRegistry().Register(sampleCounterDisplayStyle,
		styles.WithBackground(styles.NewColor(2, 6, 23, 230)),
		styles.WithForeground(styles.NewColor(226, 232, 240, 255)),
		styles.WithBorder(styles.NewColor(148, 163, 184, 80), 1),
		styles.WithRadius(7),
		styles.FontSize(18),
		styles.WithFontWeight(styles.FontWeightBold),
	)
	styles.DefaultRegistry().Register(sampleInputIdleStyle,
		styles.WithBackground(styles.NewColor(15, 23, 42, 235)),
		styles.WithForeground(styles.NewColor(226, 232, 240, 255)),
		styles.WithBorder(styles.NewColor(100, 116, 139, 165), 1),
		styles.WithRadius(7),
		styles.WithPadding(8),
	)
	styles.DefaultRegistry().Register(sampleInputHoverStyle,
		styles.WithBackground(styles.NewColor(30, 41, 59, 245)),
		styles.WithForeground(styles.NewColor(241, 245, 249, 255)),
		styles.WithBorder(styles.NewColor(148, 163, 184, 190), 1),
		styles.WithRadius(7),
		styles.WithPadding(8),
	)
	styles.DefaultRegistry().Register(sampleInputFocusStyle,
		styles.WithBackground(styles.NewColor(15, 23, 42, 250)),
		styles.WithForeground(styles.NewColor(248, 250, 252, 255)),
		styles.WithBorder(styles.NewColor(45, 212, 191, 255), 2),
		styles.WithRadius(7),
		styles.WithShadow(0, 0, 8, styles.NewColor(45, 212, 191, 70)),
		styles.WithPadding(8),
	)
	styles.DefaultRegistry().Register(sampleButtonIdleStyle,
		styles.WithBackground(styles.NewColor(37, 99, 235, 255)),
		styles.WithForeground(styles.NewColor(248, 250, 252, 255)),
		styles.WithVerticalGradient(styles.NewColor(59, 130, 246, 255), styles.NewColor(29, 78, 216, 255)),
		styles.WithBorder(styles.NewColor(147, 197, 253, 150), 1),
		styles.WithRadius(7),
		styles.WithShadow(0, 3, 7, styles.NewColor(0, 0, 0, 70)),
		styles.WithPadding(7),
		styles.WithFontWeight(styles.FontWeightBold),
	)
	styles.DefaultRegistry().Register(sampleButtonHoverStyle,
		styles.WithParent(sampleButtonIdleStyle),
		styles.WithVerticalGradient(styles.NewColor(96, 165, 250, 255), styles.NewColor(37, 99, 235, 255)),
		styles.WithBorder(styles.NewColor(191, 219, 254, 180), 1),
	)
	styles.DefaultRegistry().Register(sampleButtonActiveStyle,
		styles.WithParent(sampleButtonIdleStyle),
		styles.WithVerticalGradient(styles.NewColor(30, 64, 175, 255), styles.NewColor(30, 58, 138, 255)),
		styles.WithShadow(0, 1, 2, styles.NewColor(0, 0, 0, 90)),
	)
	styles.DefaultRegistry().Register(sampleButtonMinusStyle,
		styles.WithParent(sampleButtonIdleStyle),
		styles.WithVerticalGradient(styles.NewColor(71, 85, 105, 255), styles.NewColor(51, 65, 85, 255)),
		styles.WithBorder(styles.NewColor(148, 163, 184, 150), 1),
	)
	styles.DefaultRegistry().Register(sampleGuideTileStyle,
		styles.WithBackground(styles.NewColor(15, 23, 42, 180)),
		styles.WithBorder(styles.NewColor(100, 116, 139, 110), 1),
		styles.WithRadius(8),
		styles.WithPadding(8),
	)
	styles.DefaultRegistry().Register(sampleGuideTextStyle,
		styles.WithBackground(styles.NewColor(0, 0, 0, 0)),
		styles.WithForeground(styles.NewColor(226, 232, 240, 255)),
		styles.FontSize(12),
		styles.WithFontWeight(styles.FontWeightBold),
	)
	styles.DefaultRegistry().Register(sampleGuideMutedStyle,
		styles.WithBackground(styles.NewColor(0, 0, 0, 0)),
		styles.WithForeground(styles.NewColor(148, 163, 184, 255)),
		styles.FontSize(11),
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
func (s *SampleScreen) Render(rc *core.RenderContext) render.RenderNode {
	countNode := rc.RenderComponent(s.count, s.count.Render)
	inputNode := rc.RenderComponent(s.input, s.input.Render)
	card := *flex.Must(flex.NewCol(
		flex.Child(&countNode).ItemWidth("292px").ItemHeight("48px"),
		flex.Child(&inputNode).ItemWidth("292px").ItemHeight("42px"),
	).Gap("16px").JustifyContent("center").AlignItems("center").Node())
	card.Style = sampleCardStyle

	guide := sampleStateGuide()
	root := *flex.Must(flex.NewCol(
		flex.Child(&card).ItemWidth("360px").ItemHeight("178px"),
		flex.Child(&guide).ItemWidth("660px").ItemHeight("164px"),
	).Gap("18px").JustifyContent("center").AlignItems("center").Node())
	root.Style = sampleScreenStyle

	rc.Finalize(&root)
	return root
}

func sampleStateGuide() render.RenderNode {
	defaultTile := sampleStateTile("Default", "subtle border", sampleButtonIdleStyle, sampleInputIdleStyle)
	hoverTile := sampleStateTile("Hover", "brighter + cursor", sampleButtonHoverStyle, sampleInputHoverStyle)
	activeTile := sampleStateTile("Active", "inset/darker", sampleButtonActiveStyle, sampleInputIdleStyle)
	focusTile := sampleStateTile("Focus", "teal input outline", sampleButtonIdleStyle, sampleInputFocusStyle)
	guide := *flex.Must(flex.NewRow(
		flex.Child(&defaultTile).ItemWidth("154px").ItemHeight("144px"),
		flex.Child(&hoverTile).ItemWidth("154px").ItemHeight("144px"),
		flex.Child(&activeTile).ItemWidth("154px").ItemHeight("144px"),
		flex.Child(&focusTile).ItemWidth("154px").ItemHeight("144px"),
	).Gap("12px").JustifyContent("center").AlignItems("center").Node())
	guide.Style = sampleTransparentStyle
	return guide
}

func sampleStateTile(title, note string, buttonStyle, inputStyle styles.ID) render.RenderNode {
	titleNode := dsl.Text(title, dsl.WithStyle(styles.WithParent(sampleGuideTextStyle)))
	button := dsl.Button("+1", dsl.WithStyle(styles.WithParent(buttonStyle)), dsl.WithCursor(cursor.Hand))
	inputBox := sampleStaticInput(inputStyle)
	noteNode := dsl.Text(note, dsl.WithStyle(styles.WithParent(sampleGuideMutedStyle)))
	tile := *flex.Must(flex.NewCol(
		flex.Child(titleNode).ItemWidth("122px").ItemHeight("18px"),
		flex.Child(button).ItemWidth("64px").ItemHeight("30px"),
		flex.Child(&inputBox).ItemWidth("122px").ItemHeight("30px"),
		flex.Child(noteNode).ItemWidth("122px").ItemHeight("18px"),
	).Gap("8px").JustifyContent("center").AlignItems("center").Node())
	tile.Style = sampleGuideTileStyle
	return tile
}

func sampleStaticInput(style styles.ID) render.RenderNode {
	placeholder := dsl.Text("type here", dsl.WithStyle(styles.WithParent(sampleGuideMutedStyle)))
	box := *flex.Must(flex.NewRow(
		flex.Child(placeholder).ItemWidth("90px").ItemHeight("16px"),
	).JustifyContent("center").AlignItems("center").Node())
	box.Style = style
	box.CursorShape = cursor.Text
	return box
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
	ep := core.NewEventPipeline()
	rc := core.NewRenderContext(ep)
	node := s.Render(rc)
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
