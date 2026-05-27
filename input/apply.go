package input

import "toolkit/core"

// KeyEvent describes a keyboard event payload for ApplyEvent.
type KeyEvent struct {
	Rune rune   // Printable character, zero for special keys.
	Key  string // Special key name: "Backspace", "ArrowLeft", "ArrowRight".
}

// ApplyEvent processes a core.Event and mutates the binding's state when
// the event represents a text input, backspace, or arrow key action.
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

	text := b.State.text.Get()

	switch {
	case ke.Key == "Backspace":
		if b.State.cursor == 0 {
			return false
		}
		pos := b.State.cursor
		text = text[:pos-1] + text[pos:]
		b.State.text.Set(text)
		b.State.cursor--
		b.changed = true
		return true

	case ke.Key == "ArrowLeft":
		if b.State.cursor > 0 {
			b.State.cursor--
		}
		return false

	case ke.Key == "ArrowRight":
		if b.State.cursor < len(text) {
			b.State.cursor++
		}
		return false

	case ke.Rune != 0:
		if b.Props.MaxLength > 0 && len(text) >= b.Props.MaxLength {
			return false
		}
		pos := b.State.cursor
		text = text[:pos] + string(ke.Rune) + text[pos:]
		b.State.text.Set(text)
		b.State.cursor++
		b.changed = true
		return true

	default:
		return false
	}
}
