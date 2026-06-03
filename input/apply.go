package input

import (
	"errors"
	"unicode"

	"toolkit/core"
)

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
	if b.Props.ReadOnly {
		switch {
		case ke.Key == "ArrowLeft",
			ke.Key == "ArrowRight",
			ke.Key == "Home",
			ke.Key == "End",
			ctrl && ke.Key == "ArrowLeft",
			ctrl && ke.Key == "ArrowRight",
			ctrl && ke.Rune == 'a':
			// Cursor/selection allowed — fall through to main switch.
		default:
			return false
		}
	}

	switch {
	case ctrl && ke.Key == "ArrowLeft":
		newPos := wordBoundary(runes, cursor, -1)
		if newPos == cursor {
			return false
		}
		*cursorPtr = newPos
		updateSelection(b.State, cursor, newPos, shift)
		return false

	case ctrl && ke.Key == "ArrowRight":
		newPos := wordBoundary(runes, cursor, 1)
		if newPos == cursor {
			return false
		}
		*cursorPtr = newPos
		updateSelection(b.State, cursor, newPos, shift)
		return false

	case ctrl && ke.Key == "Backspace":
		if start, end := selectionRange(b.State, runeLen); start >= 0 {
			*textPtr = string(append(runes[:start], runes[end:]...))
			*cursorPtr = start
			b.changed = true
			updateSelection(b.State, cursor, start, false)
			b.validateAfterMutation()
			return true
		}
		if cursor == 0 {
			return false
		}
		newPos := wordBoundary(runes, cursor, -1)
		*textPtr = string(append(runes[:newPos], runes[cursor:]...))
		*cursorPtr = newPos
		b.changed = true
		updateSelection(b.State, cursor, newPos, false)
		b.validateAfterMutation()
		return true

	case ctrl && ke.Key == "Delete":
		if start, end := selectionRange(b.State, runeLen); start >= 0 {
			*textPtr = string(append(runes[:start], runes[end:]...))
			*cursorPtr = start
			b.changed = true
			updateSelection(b.State, cursor, start, false)
			b.validateAfterMutation()
			return true
		}
		if cursor >= runeLen {
			return false
		}
		endPos := wordBoundary(runes, cursor, 1)
		*textPtr = string(append(runes[:cursor], runes[endPos:]...))
		b.changed = true
		updateSelection(b.State, cursor, cursor, false)
		b.validateAfterMutation()
		return true

	case ctrl && ke.Rune == 'a':
		if runeLen == 0 {
			return false
		}
		if b.State.selStartPtr != nil {
			*b.State.selStartPtr = 0
		}
		if b.State.selEndPtr != nil {
			*b.State.selEndPtr = runeLen
		}
		b.State.setSelectionAnchor(0)
		*cursorPtr = runeLen
		return false

	case ke.Key == "Delete":
		if start, end := selectionRange(b.State, runeLen); start >= 0 {
			*textPtr = string(append(runes[:start], runes[end:]...))
			*cursorPtr = start
			b.changed = true
			updateSelection(b.State, cursor, start, false)
			b.validateAfterMutation()
			return true
		}
		if cursor >= runeLen {
			return false
		}
		*textPtr = string(append(runes[:cursor], runes[cursor+1:]...))
		b.changed = true
		updateSelection(b.State, cursor, cursor, false)
		b.validateAfterMutation()
		return true

	case ke.Key == "Home":
		if cursor == 0 {
			return false
		}
		*cursorPtr = 0
		updateSelection(b.State, cursor, 0, shift)
		return false

	case ke.Key == "End":
		if cursor == runeLen {
			return false
		}
		*cursorPtr = runeLen
		updateSelection(b.State, cursor, runeLen, shift)
		return false

	case ke.Key == "Backspace":
		if start, end := selectionRange(b.State, runeLen); start >= 0 {
			*textPtr = string(append(runes[:start], runes[end:]...))
			*cursorPtr = start
			b.changed = true
			updateSelection(b.State, cursor, start, false)
			b.validateAfterMutation()
			return true
		}
		if cursor == 0 {
			return false
		}
		*textPtr = string(append(runes[:cursor-1], runes[cursor:]...))
		*cursorPtr = cursor - 1
		b.changed = true
		updateSelection(b.State, cursor, cursor-1, false)
		b.validateAfterMutation()
		return true

	case ke.Key == "ArrowLeft":
		if cursor > 0 {
			*cursorPtr = cursor - 1
			updateSelection(b.State, cursor, cursor-1, shift)
		}
		return false

	case ke.Key == "ArrowRight":
		if cursor < runeLen {
			*cursorPtr = cursor + 1
			updateSelection(b.State, cursor, cursor+1, shift)
		}
		return false

	case ke.Rune != 0 && !ctrl:
		if b.State.HasSelection() {
			selStart := *b.State.selStartPtr
			selEnd := *b.State.selEndPtr
			if selStart > selEnd {
				selStart, selEnd = selEnd, selStart
			}
			if selStart < 0 {
				selStart = 0
			}
			if selEnd > runeLen {
				selEnd = runeLen
			}
			if b.Props.MaxLength > 0 && runeLen-(selEnd-selStart)+1 > b.Props.MaxLength {
				b.RejectInput(RejectionMaxLength, string(ke.Rune))
				return false
			}
			*textPtr = string(append(runes[:selStart], append([]rune{ke.Rune}, runes[selEnd:]...)...))
			*cursorPtr = selStart + 1
			b.changed = true
			updateSelection(b.State, selStart, selStart+1, false)
			b.validateAfterMutation()
			return true
		}
		if b.Props.MaxLength > 0 && runeLen >= b.Props.MaxLength {
			b.RejectInput(RejectionMaxLength, string(ke.Rune))
			return false
		}
		*textPtr = string(append(runes[:cursor], append([]rune{ke.Rune}, runes[cursor:]...)...))
		*cursorPtr = cursor + 1
		b.changed = true
		updateSelection(b.State, cursor, cursor+1, false)
		b.validateAfterMutation()
		return true

	default:
		return false
	}
}

// validateAfterMutation calls Props.Validate on the current text after a
// mutation. If Props.Required && text == "", sets a "required" error
// regardless of whether Validate is set.
func (b *Binding) validateAfterMutation() {
	if b.State.textPtr == nil {
		return
	}
	text := *b.State.textPtr
	if b.Props.Required && text == "" {
		b.validationErr = errors.New("required")
	} else if b.Props.Validate != nil {
		b.validationErr = b.Props.Validate(text)
	} else {
		b.validationErr = nil
	}
}

// wordBoundary finds the next word boundary in the given direction.
// direction: 1 for forward, -1 for backward.
// Word chars: unicode.IsLetter, unicode.IsDigit, and '_'.
// Everything else is a boundary char.
func wordBoundary(runes []rune, pos int, direction int) int {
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
