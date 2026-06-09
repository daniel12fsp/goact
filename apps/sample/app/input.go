package app

import (
	"toolkit/core"
	"toolkit/cursor"
	"toolkit/flex"
	"toolkit/input"
	"toolkit/signal"
	"toolkit/ui"
)

var (
	inputIdle = ui.NewStyle(
		ui.Background(ui.RGBA(15, 23, 42, 235)),
		ui.Foreground(ui.RGB(226, 232, 240)),
		ui.Border(ui.RGBA(100, 116, 139, 165), 1),
		ui.Radius(7),
		ui.Padding(8),
	)
	inputHover = ui.Extend(inputIdle,
		ui.Background(ui.RGBA(30, 41, 59, 245)),
		ui.Foreground(ui.RGB(241, 245, 249)),
		ui.Border(ui.RGBA(148, 163, 184, 190), 1),
	)
	inputFocus = ui.Extend(inputIdle,
		ui.Background(ui.RGBA(15, 23, 42, 250)),
		ui.Foreground(ui.RGB(248, 250, 252)),
		ui.Border(ui.RGB(45, 212, 191), 2),
		ui.Shadow(0, 0, 8, ui.RGBA(45, 212, 191, 70)),
	)
)

// SampleInput is a stateful text input component.
type SampleInput struct {
	binding  *input.Binding
	text     string
	cursor   int
	selStart int
	selEnd   int
	label    *signal.Signal[string]
}

// NewSampleInput creates a text input with the given placeholder.
func NewSampleInput(placeholder string) *SampleInput {
	s := &SampleInput{
		label: signal.New(""),
	}
	s.binding = input.NewBinding(input.Props{Placeholder: placeholder}, input.NewState(&s.text, &s.cursor, &s.selStart, &s.selEnd))
	return s
}

// NodeIdentity returns the instance key.
func (s *SampleInput) NodeIdentity() string { return "sample-input" }

// Render returns the input's render tree.
func (s *SampleInput) Render(props any) *ui.Node {
	return ui.Col(
		ui.JustifyContent(flex.JustifyCenter),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.ItemWidth(292),
		ui.ItemHeight(42),
		ui.InputField(s.text, s.cursor, s.selStart, s.selEnd, s.binding.Props.Placeholder,
			ui.WithStyle(inputIdle),
			ui.WithHover(inputHover),
			ui.WithFocused(inputFocus),
			ui.WithInputBinding(s.binding),
			ui.OnChange(func(text string) { s.label.Set(text) }),
			ui.WithCursor(cursor.Text),
			ui.WithInstanceKey("sample:input-field"),
			ui.ItemWidth(292),
			ui.ItemHeight(38),
		),
	)
}

// HandleEvent handles change events.
func (s *SampleInput) HandleEvent(evt core.Event) {
	if evt.Type == core.EventChange {
		s.label.Set(s.text)
	}
}

// Binding returns the underlying input binding for focus routing.
func (s *SampleInput) Binding() *input.Binding { return s.binding }

// InputBinding returns the input binding reference for focus routing.
// The event pipeline calls this to propagate focused status to render nodes.
func (s *SampleInput) InputBinding() any { return s.binding }

// LabelSignal returns the label signal for testing.
func (s *SampleInput) LabelSignal() *signal.Signal[string] {
	return s.label
}
