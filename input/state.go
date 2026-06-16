package input

import "unicode/utf8"

// State holds controlled input state through external pointers.
// The component owns the backing variables; State reads/writes through pointers.
// D001: all positions are rune offsets.
// D002: hard break — no signal.Signal dependency.
type State struct {
	textPtr         *string
	cursorPtr       *int
	selStartPtr     *int
	selEndPtr       *int
	scrollOffsetPtr *int

	selectionAnchor    int
	selectionAnchorSet bool
}

// NewState creates a State bound to the given external pointers.
// selStartPtr and selEndPtr may be nil (no selection support).
func NewState(textPtr *string, cursorPtr, selStartPtr, selEndPtr *int) *State {
	return &State{
		textPtr:     textPtr,
		cursorPtr:   cursorPtr,
		selStartPtr: selStartPtr,
		selEndPtr:   selEndPtr,
	}
}

// NewStateWithScrollOffset creates a State with controlled horizontal scroll.
func NewStateWithScrollOffset(textPtr *string, cursorPtr, selStartPtr, selEndPtr, scrollOffsetPtr *int) *State {
	s := NewState(textPtr, cursorPtr, selStartPtr, selEndPtr)
	s.scrollOffsetPtr = scrollOffsetPtr
	return s
}

// Text returns the current text value.
func (s *State) Text() string {
	if s.textPtr == nil {
		return ""
	}
	return *s.textPtr
}

// SelectionStart returns the selection start position, or 0 if selection is
// not supported.
func (s *State) SelectionStart() int {
	if s.selStartPtr == nil {
		return 0
	}
	return *s.selStartPtr
}

// SelectionEnd returns the selection end position, or 0 if selection is
// not supported.
func (s *State) SelectionEnd() int {
	if s.selEndPtr == nil {
		return 0
	}
	return *s.selEndPtr
}

// Cursor returns the current cursor position clamped to [0, runeCount].
func (s *State) Cursor() int {
	if s.cursorPtr == nil {
		return 0
	}
	v := *s.cursorPtr
	if v < 0 {
		return 0
	}
	if n := utf8.RuneCountInString(*s.textPtr); v > n {
		return n
	}
	return v
}

// HasSelection returns true when both selStartPtr and selEndPtr are non-nil.
func (s *State) HasSelection() bool {
	return s.selStartPtr != nil && s.selEndPtr != nil
}

// SelectedText returns the selected text range, normalizing start/end order.
// Returns empty string when selection is not supported or start == end.
func (s *State) SelectedText() string {
	if !s.HasSelection() {
		return ""
	}
	start := *s.selStartPtr
	end := *s.selEndPtr
	if start > end {
		start, end = end, start
	}
	text := *s.textPtr
	runeCount := utf8.RuneCountInString(text)
	if start < 0 {
		start = 0
	}
	if end > runeCount {
		end = runeCount
	}
	if start >= end {
		return ""
	}
	runes := []rune(text)
	return string(runes[start:end])
}

// SetText replaces the backing text through the pointer.
func (s *State) SetText(t string) {
	if s.textPtr != nil {
		*s.textPtr = t
	}
}

// SetCursor sets the cursor position, clamped to [0, runeCount].
func (s *State) SetCursor(pos int) {
	if s.cursorPtr == nil {
		return
	}
	if pos < 0 {
		pos = 0
	}
	if n := utf8.RuneCountInString(*s.textPtr); pos > n {
		pos = n
	}
	*s.cursorPtr = pos
}

// SetSelection sets the selection start and end positions (rune offsets).
func (s *State) SetSelection(start, end int) {
	if s.selStartPtr != nil {
		*s.selStartPtr = start
	}
	if s.selEndPtr != nil {
		*s.selEndPtr = end
	}
}

// ScrollOffset returns the horizontal content scroll offset in pixels.
func (s *State) ScrollOffset() int {
	if s.scrollOffsetPtr == nil {
		return 0
	}
	if *s.scrollOffsetPtr < 0 {
		return 0
	}
	return *s.scrollOffsetPtr
}

// SetScrollOffset sets the horizontal content scroll offset in pixels.
func (s *State) SetScrollOffset(px int) {
	if s.scrollOffsetPtr == nil {
		return
	}
	if px < 0 {
		px = 0
	}
	*s.scrollOffsetPtr = px
}

func (s *State) setSelectionAnchor(pos int) {
	if pos < 0 {
		pos = 0
	}
	if s.textPtr != nil {
		if n := utf8.RuneCountInString(*s.textPtr); pos > n {
			pos = n
		}
	}
	s.selectionAnchor = pos
	s.selectionAnchorSet = true
}

func (s *State) clearSelectionAnchor() {
	s.selectionAnchor = 0
	s.selectionAnchorSet = false
}

// ClearSelection resets the selection by setting both start and end to the
// current cursor position. No-op if selection pointers are nil.
func (s *State) ClearSelection() {
	s.clearSelectionAnchor()
	if s.selStartPtr == nil || s.selEndPtr == nil {
		return
	}
	if s.cursorPtr != nil {
		*s.selStartPtr = *s.cursorPtr
		*s.selEndPtr = *s.cursorPtr
	} else {
		*s.selStartPtr = 0
		*s.selEndPtr = 0
	}
}
