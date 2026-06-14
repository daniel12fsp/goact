package components

import (
	"testing"
)

func TestSelectionModelSingleClick(t *testing.T) {
	var changes int
	sm := NewSelectionModel(false, func() { changes++ })

	if sm.OnClick("a", false, false) != true {
		t.Fatal("expected selection change")
	}
	if sm.Selected()[0] != "a" {
		t.Fatalf("expected [a], got %v", sm.Selected())
	}
	if changes != 1 {
		t.Fatalf("expected 1 change, got %d", changes)
	}

	// Click same item - no change.
	if sm.OnClick("a", false, false) != false {
		t.Fatal("expected no selection change")
	}
	if changes != 1 {
		t.Fatal("changes should not increment")
	}

	// Click different item.
	if sm.OnClick("b", false, false) != true {
		t.Fatal("expected selection change")
	}
	if sm.Selected()[0] != "b" {
		t.Fatalf("expected [b], got %v", sm.Selected())
	}
	if changes != 2 {
		t.Fatalf("expected 2 changes, got %d", changes)
	}
}

func TestSelectionModelMultiCtrlClick(t *testing.T) {
	sm := NewSelectionModel(true, nil)

	sm.OnClick("a", false, false)
	sm.OnClick("b", true, false) // Ctrl+click to add

	s := sm.Selected()
	if len(s) != 2 {
		t.Fatalf("expected 2 selected, got %v", s)
	}

	// Ctrl+click to remove.
	sm.OnClick("a", true, false)
	s = sm.Selected()
	if len(s) != 1 || s[0] != "b" {
		t.Fatalf("expected [b], got %v", s)
	}
}

func TestSelectionModelClear(t *testing.T) {
	var changes int
	sm := NewSelectionModel(true, func() { changes++ })
	sm.Set([]string{"a", "b"})
	if changes != 1 {
		t.Fatalf("expected 1 change, got %d", changes)
	}
	sm.Clear()
	if len(sm.Selected()) != 0 {
		t.Fatal("expected empty after clear")
	}
	if changes != 2 {
		t.Fatalf("expected 2 changes, got %d", changes)
	}
}
