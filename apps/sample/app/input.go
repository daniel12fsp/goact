package app

import (
	"toolkit/components"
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
	Binding *input.Binding
	Field   *components.Input
	Label   *signal.Signal[string]
}

// NewSampleInput creates a text input with the given placeholder.
func NewSampleInput(placeholder string) *SampleInput {
	s := &SampleInput{
		Label: signal.New(""),
	}
	s.Field = components.NewInput(components.InputConfig{
		InstanceKey: "sample:input-field",
		Placeholder: placeholder,
		Style: components.InputStyles{
			Style:   components.StyleFromDescriptor(inputIdle),
			Hover:   components.StyleFromDescriptor(inputHover),
			Focused: components.StyleFromDescriptor(inputFocus),
		},
		ContainerOptions: []ui.Option{
			ui.JustifyContent(flex.JustifyCenter),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.ItemWidth(292),
			ui.ItemHeight(42),
		},
		FieldOptions: []ui.Option{
			ui.ItemWidth(292),
			ui.ItemHeight(38),
		},
	})
	s.Binding = s.Field.Binding
	s.Binding.OnTextChanged(func(_, newText string) { s.Label.Set(newText) })
	return s
}

// Render returns the input's render tree.
func (s *SampleInput) Render(_ interface{}) *ui.Node {
	return s.Field.Render(nil)
}
