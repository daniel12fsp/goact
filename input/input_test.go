package input

import (
	"errors"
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
		Data: core.KeyEventData{Rune: 'a'},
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
	evt.Data = core.KeyEventData{Rune: 'b'}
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
		Data: core.KeyEventData{Key: "Backspace"},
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
		Data: core.KeyEventData{Key: "ArrowLeft"},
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
		Data: core.KeyEventData{Key: "ArrowRight"},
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
		Data: core.KeyEventData{Rune: 'x'},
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
		Data: core.KeyEventData{Key: "ArrowLeft"},
	})
	if b.Changed() {
		t.Error("Changed() == true after cursor movement only")
	}

	// Insert another character (cursor at 0, insertion at start)
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Rune: 'y'},
	})
	if !b.Changed() {
		t.Error("Changed() == false after second insertion")
	}

	// Backspace — should mark changed
	b.ResetChanged()
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Backspace"},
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
		Data: core.StringPayload("irrelevant"),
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
		Data: core.StringPayload("not a KeyEvent"),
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
			Data: core.KeyEventData{Rune: r},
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
		Data: core.KeyEventData{Rune: 'b'},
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
		Data: core.KeyEventData{Rune: 'a'},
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

// ---------------------------------------------------------------------------
// Extended editing keys (TASK-008)
// ---------------------------------------------------------------------------

func keyEvent(key string, mods uint16) core.Event {
	return core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: key, Modifiers: mods},
	}
}

func runeEvent(r rune, mods uint16) core.Event {
	return core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Rune: r, Modifiers: mods},
	}
}

func TestDelete(t *testing.T) {
	t.Parallel()

	// Delete middle character.
	text := "abcd"
	cursor := 1
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	if !b.ApplyEvent(keyEvent("Delete", 0)) {
		t.Error("Delete returned false, want true")
	}
	if got := s.Text(); got != "acd" {
		t.Errorf("text after Delete = %q, want %q", got, "acd")
	}
	if s.Cursor() != 1 {
		t.Errorf("cursor after Delete = %d, want 1", s.Cursor())
	}

	// Delete rest of characters until empty.
	b.ApplyEvent(keyEvent("Delete", 0))
	if got := s.Text(); got != "ad" {
		t.Errorf("text after second Delete = %q, want %q", got, "ad")
	}
	b.ApplyEvent(keyEvent("Delete", 0))
	if got := s.Text(); got != "a" {
		t.Errorf("text after third Delete = %q, want %q", got, "a")
	}

	// Delete when cursor == len(text) — no-op.
	if b.ApplyEvent(keyEvent("Delete", 0)) {
		t.Error("Delete at end returned true, want false")
	}
	if got := s.Text(); got != "a" {
		t.Errorf("text after Delete at end = %q, want %q", got, "a")
	}
}

func TestDeleteAtStart(t *testing.T) {
	t.Parallel()
	text := "abc"
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	if !b.ApplyEvent(keyEvent("Delete", 0)) {
		t.Error("Delete at start returned false, want true")
	}
	if got := s.Text(); got != "bc" {
		t.Errorf("text after Delete at start = %q, want %q", got, "bc")
	}
	if s.Cursor() != 0 {
		t.Errorf("cursor after Delete at start = %d, want 0", s.Cursor())
	}
}

func TestHome(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 3
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	if b.ApplyEvent(keyEvent("Home", 0)) {
		t.Error("Home returned true, want false")
	}
	if s.Cursor() != 0 {
		t.Errorf("cursor after Home = %d, want 0", s.Cursor())
	}

	// Home at position 0 — no-op.
	if b.ApplyEvent(keyEvent("Home", 0)) {
		t.Error("Home at 0 returned true, want false")
	}
	if s.Cursor() != 0 {
		t.Errorf("cursor should stay 0, got %d", s.Cursor())
	}
}

func TestEnd(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	if b.ApplyEvent(keyEvent("End", 0)) {
		t.Error("End returned true, want false")
	}
	if s.Cursor() != 5 {
		t.Errorf("cursor after End = %d, want 5", s.Cursor())
	}

	// End at end — no-op.
	if b.ApplyEvent(keyEvent("End", 0)) {
		t.Error("End at end returned true, want false")
	}
	if s.Cursor() != 5 {
		t.Errorf("cursor should stay 5, got %d", s.Cursor())
	}
}

func TestCtrlArrowLeft(t *testing.T) {
	t.Parallel()
	text := "hello world"
	cursor := 6 // start of "world"
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	evt := keyEvent("ArrowLeft", core.CtrlMask)
	if b.ApplyEvent(evt) {
		t.Error("Ctrl+ArrowLeft returned true, want false")
	}
	if s.Cursor() != 0 {
		t.Errorf("cursor after Ctrl+Left = %d, want 0", s.Cursor())
	}

	// Ctrl+Left at start — no-op.
	if b.ApplyEvent(evt) {
		t.Error("Ctrl+Left at start returned true, want false")
	}
	if s.Cursor() != 0 {
		t.Errorf("cursor at start should stay 0, got %d", s.Cursor())
	}
}

func TestCtrlArrowRight(t *testing.T) {
	t.Parallel()
	text := "hello world"
	cursor := 0 // start of "hello"
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	evt := keyEvent("ArrowRight", core.CtrlMask)
	if b.ApplyEvent(evt) {
		t.Error("Ctrl+ArrowRight returned true, want false")
	}
	if s.Cursor() != 5 {
		t.Errorf("cursor after Ctrl+Right = %d, want 5", s.Cursor())
	}

	// Ctrl+Right at end-of-word boundary return same position — no-op.
	if b.ApplyEvent(evt) {
		t.Errorf("Ctrl+Right from boundary returned true, want false; cursor=%d", s.Cursor())
	}
}

func TestCtrlBackspace(t *testing.T) {
	t.Parallel()
	text := "hello world"
	cursor := 11 // end of text
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	evt := keyEvent("Backspace", core.CtrlMask)
	if !b.ApplyEvent(evt) {
		t.Error("Ctrl+Backspace returned false, want true")
	}
	if got := s.Text(); got != "hello " {
		t.Errorf("text after Ctrl+Bksp = %q, want %q", got, "hello ")
	}
	if s.Cursor() != 6 {
		t.Errorf("cursor after Ctrl+Bksp = %d, want 6", s.Cursor())
	}

	// Ctrl+Backspace at start — no-op.
	text2 := "a"
	cursor2 := 0
	s2 := NewState(&text2, &cursor2, nil, nil)
	b2 := NewBinding(Props{}, s2)
	if b2.ApplyEvent(evt) {
		t.Error("Ctrl+Backspace at cursor=0 returned true, want false")
	}
}

func TestCtrlDelete(t *testing.T) {
	t.Parallel()
	text := "hello world"
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	evt := keyEvent("Delete", core.CtrlMask)
	if !b.ApplyEvent(evt) {
		t.Error("Ctrl+Delete returned false, want true")
	}
	if got := s.Text(); got != " world" {
		t.Errorf("text after Ctrl+Delete = %q, want %q", got, " world")
	}
	if s.Cursor() != 0 {
		t.Errorf("cursor after Ctrl+Delete = %d, want 0", s.Cursor())
	}

	// Ctrl+Delete at end — no-op.
	text2 := "a"
	cursor2 := 1
	s2 := NewState(&text2, &cursor2, nil, nil)
	b2 := NewBinding(Props{}, s2)
	if b2.ApplyEvent(evt) {
		t.Error("Ctrl+Delete at end returned true, want false")
	}
}

func TestCtrlA(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 0
	selStart := 0
	selEnd := 0
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{}, s)

	evt := runeEvent('a', core.CtrlMask)
	if b.ApplyEvent(evt) {
		t.Error("Ctrl+A returned true, want false")
	}
	if selStart != 0 {
		t.Errorf("selStart after Ctrl+A = %d, want 0", selStart)
	}
	if selEnd != 5 {
		t.Errorf("selEnd after Ctrl+A = %d, want 5", selEnd)
	}
	if s.Cursor() != 5 {
		t.Errorf("cursor after Ctrl+A = %d, want 5", s.Cursor())
	}
}

func TestCtrlAEmptyText(t *testing.T) {
	t.Parallel()
	text := ""
	cursor := 0
	selStart := 0
	selEnd := 0
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{}, s)

	evt := runeEvent('a', core.CtrlMask)
	if b.ApplyEvent(evt) {
		t.Error("Ctrl+A on empty text returned true, want false")
	}
	if selStart != 0 || selEnd != 0 {
		t.Errorf("selStart/selEnd after Ctrl+A on empty = %d/%d, want 0/0", selStart, selEnd)
	}
}

func TestCtrlDoesNotInsertRune(t *testing.T) {
	t.Parallel()
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	// Ctrl+'x' should NOT insert 'x'.
	evt := runeEvent('x', core.CtrlMask)
	if b.ApplyEvent(evt) {
		t.Error("Ctrl+rune returned true, want false")
	}
	if s.Text() != "" {
		t.Errorf("text after Ctrl+rune = %q, want empty", s.Text())
	}
}

func TestHomeWithShiftSelection(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 3
	selStart := 0
	selEnd := 0
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{}, s)

	evt := keyEvent("Home", core.ShiftMask)
	if b.ApplyEvent(evt) {
		t.Error("Shift+Home returned true, want false")
	}
	if s.Cursor() != 0 {
		t.Errorf("cursor after Shift+Home = %d, want 0", s.Cursor())
	}
	if selStart != 0 {
		t.Errorf("selStart after Shift+Home = %d, want 0", selStart)
	}
	if selEnd != 3 {
		t.Errorf("selEnd after Shift+Home = %d, want 3", selEnd)
	}
}

func TestEndWithShiftSelection(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 1
	selStart := 0
	selEnd := 0
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{}, s)

	evt := keyEvent("End", core.ShiftMask)
	if b.ApplyEvent(evt) {
		t.Error("Shift+End returned true, want false")
	}
	if s.Cursor() != 5 {
		t.Errorf("cursor after Shift+End = %d, want 5", s.Cursor())
	}
	if selStart != 1 {
		t.Errorf("selStart after Shift+End = %d, want 1", selStart)
	}
	if selEnd != 5 {
		t.Errorf("selEnd after Shift+End = %d, want 5", selEnd)
	}
}

func TestShiftArrowExtendsSelection(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 2
	selStart := 0
	selEnd := 0
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{}, s)

	// Shift+ArrowRight.
	evt := keyEvent("ArrowRight", core.ShiftMask)
	if b.ApplyEvent(evt) {
		t.Error("Shift+ArrowRight returned true, want false")
	}
	if s.Cursor() != 3 {
		t.Errorf("cursor after Shift+Right = %d, want 3", s.Cursor())
	}
	if selStart != 2 {
		t.Errorf("selStart = %d, want 2", selStart)
	}
	if selEnd != 3 {
		t.Errorf("selEnd = %d, want 3", selEnd)
	}

	// Shift+ArrowLeft back to the anchor shrinks the selection to empty.
	leftEvt := keyEvent("ArrowLeft", core.ShiftMask)
	if b.ApplyEvent(leftEvt) {
		t.Error("Shift+ArrowLeft returned true, want false")
	}
	if s.Cursor() != 2 {
		t.Errorf("cursor after Shift+Left back = %d, want 2", s.Cursor())
	}
	if selStart != 2 || selEnd != 2 {
		t.Errorf("selection after Shift+Left back = %d/%d, want 2/2", selStart, selEnd)
	}

	// Keeping Shift held extends from the original anchor in the other direction.
	if b.ApplyEvent(leftEvt) {
		t.Error("second Shift+ArrowLeft returned true, want false")
	}
	if s.Cursor() != 1 {
		t.Errorf("cursor after second Shift+Left = %d, want 1", s.Cursor())
	}
	if selStart != 1 || selEnd != 2 {
		t.Errorf("selection after second Shift+Left = %d/%d, want 1/2", selStart, selEnd)
	}

	// Non-Shift Arrow clears selection.
	plainLeft := keyEvent("ArrowLeft", 0)
	b.ApplyEvent(plainLeft)
	if s.Cursor() != 0 {
		t.Errorf("cursor after plain left = %d, want 0", s.Cursor())
	}
	if selStart != 0 || selEnd != 0 {
		t.Errorf("sel after plain left = %d/%d, want 0/0", selStart, selEnd)
	}
}

func TestDeleteInMiddleOfMultiByte(t *testing.T) {
	t.Parallel()
	text := "a\u00e9c" // a, é (2 bytes), c — 3 runes
	cursor := 1        // at é
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	if !b.ApplyEvent(keyEvent("Delete", 0)) {
		t.Error("Delete on multi-byte text returned false")
	}
	if got := s.Text(); got != "ac" {
		t.Errorf("text after Delete multi-byte = %q, want %q", got, "ac")
	}
	if s.Cursor() != 1 {
		t.Errorf("cursor after Delete multi-byte = %d, want 1", s.Cursor())
	}
}

func TestWordBoundaryForward(t *testing.T) {
	t.Parallel()
	runes := []rune("hello world")

	// From start of "hello", forward to boundary after "hello".
	got := wordBoundary(runes, 0, 1)
	if got != 5 {
		t.Errorf("wordBoundary('hello world', 0, forward) = %d, want 5", got)
	}

	// From start of "world", forward to end.
	got = wordBoundary(runes, 6, 1)
	if got != 11 {
		t.Errorf("wordBoundary('hello world', 6, forward) = %d, want 11", got)
	}

	// From space, forward to end of "world".
	got = wordBoundary(runes, 5, 1)
	if got != 11 {
		t.Errorf("wordBoundary('hello world', 5, forward) = %d, want 11", got)
	}
}

func TestWordBoundaryBackward(t *testing.T) {
	t.Parallel()
	runes := []rune("hello world")

	// From start of "world", backward to start of "hello".
	got := wordBoundary(runes, 6, -1)
	if got != 0 {
		t.Errorf("wordBoundary('hello world', 6, backward) = %d, want 0", got)
	}

	// From end of text, backward to start of "world".
	got = wordBoundary(runes, 11, -1)
	if got != 6 {
		t.Errorf("wordBoundary('hello world', 11, backward) = %d, want 6", got)
	}

	// From start, backward stays at 0.
	got = wordBoundary(runes, 0, -1)
	if got != 0 {
		t.Errorf("wordBoundary('hello world', 0, backward) = %d, want 0", got)
	}
}

func TestWordBoundaryUnderscoreIsWordChar(t *testing.T) {
	t.Parallel()
	runes := []rune("abc_def")

	// Forward from 0 goes through entire identifier to end.
	got := wordBoundary(runes, 0, 1)
	if got != 7 {
		t.Errorf("wordBoundary('abc_def', 0, forward) = %d, want 7", got)
	}

	// Backward from end goes to start of identifier.
	got = wordBoundary(runes, 7, -1)
	if got != 0 {
		t.Errorf("wordBoundary('abc_def', 7, backward) = %d, want 0", got)
	}
}

func TestWordBoundaryEmpty(t *testing.T) {
	t.Parallel()
	runes := []rune("")
	got := wordBoundary(runes, 0, 1)
	if got != 0 {
		t.Errorf("wordBoundary('', 0, forward) = %d, want 0", got)
	}
	got = wordBoundary(runes, 0, -1)
	if got != 0 {
		t.Errorf("wordBoundary('', 0, backward) = %d, want 0", got)
	}
}

func TestWordBoundarySingleChar(t *testing.T) {
	t.Parallel()
	runes := []rune("a")
	got := wordBoundary(runes, 0, 1)
	if got != 1 {
		t.Errorf("wordBoundary('a', 0, forward) = %d, want 1", got)
	}
	got = wordBoundary(runes, 1, -1)
	if got != 0 {
		t.Errorf("wordBoundary('a', 1, backward) = %d, want 0", got)
	}
}

func TestCtrlArrowRightAlreadyAtEnd(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 5
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	evt := keyEvent("ArrowRight", core.CtrlMask)
	if b.ApplyEvent(evt) {
		t.Error("Ctrl+Right at end returned true, want false")
	}
	if s.Cursor() != 5 {
		t.Errorf("cursor = %d, want 5", s.Cursor())
	}
}

func TestCtrlArrowLeftAlreadyAtStart(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	evt := keyEvent("ArrowLeft", core.CtrlMask)
	if b.ApplyEvent(evt) {
		t.Error("Ctrl+Left at start returned true, want false")
	}
	if s.Cursor() != 0 {
		t.Errorf("cursor = %d, want 0", s.Cursor())
	}
}

func TestCtrlBackspaceAtStart(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	evt := keyEvent("Backspace", core.CtrlMask)
	if b.ApplyEvent(evt) {
		t.Error("Ctrl+Backspace at start returned true, want false")
	}
	if s.Text() != "hello" {
		t.Errorf("text = %q, want %q", s.Text(), "hello")
	}
	if s.Cursor() != 0 {
		t.Errorf("cursor = %d, want 0", s.Cursor())
	}
}

func TestCtrlDeleteAtEnd(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 5
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	evt := keyEvent("Delete", core.CtrlMask)
	if b.ApplyEvent(evt) {
		t.Error("Ctrl+Delete at end returned true, want false")
	}
	if s.Text() != "hello" {
		t.Errorf("text = %q, want %q", s.Text(), "hello")
	}
	if s.Cursor() != 5 {
		t.Errorf("cursor = %d, want 5", s.Cursor())
	}
}

// ---------------------------------------------------------------------------
// Selection replacement & ClearSelection (TASK-009)
// ---------------------------------------------------------------------------

func TestClearSelection(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 2
	// Use non-nil pointers so HasSelection is true.
	selStart := 0
	selEnd := 5
	s := NewState(&text, &cursor, &selStart, &selEnd)

	s.ClearSelection()

	// HasSelection still true (non-nil pointers), but SelectedText is empty.
	if !s.HasSelection() {
		t.Error("HasSelection() after ClearSelection = false, want true (pointers still non-nil)")
	}
	if got := s.SelectedText(); got != "" {
		t.Errorf("SelectedText() after ClearSelection = %q, want empty", got)
	}
	if selStart != 2 || selEnd != 2 {
		t.Errorf("selStart/selEnd after ClearSelection = %d/%d, want 2/2", selStart, selEnd)
	}
}

func TestTypingReplacesSelection(t *testing.T) {
	t.Parallel()
	text := "abcd"
	cursor := 0
	selStart := 1
	selEnd := 3 // range [1,3) = "bc"
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{}, s)

	evt := runeEvent('X', 0)
	if !b.ApplyEvent(evt) {
		t.Error("typing with selection returned false, want true")
	}
	if got := s.Text(); got != "aXd" {
		t.Errorf("text after typing over selection = %q, want %q", got, "aXd")
	}
	if s.Cursor() != 2 {
		t.Errorf("cursor after typing over selection = %d, want 2", s.Cursor())
	}
}

func TestTypingReplacesBackwardsSelection(t *testing.T) {
	t.Parallel()
	text := "abcd"
	cursor := 3
	selStart := 3 // selStart > selEnd, normalized to [1,3)
	selEnd := 1
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{}, s)

	evt := runeEvent('Y', 0)
	if !b.ApplyEvent(evt) {
		t.Error("typing over backwards selection returned false, want true")
	}
	if got := s.Text(); got != "aYd" {
		t.Errorf("text after typing over backwds selection = %q, want %q", got, "aYd")
	}
	if s.Cursor() != 2 {
		t.Errorf("cursor = %d, want 2", s.Cursor())
	}
}

func TestTypingReplacesSelectionRespectsMaxLength(t *testing.T) {
	t.Parallel()
	text := "abcd"
	cursor := 0
	selStart := 1
	selEnd := 4 // range [1,4) = "bcd"
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{MaxLength: 2}, s) // max 2, selection is 3 chars, replacement is 1 char -> total 2

	evt := runeEvent('X', 0)
	if !b.ApplyEvent(evt) {
		t.Error("typing over selection within MaxLength returned false, want true")
	}
	if got := s.Text(); got != "aX" {
		t.Errorf("text = %q, want %q", got, "aX")
	}
}

func TestBackspaceWithSelection(t *testing.T) {
	t.Parallel()
	text := "abcd"
	cursor := 3
	selStart := 1
	selEnd := 3 // [1,3) = "bc"
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{}, s)

	evt := keyEvent("Backspace", 0)
	if !b.ApplyEvent(evt) {
		t.Error("Backspace with selection returned false, want true")
	}
	if got := s.Text(); got != "ad" {
		t.Errorf("text after Backspace with selection = %q, want %q", got, "ad")
	}
	if s.Cursor() != 1 {
		t.Errorf("cursor after Backspace with selection = %d, want 1", s.Cursor())
	}
}

func TestDeleteWithSelection(t *testing.T) {
	t.Parallel()
	text := "abcd"
	cursor := 0
	selStart := 1
	selEnd := 3 // [1,3) = "bc"
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{}, s)

	evt := keyEvent("Delete", 0)
	if !b.ApplyEvent(evt) {
		t.Error("Delete with selection returned false, want true")
	}
	if got := s.Text(); got != "ad" {
		t.Errorf("text after Delete with selection = %q, want %q", got, "ad")
	}
	if s.Cursor() != 1 {
		t.Errorf("cursor after Delete with selection = %d, want 1", s.Cursor())
	}
}

func TestCtrlBackspaceWithSelection(t *testing.T) {
	t.Parallel()
	text := "abcd"
	cursor := 0
	selStart := 1
	selEnd := 3
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{}, s)

	evt := keyEvent("Backspace", core.CtrlMask)
	if !b.ApplyEvent(evt) {
		t.Error("Ctrl+Backspace with selection returned false, want true")
	}
	if got := s.Text(); got != "ad" {
		t.Errorf("text after Ctrl+Backspace with selection = %q, want %q", got, "ad")
	}
	if s.Cursor() != 1 {
		t.Errorf("cursor = %d, want 1", s.Cursor())
	}
}

func TestCtrlDeleteWithSelection(t *testing.T) {
	t.Parallel()
	text := "abcd"
	cursor := 0
	selStart := 1
	selEnd := 3
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{}, s)

	evt := keyEvent("Delete", core.CtrlMask)
	if !b.ApplyEvent(evt) {
		t.Error("Ctrl+Delete with selection returned false, want true")
	}
	if got := s.Text(); got != "ad" {
		t.Errorf("text after Ctrl+Delete with selection = %q, want %q", got, "ad")
	}
	if s.Cursor() != 1 {
		t.Errorf("cursor = %d, want 1", s.Cursor())
	}
}

// ---------------------------------------------------------------------------
// Validation hook tests (TASK-018)
// ---------------------------------------------------------------------------

func TestValidateCalledAfterMutation(t *testing.T) {
	t.Parallel()
	var called bool
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{
		Validate: func(txt string) error {
			called = true
			return nil
		},
	}, s)

	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Rune: 'a'},
	})
	if !called {
		t.Error("Validate was not called after text mutation")
	}
}

func TestValidationErrorStoredOnBinding(t *testing.T) {
	t.Parallel()
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{
		Validate: func(txt string) error {
			return errors.New("invalid")
		},
	}, s)

	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Rune: 'a'},
	})

	if err := b.ValidationError(); err == nil {
		t.Error("ValidationError() = nil, want error")
	} else if err.Error() != "invalid" {
		t.Errorf("ValidationError() = %q, want %q", err.Error(), "invalid")
	}
}

func TestValidationErrorClearedOnValidInput(t *testing.T) {
	t.Parallel()
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{
		Validate: func(txt string) error {
			if txt == "bad" {
				return errors.New("invalid")
			}
			return nil
		},
	}, s)

	// Type "b" — valid
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Rune: 'b'},
	})
	if err := b.ValidationError(); err != nil {
		t.Errorf("ValidationError() = %v, want nil after valid input", err)
	}

	// Type "a" — now "ba" — still valid
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Rune: 'a'},
	})
	if err := b.ValidationError(); err != nil {
		t.Errorf("ValidationError() = %v, want nil after valid input", err)
	}

	// Type "d" — now "bad" — invalid
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Rune: 'd'},
	})
	if err := b.ValidationError(); err == nil {
		t.Error("ValidationError() = nil, want error after 'bad'")
	} else if err.Error() != "invalid" {
		t.Errorf("ValidationError() = %q, want %q", err.Error(), "invalid")
	}

	// Backspace — now "ba" — valid again, error cleared
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Backspace"},
	})
	if err := b.ValidationError(); err != nil {
		t.Errorf("ValidationError() = %v, want nil after fixing input", err)
	}
}

func TestValidateNilNoError(t *testing.T) {
	t.Parallel()
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s) // Validate is nil

	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Rune: 'a'},
	})

	if err := b.ValidationError(); err != nil {
		t.Errorf("ValidationError() = %v, want nil when Validate is nil", err)
	}
}

func TestRequiredReturnsErrorOnEmpty(t *testing.T) {
	t.Parallel()
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{Required: true}, s)

	// Insert then backspace to leave empty — triggers validation.
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Rune: 'a'},
	})
	if err := b.ValidationError(); err != nil {
		t.Errorf("ValidationError() = %v, want nil when non-empty", err)
	}

	// Backspace to empty
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Backspace"},
	})
	if err := b.ValidationError(); err == nil {
		t.Error("ValidationError() = nil, want error when Required and empty")
	} else if err.Error() != "input: Validate [required]" {
		t.Errorf("ValidationError() = %q, want %q", err.Error(), "input: Validate [required]")
	}
}

func TestRequiredWithValidateCustom(t *testing.T) {
	t.Parallel()
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	// Both Required and Validate set.
	b := NewBinding(Props{
		Required: true,
		Validate: func(txt string) error {
			if txt == "" {
				return nil // not reached — Required takes precedence
			}
			return nil
		},
	}, s)

	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Rune: 'x'},
	})
	if err := b.ValidationError(); err != nil {
		t.Errorf("ValidationError() = %v, want nil after valid input with Required+Validate", err)
	}

	// Backspace to empty — Required takes precedence.
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Backspace"},
	})
	if err := b.ValidationError(); err == nil {
		t.Error("ValidationError() = nil, want 'required' error on empty")
	} else if err.Error() != "input: Validate [required]" {
		t.Errorf("ValidationError() = %q, want %q", err.Error(), "input: Validate [required]")
	}
}

func TestValidationNotCalledOnCursorMovement(t *testing.T) {
	t.Parallel()
	callCount := 0
	text := "hello"
	cursor := 3
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{
		Validate: func(txt string) error {
			callCount++
			return nil
		},
	}, s)

	// Cursor movement — no validation call.
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowLeft"},
	})
	if callCount != 0 {
		t.Errorf("Validate called %d times on cursor movement, want 0", callCount)
	}

	// Text mutation — validation called.
	b.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Backspace"},
	})
	if callCount != 1 {
		t.Errorf("Validate called %d times after mutation, want 1", callCount)
	}
}

func TestSetValidationError(t *testing.T) {
	t.Parallel()
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{}, s)

	// Manually set error.
	b.SetValidationError(errors.New("test"))
	if err := b.ValidationError(); err == nil {
		t.Error("ValidationError() = nil after SetValidationError, want error")
	}

	// Clear it.
	b.SetValidationError(nil)
	if err := b.ValidationError(); err != nil {
		t.Errorf("ValidationError() = %v after SetValidationError(nil), want nil", err)
	}
}

// ---------------------------------------------------------------------------
// Disabled + ReadOnly input states (TASK-019)
// ---------------------------------------------------------------------------

func TestDisabledRejectsAllEvents(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 3
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{Disabled: true}, s)

	// All events should return false (no change).
	tests := []struct {
		name string
		evt  core.Event
	}{
		{"text insertion", runeEvent('x', 0)},
		{"backspace", keyEvent("Backspace", 0)},
		{"delete", keyEvent("Delete", 0)},
		{"arrow left", keyEvent("ArrowLeft", 0)},
		{"arrow right", keyEvent("ArrowRight", 0)},
		{"home", keyEvent("Home", 0)},
		{"end", keyEvent("End", 0)},
		{"ctrl+a", runeEvent('a', core.CtrlMask)},
		{"ctrl+arrow left", keyEvent("ArrowLeft", core.CtrlMask)},
		{"ctrl+backspace", keyEvent("Backspace", core.CtrlMask)},
		{"ctrl+delete", keyEvent("Delete", core.CtrlMask)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if b.ApplyEvent(tt.evt) {
				t.Errorf("ApplyEvent returned true for %s on disabled field", tt.name)
			}
		})
	}

	// Text and cursor must remain unchanged.
	if got := s.Text(); got != "hello" {
		t.Errorf("text changed to %q, want %q", got, "hello")
	}
	if s.Cursor() != 3 {
		t.Errorf("cursor changed to %d, want 3", s.Cursor())
	}
}

func TestReadOnlyRejectsMutations(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 3
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{ReadOnly: true}, s)

	// Mutations should return false.
	tests := []struct {
		name string
		evt  core.Event
	}{
		{"text insertion", runeEvent('x', 0)},
		{"backspace", keyEvent("Backspace", 0)},
		{"delete", keyEvent("Delete", 0)},
		{"ctrl+backspace", keyEvent("Backspace", core.CtrlMask)},
		{"ctrl+delete", keyEvent("Delete", core.CtrlMask)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if b.ApplyEvent(tt.evt) {
				t.Errorf("ApplyEvent returned true for %s on read-only field", tt.name)
			}
		})
	}

	// Text must remain unchanged.
	if got := s.Text(); got != "hello" {
		t.Errorf("text changed to %q, want %q", got, "hello")
	}
}

func TestReadOnlyAcceptsCursorMovement(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{ReadOnly: true}, s)

	// ArrowRight from 0 to 5.
	for i := 0; i < 5; i++ {
		if b.ApplyEvent(keyEvent("ArrowRight", 0)) {
			t.Error("ArrowRight on read-only returned true, want false")
		}
	}
	if s.Cursor() != 5 {
		t.Errorf("cursor after ArrowRight = %d, want 5", s.Cursor())
	}

	// ArrowLeft back to 2.
	for i := 0; i < 3; i++ {
		b.ApplyEvent(keyEvent("ArrowLeft", 0))
	}
	if s.Cursor() != 2 {
		t.Errorf("cursor after ArrowLeft = %d, want 2", s.Cursor())
	}

	// Text unchanged.
	if got := s.Text(); got != "hello" {
		t.Errorf("text = %q, want %q", got, "hello")
	}
}

func TestReadOnlyAcceptsHomeEnd(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 3
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{ReadOnly: true}, s)

	// Home.
	if b.ApplyEvent(keyEvent("Home", 0)) {
		t.Error("Home on read-only returned true, want false")
	}
	if s.Cursor() != 0 {
		t.Errorf("cursor after Home = %d, want 0", s.Cursor())
	}

	// End.
	if b.ApplyEvent(keyEvent("End", 0)) {
		t.Error("End on read-only returned true, want false")
	}
	if s.Cursor() != 5 {
		t.Errorf("cursor after End = %d, want 5", s.Cursor())
	}
}

func TestReadOnlyAcceptsCtrlA(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 0
	selStart := 0
	selEnd := 0
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{ReadOnly: true}, s)

	evt := runeEvent('a', core.CtrlMask)
	if b.ApplyEvent(evt) {
		t.Error("Ctrl+A on read-only returned true, want false")
	}
	if selStart != 0 || selEnd != 5 {
		t.Errorf("selection after Ctrl+A = (%d,%d), want (0,5)", selStart, selEnd)
	}
}

func TestReadOnlyAcceptsCtrlArrowWordJump(t *testing.T) {
	t.Parallel()
	text := "hello world"
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{ReadOnly: true}, s)

	// Ctrl+ArrowRight jumps to end of "hello".
	if b.ApplyEvent(keyEvent("ArrowRight", core.CtrlMask)) {
		t.Error("Ctrl+ArrowRight on read-only returned true, want false")
	}
	if s.Cursor() != 5 {
		t.Errorf("cursor after Ctrl+Right = %d, want 5", s.Cursor())
	}

	// Ctrl+ArrowLeft jumps back to 0.
	if b.ApplyEvent(keyEvent("ArrowLeft", core.CtrlMask)) {
		t.Error("Ctrl+ArrowLeft on read-only returned true, want false")
	}
	if s.Cursor() != 0 {
		t.Errorf("cursor after Ctrl+Left = %d, want 0", s.Cursor())
	}

	// Text unchanged.
	if got := s.Text(); got != "hello world" {
		t.Errorf("text = %q, want %q", got, "hello world")
	}
}

func TestDisabledTakesPrecedenceOverReadOnly(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 3
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{Disabled: true, ReadOnly: true}, s)

	// Disabled takes precedence: cursor movement also blocked.
	if b.ApplyEvent(keyEvent("ArrowRight", 0)) {
		t.Error("ArrowRight on disabled+readonly returned true, want false")
	}
	if s.Cursor() != 3 {
		t.Errorf("cursor = %d, want 3 (unchanged)", s.Cursor())
	}

	// Text insertion also blocked.
	if b.ApplyEvent(runeEvent('x', 0)) {
		t.Error("text insertion on disabled+readonly returned true, want false")
	}
	if got := s.Text(); got != "hello" {
		t.Errorf("text = %q, want %q", got, "hello")
	}
}

func TestDisabledChangedNotSet(t *testing.T) {
	t.Parallel()
	text := ""
	cursor := 0
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{Disabled: true}, s)

	b.ApplyEvent(runeEvent('x', 0))
	if b.Changed() {
		t.Error("Changed() = true on disabled field, want false")
	}
}

func TestReadOnlyChangedNotSetOnMutation(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 3
	s := NewState(&text, &cursor, nil, nil)
	b := NewBinding(Props{ReadOnly: true}, s)

	// Backspace should not set changed.
	b.ApplyEvent(keyEvent("Backspace", 0))
	if b.Changed() {
		t.Error("Changed() = true after backspace on read-only, want false")
	}

	// Cursor movement should not set changed.
	b.ApplyEvent(keyEvent("ArrowRight", 0))
	if b.Changed() {
		t.Error("Changed() = true after cursor on read-only, want false")
	}
}

func TestReadOnlyAcceptsShiftArrowSelection(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 2
	selStart := 0
	selEnd := 0
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{ReadOnly: true}, s)

	// Shift+ArrowRight extends selection from cursor (2) to cursor+1 (3).
	b.ApplyEvent(keyEvent("ArrowRight", core.ShiftMask))
	if s.Cursor() != 3 {
		t.Errorf("cursor after Shift+Right = %d, want 3", s.Cursor())
	}
	if selStart != 2 || selEnd != 3 {
		t.Errorf("selection = (%d,%d), want (2,3)", selStart, selEnd)
	}

	// Text unchanged.
	if got := s.Text(); got != "hello" {
		t.Errorf("text = %q, want %q", got, "hello")
	}
}

func TestReadOnlyAcceptsShiftHomeEnd(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 3
	selStart := 0
	selEnd := 0
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{ReadOnly: true}, s)

	// Shift+End extends selection from cursor to end.
	if b.ApplyEvent(keyEvent("End", core.ShiftMask)) {
		t.Error("Shift+End on read-only returned true, want false")
	}
	if selStart != 3 || selEnd != 5 {
		t.Errorf("selection after Shift+End = (%d,%d), want (3,5)", selStart, selEnd)
	}

	// Text unchanged.
	if got := s.Text(); got != "hello" {
		t.Errorf("text = %q, want %q", got, "hello")
	}
}

// ---------------------------------------------------------------------------
// PlaceCursor / SetCursorAndSelection
// ---------------------------------------------------------------------------

func TestPlaceCursor(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 0
	selStart := 2
	selEnd := 4
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{}, s)

	b.PlaceCursor(3)

	if s.Cursor() != 3 {
		t.Errorf("cursor after PlaceCursor(3) = %d, want 3", s.Cursor())
	}
	if selStart != 3 || selEnd != 3 {
		t.Errorf("selection after PlaceCursor = (%d,%d), want (3,3)", selStart, selEnd)
	}
}

func TestPlaceCursorNilState(t *testing.T) {
	t.Parallel()
	b := &Binding{}  // State is nil
	b.PlaceCursor(5) // must not panic
}

func TestSetCursorAndSelection(t *testing.T) {
	t.Parallel()
	text := "hello world"
	cursor := 0
	selStart := 0
	selEnd := 0
	s := NewState(&text, &cursor, &selStart, &selEnd)
	b := NewBinding(Props{}, s)

	b.SetCursorAndSelection(4, 1, 3)

	if s.Cursor() != 4 {
		t.Errorf("cursor after SetCursorAndSelection = %d, want 4", s.Cursor())
	}
	if selStart != 1 || selEnd != 3 {
		t.Errorf("selection after SetCursorAndSelection = (%d,%d), want (1,3)", selStart, selEnd)
	}
}

func TestSetCursorAndSelectionNilState(t *testing.T) {
	t.Parallel()
	b := &Binding{}                  // State is nil
	b.SetCursorAndSelection(1, 0, 5) // must not panic
}

// ---------------------------------------------------------------------------
// Real binding clipboard API surface (TASK-BROWSE-CLIP)
// ---------------------------------------------------------------------------

func TestBindingHasSelectionDelegatesToState(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 0
	b := NewBinding(Props{}, NewState(&text, &cursor, nil, nil))
	if b.HasSelection() {
		t.Error("HasSelection() = true with nil sel pointers, want false")
	}

	selS, selE := 0, 0
	b2 := NewBinding(Props{}, NewState(&text, &cursor, &selS, &selE))
	if !b2.HasSelection() {
		t.Error("HasSelection() = false with non-nil sel pointers, want true")
	}
}

func TestBindingHasSelectionNilState(t *testing.T) {
	t.Parallel()
	b := &Binding{} // State is nil
	if b.HasSelection() {
		t.Error("HasSelection() = true with nil State, want false")
	}
}

func TestBindingSelectedTextDelegatesToState(t *testing.T) {
	t.Parallel()
	text := "hello world"
	cursor := 0
	selS, selE := 0, 5
	b := NewBinding(Props{}, NewState(&text, &cursor, &selS, &selE))
	if got := b.SelectedText(); got != "hello" {
		t.Errorf("SelectedText() = %q, want %q", got, "hello")
	}
}

func TestBindingSelectedTextNilState(t *testing.T) {
	t.Parallel()
	b := &Binding{} // State is nil
	if got := b.SelectedText(); got != "" {
		t.Errorf("SelectedText() = %q, want empty (nil State)", got)
	}
}

func TestBindingSetTextDelegatesToState(t *testing.T) {
	t.Parallel()
	text := "before"
	cursor := 0
	b := NewBinding(Props{}, NewState(&text, &cursor, nil, nil))
	b.SetText("after")
	if text != "after" {
		t.Errorf("text = %q, want %q", text, "after")
	}
	if b.Text() != "after" {
		t.Errorf("Text() = %q, want %q", b.Text(), "after")
	}
}

func TestBindingSetTextNilState(t *testing.T) {
	t.Parallel()
	b := &Binding{}   // State is nil
	b.SetText("test") // must not panic
}

func TestBindingSetCursorDelegatesToState(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 0
	b := NewBinding(Props{}, NewState(&text, &cursor, nil, nil))
	b.SetCursor(3)
	if cursor != 3 {
		t.Errorf("cursor = %d, want 3", cursor)
	}
	if b.Cursor() != 3 {
		t.Errorf("Cursor() = %d, want 3", b.Cursor())
	}
}

func TestBindingSetCursorNilState(t *testing.T) {
	t.Parallel()
	b := &Binding{} // State is nil
	b.SetCursor(5)  // must not panic
}

func TestBindingClearSelectionDelegatesToState(t *testing.T) {
	t.Parallel()
	text := "hello"
	cursor := 2
	selS, selE := 0, 5
	b := NewBinding(Props{}, NewState(&text, &cursor, &selS, &selE))
	b.ClearSelection()
	if selS != 2 || selE != 2 {
		t.Errorf("selection after ClearSelection = (%d,%d), want (2,2)", selS, selE)
	}
	if got := b.SelectedText(); got != "" {
		t.Errorf("SelectedText() after ClearSelection = %q, want empty", got)
	}
}

func TestBindingClearSelectionNilState(t *testing.T) {
	t.Parallel()
	b := &Binding{}    // State is nil
	b.ClearSelection() // must not panic
}
