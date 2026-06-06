package app

import (
	"testing"

	"toolkit/core"
	"toolkit/flex"
)

func TestMeldCreation(t *testing.T) {
	m := NewMeld("/", 600)
	if m == nil {
		t.Fatal("expected Meld screen")
	}
	if m.View().Get() != MeldViewPicker {
		t.Fatal("expected picker view initially")
	}
	if m.LeftPath().Get() != "" {
		t.Fatal("expected empty left path")
	}
	if m.RightPath().Get() != "" {
		t.Fatal("expected empty right path")
	}
	if m.LeftPicker() == nil {
		t.Fatal("expected left picker")
	}
	if m.RightPicker() == nil {
		t.Fatal("expected right picker")
	}
}

func TestMeldViewSwitching(t *testing.T) {
	m := NewMeld("/", 600)

	// Initially picker.
	if m.View().Get() != MeldViewPicker {
		t.Fatal("expected picker view")
	}

	// Switch to diff.
	m.View().Set(MeldViewDiff)
	if m.View().Get() != MeldViewDiff {
		t.Fatal("expected diff view")
	}

	// Switch back to picker.
	m.View().Set(MeldViewPicker)
	if m.View().Get() != MeldViewPicker {
		t.Fatal("expected picker view")
	}
}

func TestMeldRenderPicker(t *testing.T) {
	m := NewMeld("/", 600)
	vp := flex.Rect{Width: 960, Height: 600}

	node := m.Render(vp)
	if node == nil {
		t.Fatal("expected node from render")
	}
	// Should be a Col with status bar + picker row.
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children (statusBar, pickerRow), got %d", len(node.Children))
	}
}

func TestMeldFileSelection(t *testing.T) {
	m := NewMeld("/", 600)

	// Set left file.
	m.LeftPath().Set("/tmp/left.txt")
	if m.LeftPath().Get() != "/tmp/left.txt" {
		t.Fatal("expected left path set")
	}

	// Set right file.
	m.RightPath().Set("/tmp/right.txt")
	if m.RightPath().Get() != "/tmp/right.txt" {
		t.Fatal("expected right path set")
	}
}

func TestMeldHandlePickerKeys(t *testing.T) {
	m := NewMeld("/", 600)

	// Send ArrowDown to left picker (framework dispatches to focused picker).
	evt := core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowDown"},
	}
	m.LeftPicker().HandleEvent(evt)
	// Just verify no panic.
	_ = m
}

func TestMeldTabSwitchesFocus(t *testing.T) {
	m := NewMeld("/", 600)

	// Tab focus is managed by the framework's pipeline Tab navigation.
	// The pane containers are focusable with TabIndex 0 (left) and 1 (right).
	// We verify that both pane containers are set up correctly.

	// Both panes start with their pickers.
	if m.LeftPicker() == nil || m.RightPicker() == nil {
		t.Fatal("both pickers should exist")
	}

	// Render to create pane containers.
	node := m.Render(flex.Rect{Width: 960, Height: 600})
	if node == nil {
		t.Fatal("expected render output")
	}

	// Framework Tab cycling is tested via integration —
	// here we just verify the pickers are independently accessible.
	if m.LeftPicker().NodeIdentity() == m.RightPicker().NodeIdentity() {
		t.Fatal("left and right pickers should have different identities")
	}
}

func TestMeldHandleDiffKeys(t *testing.T) {
	m := NewMeld("/", 600)
	m.View().Set(MeldViewDiff)

	evt := core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Escape"},
	}
	m.HandleEvent(evt)
	if m.View().Get() != MeldViewPicker {
		t.Fatal("expected back to picker after Escape")
	}
}

func TestMeldDefaultSize(t *testing.T) {
	m := NewMeld("/", 600)
	w, h := m.DefaultSize()
	if w != "960px" {
		t.Fatalf("expected width 960px, got %s", w)
	}
	if h != "640px" {
		t.Fatalf("expected height 640px, got %s", h)
	}
}

func TestMeldEscClearsSelections(t *testing.T) {
	m := NewMeld("/", 600)
	m.LeftPath().Set("/tmp/a.txt")
	m.RightPath().Set("/tmp/b.txt")

	m.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Escape"},
	})

	if m.LeftPath().Get() != "" {
		t.Fatal("expected left path cleared after Escape")
	}
	if m.RightPath().Get() != "" {
		t.Fatal("expected right path cleared after Escape")
	}
}

func TestMeldConfirmDialogShowsWhenBothSet(t *testing.T) {
	m := NewMeld("/", 600)
	m.LeftPath().Set("/tmp/a.txt")
	m.RightPath().Set("/tmp/b.txt")

	// Enter via Meld when both paths set shows confirm dialog.
	m.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Enter"},
	})

	if !m.confirmVisible.Get() {
		t.Fatal("expected confirm dialog to be visible")
	}
}
