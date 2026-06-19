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
	placeholder string

	// Callbacks set by the tower.
	onChanged  func(query string)
	onKeyEvent func(evt render.Event)
}

// NewSearchInput creates a search input with the given placeholder.
func NewSearchInput(placeholder string) *SearchInput {
	return &SearchInput{placeholder: placeholder}
}

// Render returns the search input UI node via InputField.
func (s *SearchInput) Render(_ interface{}) *ui.Node {
	return components.InputField(components.InputFieldConfig{
		InstanceKey: inputKey,
		Placeholder: s.placeholder,
		AutoFocus:   true,
		OnKeyDown: func(evt render.Event) {
			if s.onKeyEvent != nil {
				s.onKeyEvent(evt)
			}
		},
		OnTextChanged: func(text string) {
			if s.onChanged != nil {
				s.onChanged(text)
			}
		},
		Style: components.InputFieldStyles{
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
	})
}

// Text returns the current search text.
func (s *SearchInput) Text() string {
	return input.GetOrCreateBinding(inputKey, input.Props{Placeholder: s.placeholder}).Text()
}

// SetReadOnly toggles the read-only state of the input.
func (s *SearchInput) SetReadOnly(readOnly bool) {
	b := input.GetOrCreateBinding(inputKey, input.Props{Placeholder: s.placeholder})
	b.Props.ReadOnly = readOnly
}

// SetPlaceholder changes the placeholder text displayed when the field is empty.
func (s *SearchInput) SetPlaceholder(placeholder string) {
	s.placeholder = placeholder
	b := input.GetOrCreateBinding(inputKey, input.Props{Placeholder: s.placeholder})
	b.Props.Placeholder = placeholder
}

// SetText sets the current text value.
func (s *SearchInput) SetText(text string) {
	b := input.GetOrCreateBinding(inputKey, input.Props{Placeholder: s.placeholder})
	b.SetText(text)
}
