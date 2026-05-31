package app

import (
	"strconv"

	"toolkit/component"
	"toolkit/core"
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
func (s *SampleCount) Render() render.RenderNode {
	countStr := strconv.Itoa(s.count.Get())

	s.plusBtn = dsl.Button("+1",
		dsl.WithStyle(
			styles.WithBackground(styles.NewColor(255, 0, 0, 255)),
			styles.WithForeground(styles.NewColor(255, 255, 255, 255)),
			styles.WithPadding(6),
		),
		dsl.OnClick("sample", "increment"),
	)

	s.labelText = dsl.Text(countStr,
		dsl.WithStyle(
			styles.WithBackground(styles.NewColor(0, 0, 0, 0)),
			styles.WithForeground(styles.NewColor(255, 255, 255, 255)),
		),
	)
	s.labelView = &render.RenderNode{
		Kind:     render.KindView,
		Style:    sampleTransparentStyle,
		Actions:  nil,
		Children: []render.RenderNode{*s.labelText},
	}
	// Store the label text pointer for style verification.
	// The flex container's children are copies, so we keep the original pointers.

	s.minusBtn = dsl.Button("-1",
		dsl.WithStyle(
			styles.WithBackground(styles.NewColor(0, 0, 255, 255)),
			styles.WithForeground(styles.NewColor(255, 255, 255, 255)),
			styles.WithPadding(6),
		),
		dsl.OnClick("sample", "decrement"),
	)

	return *flex.Must(flex.NewRow(
		flex.Child(s.plusBtn).ItemWidth("48px").ItemHeight("28px"),
		flex.Child(s.labelView).ItemWidth("40px").ItemHeight("28px"),
		flex.Child(s.minusBtn).ItemWidth("48px").ItemHeight("28px"),
	).JustifyContent("center").AlignItems("center").Node())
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
