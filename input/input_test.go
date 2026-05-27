package input

import (
	"testing"

	"toolkit/core"
)

func TestSnapshotReadsSignal(t *testing.T) {
	t.Parallel()
	s := NewState()
	s.Text().Set("hello")
	if got := s.Snapshot(); got != "hello" {
		t.Errorf("Snapshot() = %q, want %q", got, "hello")
	}
}

func TestTextInsertion(t *testing.T) {
	t.Parallel()
	s := NewState()
	b := NewBinding(Props{}, s)

	evt := core.Event{
		Type: core.EventKeyDown,
		Data: KeyEvent{Rune: 'a'},
	}
	if !b.ApplyEvent(evt) {
		t.Error("ApplyEvent returned false, want true for text insertion")
	}
	if got := s.Snapshot(); got != "a" {
		t.Errorf("text = %q, want %q", got, "a")
	}
	if s.Cursor() != 1 {
		t.Errorf("cursor = %d, want 1", s.Cursor())
	}

	// Insert another rune
	evt.Data = KeyEvent{Rune: 'b'}
	if !b.ApplyEvent(evt) {
		t.Error("ApplyEvent returned false, want true")
	}
	if got := s.Snapshot(); got != "ab" {
		t.Errorf("text = %q, want %q", got, "ab")
	}
	if s.Cursor() != 2 {
		t.Errorf("cursor = %d, want 2", s.Cursor())
	}
}

func TestBackspace(t *testing.T) {
	t.Parallel()
	s := NewState()
	s.Text().Set("hello")
	s.SetCursor(5) // at end

	b := NewBinding(Props{}, s)

	evt := core.Event{
		Type: core.EventKeyDown,
		Data: KeyEvent{Key: "Backspace"},
	}
	if !b.ApplyEvent(evt) {
		t.Error("ApplyEvent returned false, want true for backspace")
	}
	if got := s.Snapshot(); got != "hell" {
		t.Errorf("text = %q, want %q", got, "hell")
	}
	if s.Cursor() != 4 {
		t.Errorf("cursor = %d, want 4", s.Cursor())
	}

	// Backspace when cursor is at 0 — no-op
	s2 := NewState()
	s2.Text().Set("a")
	b2 := NewBinding(Props{}, s2)
	// cursor defaults to 0
	if b2.ApplyEvent(evt) {
		t.Error("ApplyEvent returned true for backspace at cursor=0, want false")
	}
}

func TestArrowCursorMovement(t *testing.T) {
	t.Parallel()
	s := NewState()
	s.Text().Set("abc")
	s.SetCursor(2) // between 'b' and 'c'

	b := NewBinding(Props{}, s)

	// ArrowLeft
	leftEvt := core.Event{
		Type: core.EventKeyDown,
		Data: KeyEvent{Key: "ArrowLeft"},
	}
	if b.ApplyEvent(leftEvt) {
		t.Error("ApplyEvent returned true for ArrowLeft, want false")
	}
	if s.Cursor() != 1 {
		t.Errorf("cursor after left = %d, want 1", s.Cursor())
	}

	// ArrowLeft again
	b.ApplyEvent(leftEvt)
	if s.Cursor() != 0 {
		t.Errorf("cursor after left = %d, want 0", s.Cursor())
	}

	// ArrowLeft at start — no-op
	b.ApplyEvent(leftEvt)
	if s.Cursor() != 0 {
		t.Errorf("cursor at start should stay 0, got %d", s.Cursor())
	}

	// ArrowRight
	rightEvt := core.Event{
		Type: core.EventKeyDown,
		Data: KeyEvent{Key: "ArrowRight"},
	}
	b.ApplyEvent(rightEvt)
	if s.Cursor() != 1 {
		t.Errorf("cursor after right = %d, want 1", s.Cursor())
	}

	// ArrowRight to end
	b.ApplyEvent(rightEvt)
	b.ApplyEvent(rightEvt)
	if s.Cursor() != 3 {
		t.Errorf("cursor at end = %d, want 3", s.Cursor())
	}

	// ArrowRight past end — no-op
	b.ApplyEvent(rightEvt)
	if s.Cursor() != 3 {
		t.Errorf("cursor past end should stay 3, got %d", s.Cursor())
	}
}

func TestChangeEmittedAfterMutation(t *testing.T) {
	t.Parallel()
	s := NewState()
	b := NewBinding(Props{}, s)

	// No change yet
	if b.Changed() {
		t.Error("Changed() == true before any event")
	}

	// Insert text — should mark changed
	evt := core.Event{
		Type: core.EventKeyDown,
		Data: KeyEvent{Rune: 'x'},
	}
	b.ApplyEvent(evt)
	if !b.Changed() {
		t.Error("Changed() == false after text insertion")
	}

	// Reset and check cleared
	b.ResetChanged()
	if b.Changed() {
		t.Error("Changed() == true after ResetChanged")
	}

	// Arrow movement — should NOT mark changed
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: KeyEvent{Key: "ArrowLeft"},
	})
	if b.Changed() {
		t.Error("Changed() == true after cursor movement only")
	}

	// Insert another character (cursor at 0, insertion at start)
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: KeyEvent{Rune: 'y'},
	})
	if !b.Changed() {
		t.Error("Changed() == false after second insertion")
	}

	// Backspace — should mark changed
	b.ResetChanged()
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: KeyEvent{Key: "Backspace"},
	})
	if !b.Changed() {
		t.Error("Changed() == false after backspace mutation")
	}
}

func TestApplyEventNonKeyDownIgnored(t *testing.T) {
	t.Parallel()
	s := NewState()
	b := NewBinding(Props{}, s)

	evt := core.Event{
		Type: core.EventClick,
		Data: "irrelevant",
	}
	if b.ApplyEvent(evt) {
		t.Error("ApplyEvent returned true for click event, want false")
	}
	if b.Changed() {
		t.Error("Changed() == true after click event")
	}
}

func TestApplyEventWrongDataTypeIgnored(t *testing.T) {
	t.Parallel()
	s := NewState()
	b := NewBinding(Props{}, s)

	evt := core.Event{
		Type: core.EventKeyDown,
		Data: "not a KeyEvent",
	}
	if b.ApplyEvent(evt) {
		t.Error("ApplyEvent returned true for bad Data type")
	}
}

func TestMaxLengthRespected(t *testing.T) {
	t.Parallel()
	s := NewState()
	b := NewBinding(Props{MaxLength: 3}, s)

	insert := func(r rune) bool {
		return b.ApplyEvent(core.Event{
			Type: core.EventKeyDown,
			Data: KeyEvent{Rune: r},
		})
	}

	if !insert('a') || !insert('b') || !insert('c') {
		t.Error("expected first 3 inserts to succeed")
	}
	if got := s.Snapshot(); got != "abc" {
		t.Errorf("text = %q, want %q", got, "abc")
	}

	// Fourth insert should be rejected
	if insert('d') {
		t.Error("insert past MaxLength should return false")
	}
	if got := s.Snapshot(); got != "abc" {
		t.Errorf("text after rejected insert = %q, want %q", got, "abc")
	}
}

func TestInsertionAtCursorPosition(t *testing.T) {
	t.Parallel()
	s := NewState()
	s.Text().Set("ac")
	s.SetCursor(1) // between 'a' and 'c'

	b := NewBinding(Props{}, s)
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: KeyEvent{Rune: 'b'},
	})

	if got := s.Snapshot(); got != "abc" {
		t.Errorf("text = %q, want %q", got, "abc")
	}
	if s.Cursor() != 2 {
		t.Errorf("cursor = %d, want 2", s.Cursor())
	}
}
