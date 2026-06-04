package app

import (
	"strconv"

	"toolkit/component"
	"toolkit/core"
	"toolkit/cursor"
	"toolkit/dsl"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/styles"
)

// SampleCountProps are the props for SampleCount.
type SampleCountProps struct{}

// SampleCount is a counter component with +1/-1 buttons and a count label.
type SampleCount struct {
	component.ComponentBase
	props     component.PropsBox[SampleCountProps]
	count     *signal.Signal[int]
	plusBtn   *render.RenderNode
	labelView *render.RenderNode
	labelText *render.RenderNode
	minusBtn  *render.RenderNode
}

// NewSampleCount creates a SampleCount with an initial count of zero.
func NewSampleCount() *SampleCount {
	count := signal.New[int]("count", 0)
	s := &SampleCount{
		ComponentBase: component.NewComponentBase(),
		props:         *component.NewPropsBox(SampleCountProps{}),
		count:         count,
	}
	s.Scope().AddSignal(count)
	return s
}

// Render returns the component's render tree as a centered flex row.
func (s *SampleCount) Render(ctx component.Context) render.RenderNode {
	countStr := strconv.Itoa(s.count.Get())

	s.minusBtn = dsl.Button("-1",
		dsl.WithStyle(styles.WithParent(sampleButtonMinusStyle)),
		dsl.WithHover(styles.New(styles.WithParent(sampleButtonHoverStyle))),
		dsl.WithPressedStyle(styles.New(styles.WithParent(sampleButtonActiveStyle))),
		dsl.WithCursor(cursor.Hand),
		dsl.WithInstanceKey("sample:decrement-button"),
		dsl.OnClick("sample", "decrement"),
	)

	s.labelText = dsl.Text(countStr,
		dsl.WithStyle(
			styles.WithBackground(styles.NewColor(0, 0, 0, 0)),
			styles.WithForeground(styles.NewColor(226, 232, 240, 255)),
			styles.FontSize(18),
			styles.WithFontWeight(styles.FontWeightBold),
		),
	)
	s.labelView = &render.RenderNode{
		Kind:     render.KindView,
		Style:    sampleCounterDisplayStyle,
		Actions:  nil,
		Children: []render.RenderNode{*s.labelText},
	}

	s.plusBtn = dsl.Button("+1",
		dsl.WithStyle(styles.WithParent(sampleButtonIdleStyle)),
		dsl.WithHover(styles.New(styles.WithParent(sampleButtonHoverStyle))),
		dsl.WithPressedStyle(styles.New(styles.WithParent(sampleButtonActiveStyle))),
		dsl.WithCursor(cursor.Hand),
		dsl.WithInstanceKey("sample:increment-button"),
		dsl.OnClick("sample", "increment"),
	)

	row := *flex.Must(flex.NewRow(
		flex.Child(s.minusBtn).ItemWidth("62px").ItemHeight("32px"),
		flex.Child(s.labelView).ItemWidth("72px").ItemHeight("32px"),
		flex.Child(s.plusBtn).ItemWidth("62px").ItemHeight("32px"),
	).Gap("12px").JustifyContent("center").AlignItems("center").Node())
	row.Style = sampleCounterPanelStyle
	return row
}

// OnEvent handles click events for increment/decrement actions.
func (s *SampleCount) OnEvent(evt core.Event) {
	if evt.Type != core.EventClick {
		return
	}
	action, ok := evt.Data.(string)
	if !ok {
		return
	}
	switch action {
	case "sample:increment":
		s.count.Set(s.count.Get() + 1)
	case "sample:decrement":
		s.count.Set(s.count.Get() - 1)
	}
}

// HandleEvent implements core.Target for event dispatch.
func (s *SampleCount) HandleEvent(evt core.Event) {
	s.OnEvent(evt)
}

// CountSignal returns the count signal for testing.
func (s *SampleCount) CountSignal() *signal.Signal[int] {
	return s.count
}
