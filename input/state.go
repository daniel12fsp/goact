package input

import "toolkit/signal"

// State holds the reactive state of a text input.
type State struct {
	text   *signal.Signal[string]
	cursor int
}

// NewState creates a State with an empty text signal.
func NewState() *State {
	return &State{
		text: signal.New("input.text", ""),
	}
}

// Snapshot returns the current text value from the underlying signal.
func (s *State) Snapshot() string {
	return s.text.Get()
}

// Text returns the underlying text signal for direct access or subscription.
func (s *State) Text() *signal.Signal[string] {
	return s.text
}

// Cursor returns the current cursor position.
func (s *State) Cursor() int {
	return s.cursor
}

// SetCursor sets the cursor position, clamped to [0, len(text)].
func (s *State) SetCursor(pos int) {
	if pos < 0 {
		pos = 0
	}
	if n := len(s.text.Get()); pos > n {
		pos = n
	}
	s.cursor = pos
}
