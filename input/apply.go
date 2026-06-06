package input

import (
	"toolkit/ferror"
	"unicode"

	"toolkit/core"
)

const (
	keyArrowLeft  = "ArrowLeft"
	keyArrowRight = "ArrowRight"
	keyBackspace  = "Backspace"
	keyDelete     = "Delete"
)

// applyCtx holds resolved state for a single key event dispatch.
type applyCtx struct {
	textPtr   *string
	cursorPtr *int
	runes     []rune
	runeLen   int
	cursor    int
	ctrl      bool
	shift     bool
	ke        core.KeyEventData
}

// ApplyEvent processes a core.Event and mutates the binding's state through
// external pointers. All positions are rune offsets (D001).
//
// The event Data must be core.KeyEventData (emitted by platform drivers).
// Returns true if the text content changed (not just cursor movement),
// and sets the binding's changed flag so the runtime can emit EventChange.
func (b *Binding) ApplyEvent(evt core.Event) bool {
	if evt.Type != core.EventKeyDown {
		return false
	}

	ke, ok := evt.Data.(core.KeyEventData)
	if !ok {
		return false
	}

	if b.State == nil {
		return false
	}

	textPtr := b.State.textPtr
	cursorPtr := b.State.cursorPtr

	if textPtr == nil || cursorPtr == nil {
		return false
	}

	oldText := *textPtr
	oldCursor := b.State.Cursor()
	defer func() {
		if *textPtr != oldText {
			b.emitTextChanged(oldText, *textPtr)
		}
		if next := b.State.Cursor(); next != oldCursor {
			b.emitCursorMoved(oldCursor, next)
		}
	}()

	// Disabled: reject all events.
	if b.Props.Disabled {
		return false
	}

	text := *textPtr
	runes := []rune(text)
	runeLen := len(runes)
	cursor := *cursorPtr
	ctrl := ke.Modifiers&core.CtrlMask != 0
	shift := ke.Modifiers&core.ShiftMask != 0

	// ReadOnly: allow cursor/selection events only, reject mutations.
	if b.Props.ReadOnly && !isNavigationKey(ke, ctrl) {
		return false
	}

	ctx := &applyCtx{
		textPtr:   textPtr,
		cursorPtr: cursorPtr,
		runes:     runes,
		runeLen:   runeLen,
		cursor:    cursor,
		ctrl:      ctrl,
		shift:     shift,
		ke:        ke,
	}
	return b.dispatchKeyEvent(ctx)
}

// isNavigationKey returns true for keys that move cursor/selection
// without modifying text content.
func isNavigationKey(ke core.KeyEventData, ctrl bool) bool {
	switch {
	case ke.Key == keyArrowLeft, ke.Key == keyArrowRight,
		ke.Key == "Home", ke.Key == "End",
		ctrl && ke.Key == keyArrowLeft,
		ctrl && ke.Key == keyArrowRight,
		ctrl && ke.Rune == 'a':
		return true
	}
	return false
}

func (b *Binding) dispatchKeyEvent(ctx *applyCtx) bool {
	switch {
	case ctx.ctrl && ctx.ke.Key == keyArrowLeft, ctx.ctrl && ctx.ke.Key == keyArrowRight,
		ctx.ke.Key == keyArrowLeft, ctx.ke.Key == keyArrowRight,
		ctx.ke.Key == "Home", ctx.ke.Key == "End",
		ctx.ctrl && ctx.ke.Rune == 'a':
		return b.handleNavigation(ctx)

	case ctx.ctrl && ctx.ke.Key == keyBackspace, ctx.ctrl && ctx.ke.Key == keyDelete,
		ctx.ke.Key == keyBackspace, ctx.ke.Key == keyDelete:
		return b.handleDeletion(ctx)

	case ctx.ke.Rune != 0 && !ctx.ctrl:
		return b.handleCharInput(ctx)

	default:
		return false
	}
}

func (b *Binding) handleNavigation(ctx *applyCtx) bool {
	switch {
	case ctx.ctrl && ctx.ke.Key == keyArrowLeft:
		newPos := wordBoundary(ctx.runes, ctx.cursor, -1)
		return b.navigateTo(ctx, newPos)

	case ctx.ctrl && ctx.ke.Key == keyArrowRight:
		newPos := wordBoundary(ctx.runes, ctx.cursor, 1)
		return b.navigateTo(ctx, newPos)

	case ctx.ctrl && ctx.ke.Rune == 'a':
		if ctx.runeLen == 0 {
			return false
		}
		if b.State.selStartPtr != nil {
			*b.State.selStartPtr = 0
		}
		if b.State.selEndPtr != nil {
			*b.State.selEndPtr = ctx.runeLen
		}
		b.State.setSelectionAnchor(0)
		*ctx.cursorPtr = ctx.runeLen
		return false

	case ctx.ke.Key == "Home":
		return b.navigateTo(ctx, 0)

	case ctx.ke.Key == "End":
		return b.navigateTo(ctx, ctx.runeLen)

	case ctx.ke.Key == keyArrowLeft:
		if ctx.cursor > 0 {
			return b.navigateTo(ctx, ctx.cursor-1)
		}
		return false

	case ctx.ke.Key == keyArrowRight:
		if ctx.cursor < ctx.runeLen {
			return b.navigateTo(ctx, ctx.cursor+1)
		}
		return false

	default:
		return false
	}
}

func (b *Binding) navigateTo(ctx *applyCtx, newPos int) bool {
	if newPos == ctx.cursor {
		return false
	}
	*ctx.cursorPtr = newPos
	updateSelection(b.State, ctx.cursor, newPos, ctx.shift)
	return false
}

func (b *Binding) handleDeletion(ctx *applyCtx) bool {
	switch {
	case ctx.ctrl && ctx.ke.Key == keyBackspace:
		if start, end := selectionRange(b.State, ctx.runeLen); start >= 0 {
			*ctx.textPtr = string(append(ctx.runes[:start], ctx.runes[end:]...))
			*ctx.cursorPtr = start
			b.changed = true
			updateSelection(b.State, ctx.cursor, start, false)
			b.validateAfterMutation()
			return true
		}
		if ctx.cursor == 0 {
			return false
		}
		newPos := wordBoundary(ctx.runes, ctx.cursor, -1)
		*ctx.textPtr = string(append(ctx.runes[:newPos], ctx.runes[ctx.cursor:]...))
		*ctx.cursorPtr = newPos
		b.changed = true
		updateSelection(b.State, ctx.cursor, newPos, false)
		b.validateAfterMutation()
		return true

	case ctx.ctrl && ctx.ke.Key == keyDelete:
		if start, end := selectionRange(b.State, ctx.runeLen); start >= 0 {
			*ctx.textPtr = string(append(ctx.runes[:start], ctx.runes[end:]...))
			*ctx.cursorPtr = start
			b.changed = true
			updateSelection(b.State, ctx.cursor, start, false)
			b.validateAfterMutation()
			return true
		}
		if ctx.cursor >= ctx.runeLen {
			return false
		}
		endPos := wordBoundary(ctx.runes, ctx.cursor, 1)
		*ctx.textPtr = string(append(ctx.runes[:ctx.cursor], ctx.runes[endPos:]...))
		b.changed = true
		updateSelection(b.State, ctx.cursor, ctx.cursor, false)
		b.validateAfterMutation()
		return true

	case ctx.ke.Key == keyDelete:
		if start, end := selectionRange(b.State, ctx.runeLen); start >= 0 {
			*ctx.textPtr = string(append(ctx.runes[:start], ctx.runes[end:]...))
			*ctx.cursorPtr = start
			b.changed = true
			updateSelection(b.State, ctx.cursor, start, false)
			b.validateAfterMutation()
			return true
		}
		if ctx.cursor >= ctx.runeLen {
			return false
		}
		*ctx.textPtr = string(append(ctx.runes[:ctx.cursor], ctx.runes[ctx.cursor+1:]...))
		b.changed = true
		updateSelection(b.State, ctx.cursor, ctx.cursor, false)
		b.validateAfterMutation()
		return true

	case ctx.ke.Key == keyBackspace:
		if start, end := selectionRange(b.State, ctx.runeLen); start >= 0 {
			*ctx.textPtr = string(append(ctx.runes[:start], ctx.runes[end:]...))
			*ctx.cursorPtr = start
			b.changed = true
			updateSelection(b.State, ctx.cursor, start, false)
			b.validateAfterMutation()
			return true
		}
		if ctx.cursor == 0 {
			return false
		}
		*ctx.textPtr = string(append(ctx.runes[:ctx.cursor-1], ctx.runes[ctx.cursor:]...))
		*ctx.cursorPtr = ctx.cursor - 1
		b.changed = true
		updateSelection(b.State, ctx.cursor, ctx.cursor-1, false)
		b.validateAfterMutation()
		return true

	default:
		return false
	}
}

func (b *Binding) handleCharInput(ctx *applyCtx) bool {
	if b.State.HasSelection() {
		selStart := *b.State.selStartPtr
		selEnd := *b.State.selEndPtr
		if selStart > selEnd {
			selStart, selEnd = selEnd, selStart
		}
		if selStart < 0 {
			selStart = 0
		}
		if selEnd > ctx.runeLen {
			selEnd = ctx.runeLen
		}
		if b.Props.MaxLength > 0 && ctx.runeLen-(selEnd-selStart)+1 > b.Props.MaxLength {
			b.RejectInput(RejectionMaxLength, string(ctx.ke.Rune))
			return false
		}
		*ctx.textPtr = string(append(ctx.runes[:selStart], append([]rune{ctx.ke.Rune}, ctx.runes[selEnd:]...)...))
		*ctx.cursorPtr = selStart + 1
		b.changed = true
		updateSelection(b.State, selStart, selStart+1, false)
		b.validateAfterMutation()
		return true
	}
	if b.Props.MaxLength > 0 && ctx.runeLen >= b.Props.MaxLength {
		b.RejectInput(RejectionMaxLength, string(ctx.ke.Rune))
		return false
	}
	*ctx.textPtr = string(append(ctx.runes[:ctx.cursor], append([]rune{ctx.ke.Rune}, ctx.runes[ctx.cursor:]...)...))
	*ctx.cursorPtr = ctx.cursor + 1
	b.changed = true
	updateSelection(b.State, ctx.cursor, ctx.cursor+1, false)
	b.validateAfterMutation()
	return true
}

// validateAfterMutation calls Props.Validate on the current text after a
// mutation. If Props.Required && text == "", sets a "required" error
// regardless of whether Validate is set.
func (b *Binding) validateAfterMutation() {
	if b.State.textPtr == nil {
		return
	}
	text := *b.State.textPtr
	switch {
	case b.Props.Required && text == "":
		b.validationErr = ferror.Sentinel("input", "Validate", "required")
	case b.Props.Validate != nil:
		b.validationErr = b.Props.Validate(text)
	default:
		b.validationErr = nil
	}
}

// wordBoundary finds the next word boundary in the given direction.
// direction: 1 for forward, -1 for backward.
// Word chars: unicode.IsLetter, unicode.IsDigit, and '_'.
// Everything else is a boundary char.
func wordBoundary(runes []rune, pos, direction int) int {
	n := len(runes)
	if n == 0 {
		return pos
	}

	if direction > 0 {
		if pos >= n {
			return n
		}
		if isWordChar(runes[pos]) {
			for pos < n && isWordChar(runes[pos]) {
				pos++
			}
			return pos
		}
		pos++
		for pos < n && !isWordChar(runes[pos]) {
			pos++
		}
		for pos < n && isWordChar(runes[pos]) {
			pos++
		}
		return pos
	}

	if pos <= 0 {
		return 0
	}
	pos--
	for pos > 0 && !isWordChar(runes[pos]) {
		pos--
	}
	for pos > 0 && isWordChar(runes[pos]) {
		pos--
	}
	if pos > 0 && !isWordChar(runes[pos]) {
		pos++
	}
	return pos
}

// isWordChar returns true for letters, digits, and underscore.
func isWordChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// updateSelection updates selection state after cursor movement.
// If shift is held and selection pointers are available, extends selection
// from oldPos to newPos. Otherwise clears selection.
func updateSelection(state *State, oldPos, newPos int, shift bool) {
	if !shift || !state.HasSelection() {
		state.clearSelectionAnchor()
		state.SetSelection(newPos, newPos)
		return
	}

	anchor := state.selectionAnchor
	if !state.selectionAnchorSet {
		anchor = oldPos
		start := *state.selStartPtr
		end := *state.selEndPtr
		if start != end {
			switch oldPos {
			case start:
				anchor = end
			case end:
				anchor = start
			}
		}
		state.setSelectionAnchor(anchor)
	}

	start, end := anchor, newPos
	if start > end {
		start, end = end, start
	}
	state.SetSelection(start, end)
}

// selectionRange returns the normalized [start, end) of a selection.
// Returns -1, -1 when the selection is empty, unsupported, or invalid.
func selectionRange(state *State, runeLen int) (int, int) {
	if !state.HasSelection() {
		return -1, -1
	}
	start := *state.selStartPtr
	end := *state.selEndPtr
	if start > end {
		start, end = end, start
	}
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

// PlaceCursor sets the cursor to runeOffset and clears any selection.
func (b *Binding) PlaceCursor(offset int) {
	if b.State == nil {
		return
	}
	old := b.State.Cursor()
	b.State.SetCursor(offset)
	b.State.ClearSelection()
	if next := b.State.Cursor(); old != next {
		b.emitCursorMoved(old, next)
	}
}

// SetCursorAndSelection sets cursor to cursorOffset and selection to
// [selStart, selEnd). Caller provides a normalized, clamped range.
func (b *Binding) SetCursorAndSelection(cursorOffset, selStart, selEnd int) {
	if b.State == nil {
		return
	}
	old := b.State.Cursor()
	b.State.SetCursor(cursorOffset)
	b.State.SetSelection(selStart, selEnd)
	if b.State.HasSelection() && selStart != selEnd {
		anchor := selStart
		if cursorOffset == selStart {
			anchor = selEnd
		}
		b.State.setSelectionAnchor(anchor)
	} else {
		b.State.clearSelectionAnchor()
	}
	if next := b.State.Cursor(); old != next {
		b.emitCursorMoved(old, next)
	}
}
