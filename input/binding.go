package input

import "unicode/utf8"

// Binding wires Props to State and tracks whether the text changed.
type Binding struct {
	Props         Props
	State         *State
	changed       bool
	validationErr error
}

// NewBinding creates a Binding with the given props and state.
func NewBinding(props Props, state *State) *Binding {
	return &Binding{
		Props: props,
		State: state,
	}
}

// Changed reports whether a text-mutating event was applied since the last
// call to ResetChanged. Cursor-only movements do not set this flag.
func (b *Binding) Changed() bool {
	return b.changed
}

// ResetChanged clears the changed flag.
func (b *Binding) ResetChanged() {
	b.changed = false
}

// ValidationError returns the last validation error, or nil.
func (b *Binding) ValidationError() error {
	return b.validationErr
}

// SetValidationError sets the validation error on the binding.
func (b *Binding) SetValidationError(err error) {
	b.validationErr = err
}

// Disabled returns whether the input is disabled.
func (b *Binding) Disabled() bool {
	return b.Props.Disabled
}

// ReadOnly returns whether the input is read-only.
func (b *Binding) ReadOnly() bool {
	return b.Props.ReadOnly
}

// Text returns the current text value from the backing state.
// Returns empty string if state is nil.
func (b *Binding) Text() string {
	if b.State == nil {
		return ""
	}
	return b.State.Text()
}

// Cursor returns the current cursor position from the backing state.
// Returns 0 if state is nil.
func (b *Binding) Cursor() int {
	if b.State == nil {
		return 0
	}
	return b.State.Cursor()
}

// SelectionRange returns the normalized selection [start, end) in rune offsets.
// Returns -1, -1 when there is no selection or selection is unsupported.
func (b *Binding) SelectionRange() (int, int) {
	if b.State == nil || !b.State.HasSelection() {
		return -1, -1
	}
	start := *b.State.selStartPtr
	end := *b.State.selEndPtr
	if start > end {
		start, end = end, start
	}
	runeLen := utf8.RuneCountInString(b.State.Text())
	if start < 0 {
		start = 0
	}
	if end > runeLen {
		end = runeLen
	}
	if start >= end {
		return -1, -1
	}
	return start, end
}
