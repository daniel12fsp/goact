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
	// Should be a Col with status bar + tree view.
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children (statusBar, tree), got %d", len(node.Children))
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

	// Send ArrowDown key event.
	evt := core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowDown"},
	}
	m.HandleEvent(evt)
	// Just verify no panic — scroll is low-stakes in tests.
	_ = m
}

func TestMeldHandleDiffKeys(t *testing.T) {
	m := NewMeld("/", 600)
	m.View().Set(MeldViewDiff)

	// Send Escape to go back to picker.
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
