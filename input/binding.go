package input

import (
	"sync"
	"unicode/utf8"
)

// Rejection describes blocked text input.
type Rejection struct {
	Reason    string
	Attempted string
	MaxLength int
}

const (
	// RejectionMaxLength means input would exceed Props.MaxLength.
	RejectionMaxLength = "maxLength"
)

// Binding wires Props to State and tracks whether the text changed.
type Binding struct {
	Props         Props
	State         *State
	changed       bool
	validationErr error

	mu sync.Mutex

	textChangedHandlers   []func(oldText, newText string)
	cursorMovedHandlers   []func(oldPos, newPos int)
	inputRejectedHandlers []func(Rejection)
}

// NewBinding creates a Binding with the given props and state.
func NewBinding(props Props, state *State) *Binding {
	return &Binding{
		Props: props,
		State: state,
	}
}

// NewBindingOwned creates a Binding that owns its backing state variables.
// The caller does not need to provide or keep alive external pointers.
func NewBindingOwned(props Props) *Binding {
	var text string
	var cursor, selStart, selEnd, scrollOffset int
	state := NewStateWithScrollOffset(&text, &cursor, &selStart, &selEnd, &scrollOffset)
	return NewBinding(props, state)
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

// HasSelection returns true when the binding has selection support.
func (b *Binding) HasSelection() bool {
	if b.State == nil {
		return false
	}
	return b.State.HasSelection()
}

// SelectedText returns the selected text, or empty string.
func (b *Binding) SelectedText() string {
	if b.State == nil {
		return ""
	}
	return b.State.SelectedText()
}

// SetText replaces the backing text through the pointer.
func (b *Binding) SetText(t string) {
	if b.State == nil {
		return
	}
	if b.Props.MaxLength > 0 && utf8.RuneCountInString(t) > b.Props.MaxLength {
		b.RejectInput(RejectionMaxLength, t)
		return
	}
	oldText := b.State.Text()
	oldCursor := b.State.Cursor()
	b.State.SetText(t)
	end := utf8.RuneCountInString(t)
	b.State.SetCursor(end)
	b.State.ClearSelection()
	if oldText != t {
		b.changed = true
		b.validateAfterMutation()
		b.emitTextChanged(oldText, t)
	}
	if oldCursor != b.State.Cursor() {
		b.emitCursorMoved(oldCursor, b.State.Cursor())
	}
}

// SetCursor sets the cursor position, clamped to valid range.
func (b *Binding) SetCursor(pos int) {
	if b.State == nil {
		return
	}
	old := b.State.Cursor()
	b.State.SetCursor(pos)
	if next := b.State.Cursor(); old != next {
		b.emitCursorMoved(old, next)
	}
}

// ScrollOffset returns the controlled horizontal scroll offset in pixels.
func (b *Binding) ScrollOffset() int {
	if b.State == nil {
		return 0
	}
	return b.State.ScrollOffset()
}

// SetScrollOffset sets the controlled horizontal scroll offset in pixels.
func (b *Binding) SetScrollOffset(px int) {
	if b.State != nil {
		b.State.SetScrollOffset(px)
	}
}

// MaxLength returns Props.MaxLength.
func (b *Binding) MaxLength() int { return b.Props.MaxLength }

// EnsureCursorVisible updates ScrollOffset so the caret is in view.
func (b *Binding) EnsureCursorVisible(viewportWidth int, advances []int) {
	if b.State == nil {
		return
	}
	b.State.SetScrollOffset(EnsureCursorVisible(b.State.Cursor(), viewportWidth, b.State.ScrollOffset(), advances))
}

// ClampScrollOffset clamps or resets ScrollOffset after resize/content changes.
func (b *Binding) ClampScrollOffset(viewportWidth int, advances []int) {
	if b.State == nil {
		return
	}
	b.State.SetScrollOffset(ClampScrollOffset(b.State.ScrollOffset(), viewportWidth, advances))
}

// ClearSelection resets selection to cursor position.
func (b *Binding) ClearSelection() {
	if b.State != nil {
		b.State.ClearSelection()
	}
}

// OnTextChanged registers a textChanged signal callback.
func (b *Binding) OnTextChanged(fn func(oldText, newText string)) {
	if fn != nil {
		b.mu.Lock()
		b.textChangedHandlers = append(b.textChangedHandlers, fn)
		b.mu.Unlock()
	}
}

// OnCursorMoved registers a cursorMoved signal callback.
func (b *Binding) OnCursorMoved(fn func(oldPos, newPos int)) {
	if fn != nil {
		b.mu.Lock()
		b.cursorMovedHandlers = append(b.cursorMovedHandlers, fn)
		b.mu.Unlock()
	}
}

// OnInputRejected registers an inputRejected signal callback.
func (b *Binding) OnInputRejected(fn func(Rejection)) {
	if fn != nil {
		b.mu.Lock()
		b.inputRejectedHandlers = append(b.inputRejectedHandlers, fn)
		b.mu.Unlock()
	}
}

// RejectInput emits inputRejected with the given reason and attempted text.
func (b *Binding) RejectInput(reason, attempted string) {
	b.emitInputRejected(Rejection{Reason: reason, Attempted: attempted, MaxLength: b.Props.MaxLength})
}

func (b *Binding) RenderInputBindingRef() {}

func (b *Binding) emitTextChanged(oldText, newText string) {
	b.mu.Lock()
	handlers := make([]func(oldText, newText string), len(b.textChangedHandlers))
	copy(handlers, b.textChangedHandlers)
	b.mu.Unlock()
	for _, fn := range handlers {
		fn(oldText, newText)
	}
}

func (b *Binding) emitCursorMoved(oldPos, newPos int) {
	b.mu.Lock()
	handlers := make([]func(oldPos, newPos int), len(b.cursorMovedHandlers))
	copy(handlers, b.cursorMovedHandlers)
	b.mu.Unlock()
	for _, fn := range handlers {
		fn(oldPos, newPos)
	}
}

func (b *Binding) emitInputRejected(r Rejection) {
	b.mu.Lock()
	handlers := make([]func(Rejection), len(b.inputRejectedHandlers))
	copy(handlers, b.inputRejectedHandlers)
	b.mu.Unlock()
	for _, fn := range handlers {
		fn(r)
	}
}
