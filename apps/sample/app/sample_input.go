package app

import (
	"toolkit/component"
	"toolkit/core"
	"toolkit/cursor"
	"toolkit/dsl"
	"toolkit/flex"
	"toolkit/input"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/styles"
)

// SampleInputProps holds configurable properties for SampleInput.
type SampleInputProps struct {
	Placeholder string
}

// SampleInput is a component that mirrors text input into a label signal.
// The label signal updates whenever the component receives EventChange.
type SampleInput struct {
	component.ComponentBase
	props    component.PropsBox[SampleInputProps]
	binding  *input.Binding
	label    *signal.Signal[string]
	text     string
	cursor   int
	selStart int
	selEnd   int
}

// NewSampleInput creates a SampleInput with the given props.
func NewSampleInput(props SampleInputProps) *SampleInput {
	s := &SampleInput{
		ComponentBase: component.NewComponentBase(),
		props:         *component.NewPropsBox(props),
		label:         signal.New("input.label", ""),
	}
	s.binding = input.NewBinding(input.Props{
		Placeholder: props.Placeholder,
	}, input.NewState(&s.text, &s.cursor, &s.selStart, &s.selEnd))
	s.Scope().AddSignal(s.label)
	return s
}

// Render returns the component's render tree as a centered text input.
func (s *SampleInput) Render(ctx component.Context) render.RenderNode {
	inputNode := dsl.InputField(s.text, s.cursor, s.selStart, s.selEnd, s.binding.Props.Placeholder, s.binding,
		dsl.WithStyle(styles.WithParent(sampleInputIdleStyle)),
		dsl.WithHover(styles.New(styles.WithParent(sampleInputHoverStyle))),
		dsl.WithFocusedStyle(styles.New(styles.WithParent(sampleInputFocusStyle))),
		dsl.WithCursor(cursor.Text),
		dsl.WithInstanceKey("sample:input-field"),
	)
	return *flex.Must(flex.NewCol(
		flex.Child(inputNode).ItemWidth("292px").ItemHeight("38px"),
	).JustifyContent("center").AlignItems("center").Node())
}

// OnEvent handles events for this component.
func (s *SampleInput) OnEvent(evt core.Event) {
	if evt.Type != core.EventChange {
		return
	}
	// Mirror the current text to the label signal.
	s.label.Set(s.text)
}

// HandleEvent implements core.Target for event dispatch.
func (s *SampleInput) HandleEvent(evt core.Event) {
	s.OnEvent(evt)
}

// Binding returns the underlying input binding for testing.
func (s *SampleInput) Binding() *input.Binding {
	return s.binding
}

// InputBinding returns the input binding as any for PropagateFocus
// interface matching (avoids import cycle in core).
func (s *SampleInput) InputBinding() any {
	return s.binding
}

// LabelSignal returns the label signal for testing.
func (s *SampleInput) LabelSignal() *signal.Signal[string] {
	return s.label
}
