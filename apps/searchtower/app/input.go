package app

import (
	"toolkit/components"
	"toolkit/flex"
	"toolkit/input"
	"toolkit/render"
	"toolkit/ui"
)

const inputKey = "search-tower:input"

// SearchInput is the text input component for the search tower.
// Key events (Escape, Enter, Up, Down) are routed to the tower
// via callbacks.
type SearchInput struct {
	Binding *input.Binding
	Field   *components.Input

	// Callbacks set by the tower.
	onChanged  func(query string)
	onKeyEvent func(evt render.Event)
}

// NewSearchInput creates a search input with the given placeholder.
func NewSearchInput(placeholder string) *SearchInput {
	si := &SearchInput{}
	si.Field = components.NewInput(components.InputConfig{
		InstanceKey: inputKey,
		Placeholder: placeholder,
		AutoFocus:   true,
		Style: components.InputStyles{
			Style:   components.StyleFromDescriptor(inputIdle),
			Focused: components.StyleFromDescriptor(inputFocus),
		},
		ContainerOptions: []ui.Option{
			ui.JustifyContent(flex.JustifyCenter),
			ui.AlignItems(flex.AlignItemsStretch),
			ui.ItemHeight(48),
			ui.Grow(1),
		},
		FieldOptions: []ui.Option{
			ui.Grow(1),
			ui.ItemHeight(38),
		},
		OnKeyDown: func(evt render.Event) {
			if si.onKeyEvent != nil {
				si.onKeyEvent(evt)
			}
		},
	})
	si.Binding = si.Field.Binding
	si.Binding.OnTextChanged(func(_, newText string) {
		if si.onChanged != nil {
			si.onChanged(newText)
		}
	})
	return si
}

// Render returns the search input UI node.
// The outer Col has the same InstanceKey as the InputField so that
// OnKeyDown on the Col fires for keys dispatched to this target.
func (s *SearchInput) Render(_ interface{}) *ui.Node {
	return s.Field.Render(nil)
}

// Text returns the current search text.
func (s *SearchInput) Text() string { return s.Field.Value() }
