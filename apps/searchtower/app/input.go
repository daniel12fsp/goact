package app

import (
	"toolkit/core"
	"toolkit/cursor"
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
	binding *input.Binding
	text    string
	cursor  int
	selSt   int
	selEnd  int

	// Callbacks set by the tower.
	onChanged  func(query string)
	onKeyEvent func(evt render.Event)
}

// NewSearchInput creates a search input with the given placeholder.
func NewSearchInput(placeholder string) *SearchInput {
	si := &SearchInput{
		text:   "",
		cursor: 0,
	}
	si.binding = input.NewBinding(
		input.Props{Placeholder: placeholder},
		input.NewState(&si.text, &si.cursor, &si.selSt, &si.selEnd),
	)
	si.binding.OnTextChanged(func(oldText, newText string) {
		if si.onChanged != nil {
			si.onChanged(newText)
		}
	})
	return si
}

// NodeIdentity returns the instance key for focus routing.
func (s *SearchInput) NodeIdentity() string { return inputKey }

// Binding returns the underlying input binding.
func (s *SearchInput) Binding() *input.Binding { return s.binding }

// InputBinding returns the core InputBinding interface for PropagateFocus.
func (s *SearchInput) InputBinding() core.InputBinding { return s.binding }

// Render returns the search input UI node.
// The outer Col has the same InstanceKey as the InputField so that
// OnKeyDown on the Col fires for keys dispatched to this target.
func (s *SearchInput) Render(props ui.ComponentProps) *ui.Node {
	return ui.Col([]ui.Option{
		ui.JustifyContent(flex.JustifyCenter),
		ui.AlignItems(flex.AlignItemsStretch),
		ui.ItemHeight(48),
		ui.Grow(1),
		ui.WithInstanceKey(inputKey),
		ui.OnKeyDown(func(evt render.Event) {
			if s.onKeyEvent != nil {
				s.onKeyEvent(evt)
			}
		}),
	},
		ui.InputField(s.text, s.cursor, s.selSt, s.selEnd, s.binding.Props.Placeholder,
			ui.WithStyle(inputIdle),
			ui.WithFocused(inputFocus),
			ui.WithInputBinding(s.binding),
			ui.WithCursor(cursor.Text),
			ui.WithInstanceKey(inputKey),
			ui.WithAutoFocus(),
			ui.Grow(1),
			ui.ItemHeight(38),
		),
	)
}

// Text returns the current search text.
func (s *SearchInput) Text() string { return s.text }
