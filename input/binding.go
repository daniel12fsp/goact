package input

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
