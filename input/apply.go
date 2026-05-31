package input

import (
	"unicode/utf8"

	"toolkit/core"
)

// KeyEvent describes a keyboard event payload for ApplyEvent.
type KeyEvent struct {
	Rune rune   // Printable character, zero for special keys.
	Key  string // Special key name: "Backspace", "ArrowLeft", "ArrowRight".
}

// ApplyEvent processes a core.Event and mutates the binding's state through
// external pointers. All positions are rune offsets (D001).
//
// It returns true if the text content changed (not just cursor movement),
// and sets the binding's changed flag so the runtime can emit EventChange.
func (b *Binding) ApplyEvent(evt core.Event) bool {
	if evt.Type != core.EventKeyDown {
		return false
	}

	ke, ok := evt.Data.(KeyEvent)
	if !ok {
		return false
	}

	textPtr := b.State.textPtr
	cursorPtr := b.State.cursorPtr

	if textPtr == nil || cursorPtr == nil {
		return false
	}

	switch {
	case ke.Key == "Backspace":
		if *cursorPtr == 0 {
			return false
		}
		runes := []rune(*textPtr)
		pos := *cursorPtr
		*textPtr = string(append(runes[:pos-1], runes[pos:]...))
		*cursorPtr = pos - 1
		b.changed = true
		return true

	case ke.Key == "ArrowLeft":
		if *cursorPtr > 0 {
			*cursorPtr--
		}
		return false

	case ke.Key == "ArrowRight":
		numRunes := utf8.RuneCountInString(*textPtr)
		if *cursorPtr < numRunes {
			*cursorPtr++
		}
		return false

	case ke.Rune != 0:
		if b.Props.MaxLength > 0 && utf8.RuneCountInString(*textPtr) >= b.Props.MaxLength {
			return false
		}
		runes := []rune(*textPtr)
		pos := *cursorPtr
		// Insert the rune at rune-offset pos.
		head := make([]rune, pos)
		copy(head, runes[:pos])
		tail := runes[pos:]
		*textPtr = string(append(append(head, ke.Rune), tail...))
		*cursorPtr = pos + 1
		b.changed = true
		return true

	default:
		return false
	}
}
