package input

import (
	"testing"

	"toolkit/core"
)

func TestSnapshotReadsSignal(t *testing.T) {
	t.Parallel()
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	s.SetText("hello")
	if got := s.Text(); got != "hello" {
		t.Errorf("Text() = %q, want %q", got, "hello")
	}
}

func TestTextInsertion(t *testing.T) {
	t.Parallel()
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	evt := core.Event{
		Type: core.EventKeyDown,
		Data: KeyEvent{Rune: 'a'},
	}
	if !b.ApplyEvent(evt) {
		t.Error("ApplyEvent returned false, want true for text insertion")
	}
	if got := s.Text(); got != "a" {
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
	if got := s.Text(); got != "ab" {
		t.Errorf("text = %q, want %q", got, "ab")
	}
	if s.Cursor() != 2 {
		t.Errorf("cursor = %d, want 2", s.Cursor())
	}
}

func TestBackspace(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 5
	s := NewState(&text, &cursor, nil, nil)

	b := NewBinding(Props{}, s)

	evt := core.Event{
		Type: core.EventKeyDown,
		Data: KeyEvent{Key: "Backspace"},
	}
	if !b.ApplyEvent(evt) {
		t.Error("ApplyEvent returned false, want true for backspace")
	}
	if got := s.Text(); got != "hell" {
		t.Errorf("text = %q, want %q", got, "hell")
	}
	if s.Cursor() != 4 {
		t.Errorf("cursor = %d, want 4", s.Cursor())
	}

	// Backspace when cursor is at 0 — no-op
	text2 := "a"
	cursor2 := 0
	s2 := NewState(&text2, &cursor2, nil, nil)
	b2 := NewBinding(Props{}, s2)
	if b2.ApplyEvent(evt) {
		t.Error("ApplyEvent returned true for backspace at cursor=0, want false")
	}
}

func TestArrowCursorMovement(t *testing.T) {
	t.Parallel()
	text := "abc"
	cursor := 2 // between 'b' and 'c'
	s := NewState(&text, &cursor, nil, nil)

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
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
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
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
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
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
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
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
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
	if got := s.Text(); got != "abc" {
		t.Errorf("text = %q, want %q", got, "abc")
	}

	// Fourth insert should be rejected
	if insert('d') {
		t.Error("insert past MaxLength should return false")
	}
	if got := s.Text(); got != "abc" {
		t.Errorf("text after rejected insert = %q, want %q", got, "abc")
	}
}

func TestInsertionAtCursorPosition(t *testing.T) {
	t.Parallel()
	text := "ac"
	cursor := 1 // between 'a' and 'c'
	s := NewState(&text, &cursor, nil, nil)

	b := NewBinding(Props{}, s)
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: KeyEvent{Rune: 'b'},
	})

	if got := s.Text(); got != "abc" {
		t.Errorf("text = %q, want %q", got, "abc")
	}
	if s.Cursor() != 2 {
		t.Errorf("cursor = %d, want 2", s.Cursor())
	}
}

func TestPropsExtendedFields(t *testing.T) {
	t.Parallel()
	p := Props{
		Placeholder: "Enter name",
		MaxLength:   50,
		Value:       "default",
		Name:        "username",
		Required:    true,
	}
	if p.Placeholder != "Enter name" {
		t.Errorf("Placeholder = %q, want %q", p.Placeholder, "Enter name")
	}
	if p.MaxLength != 50 {
		t.Errorf("MaxLength = %d, want 50", p.MaxLength)
	}
	if p.Value != "default" {
		t.Errorf("Value = %q, want %q", p.Value, "default")
	}
	if p.Name != "username" {
		t.Errorf("Name = %q, want %q", p.Name, "username")
	}
	if !p.Required {
		t.Error("Required = false, want true")
	}

	// Zero values should be acceptable for all fields.
	p2 := Props{}
	if p2.Value != "" {
		t.Errorf("zero Value = %q, want %q", p2.Value, "")
	}
	if p2.Required {
		t.Error("zero Required = true, want false")
	}
}

func TestPropsValueInBinding(t *testing.T) {
	t.Parallel()
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	p := Props{Value: "initial"}
	b := NewBinding(p, s)

	// Value is a config property; the text state is initially empty.
	if got := s.Text(); got != "" {
		t.Errorf("initial state text = %q, want empty", got)
	}

	// Verify the Props are stored on the binding.
	if b.Props.Value != "initial" {
		t.Errorf("b.Props.Value = %q, want %q", b.Props.Value, "initial")
	}
	_ = b // use binding
}

func TestPointerMutationSemantics(t *testing.T) {
	t.Parallel()
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: KeyEvent{Rune: 'a'},
	})

	// The component's variable should have changed.
	if text != "a" {
		t.Errorf("component text = %q, want %q", text, "a")
	}
	if cursor != 1 {
		t.Errorf("component cursor = %d, want 1", cursor)
	}
}

func TestNilSelectionNoSelection(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)

	if s.HasSelection() {
		t.Error("HasSelection() = true with nil ptrs, want false")
	}
	if got := s.SelectedText(); got != "" {
		t.Errorf("SelectedText() = %q, want empty", got)
	}
}

func TestHasSelectionWithPointers(t *testing.T) {
	t.Parallel()
	text := "hello world"
	cursor := 0
	selStart := 0
	selEnd := 5
	s := NewState(&text, &cursor, &selStart, &selEnd)

	if !s.HasSelection() {
		t.Error("HasSelection() = false with non-nil ptrs, want true")
	}
	if got := s.SelectedText(); got != "hello" {
		t.Errorf("SelectedText() = %q, want %q", got, "hello")
	}
}

func TestSelectedTextNormalizesOrder(t *testing.T) {
	t.Parallel()
	text := "hello world"
	cursor := 0
	selStart := 5
	selEnd := 0
	s := NewState(&text, &cursor, &selStart, &selEnd)

	if got := s.SelectedText(); got != "hello" {
		t.Errorf("SelectedText() = %q, want %q", got, "hello")
	}
}

func TestSelectedTextEmptyWhenEqual(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 0
	selStart := 2
	selEnd := 2
	s := NewState(&text, &cursor, &selStart, &selEnd)

	if !s.HasSelection() {
		t.Error("HasSelection() = false with equal start/end, want true")
	}
	if got := s.SelectedText(); got != "" {
		t.Errorf("SelectedText() = %q, want empty", got)
	}
}
