package input

import (
	"testing"

	"toolkit/core"
)

func TestScrollOffsetStateAndEnsureCursorVisible(t *testing.T) {
	text := "abcdef"
	cursor := 6
	scroll := 0
	state := NewStateWithScrollOffset(&text, &cursor, nil, nil, &scroll)
	binding := NewBinding(Props{}, state)

	binding.EnsureCursorVisible(16, []int{8, 8, 8, 8, 8, 8})
	if got := binding.ScrollOffset(); got != 33 {
		t.Fatalf("ScrollOffset() = %d, want 33", got)
	}

	cursor = 0
	binding.EnsureCursorVisible(16, []int{8, 8, 8, 8, 8, 8})
	if got := binding.ScrollOffset(); got != 0 {
		t.Fatalf("ScrollOffset() after Home = %d, want 0", got)
	}
}

func TestScrollToCaretIncludesOnePixelCaretAtEnd(t *testing.T) {
	if got := ScrollToCaret(16, 16, 0, 16, 4); got != 1 {
		t.Fatalf("ScrollToCaret exact-fit end = %d, want 1", got)
	}
	if got := ScrollToCaret(48, 16, 0, 48, 4); got != 33 {
		t.Fatalf("ScrollToCaret clamped end = %d, want 33", got)
	}
}

func TestBindingSetTextMovesCursorToEndAndSignals(t *testing.T) {
	text := "old"
	cursor := 0
	state := NewState(&text, &cursor, nil, nil)
	binding := NewBinding(Props{}, state)

	var changedOld, changedNew string
	var movedOld, movedNew int
	binding.OnTextChanged(func(oldText, newText string) { changedOld, changedNew = oldText, newText })
	binding.OnCursorMoved(func(oldPos, newPos int) { movedOld, movedNew = oldPos, newPos })

	binding.SetText("programmatic")
	if text != "programmatic" {
		t.Fatalf("text = %q, want programmatic", text)
	}
	if cursor != len([]rune("programmatic")) {
		t.Fatalf("cursor = %d, want end", cursor)
	}
	if changedOld != "old" || changedNew != "programmatic" {
		t.Fatalf("textChanged = (%q,%q), want (old,programmatic)", changedOld, changedNew)
	}
	if movedOld != 0 || movedNew != len([]rune("programmatic")) {
		t.Fatalf("cursorMoved = (%d,%d), want (0,end)", movedOld, movedNew)
	}
}

func TestMaxLengthEmitsInputRejected(t *testing.T) {
	text := "abc"
	cursor := 3
	binding := NewBinding(Props{MaxLength: 3}, NewState(&text, &cursor, nil, nil))

	var got Rejection
	binding.OnInputRejected(func(r Rejection) { got = r })
	if binding.ApplyEvent(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Rune: 'd'}}) {
		t.Fatal("ApplyEvent past max returned true, want false")
	}
	if got.Reason != RejectionMaxLength || got.Attempted != "d" || got.MaxLength != 3 {
		t.Fatalf("inputRejected = %+v, want maxLength/d/3", got)
	}
	if text != "abc" {
		t.Fatalf("text = %q, want abc", text)
	}
}
