package components

import "testing"

func TestScrollModelClampsOffset(t *testing.T) {
	m := NewScrollModel(20, 5, 99, 3)
	if m.Offset != 15 {
		t.Fatalf("offset = %d, want max 15", m.Offset)
	}
	if events := m.SetOffset(-3); len(events) != 1 || events[0].Offset != 0 {
		t.Fatalf("events after negative set = %#v, want offset 0", events)
	}
}

func TestScrollModelLineAndPageMovement(t *testing.T) {
	m := NewScrollModel(20, 5, 0, 3)
	if events := m.ScrollLines(1); len(events) != 1 || events[0].Offset != 3 {
		t.Fatalf("line events = %#v, want offset 3", events)
	}
	if events := m.Page(1); len(events) != 1 || events[0].Offset != 8 {
		t.Fatalf("page events = %#v, want offset 8", events)
	}
}

func TestScrollModelNoEventWhenOffsetUnchanged(t *testing.T) {
	m := NewScrollModel(3, 5, 0, 3)
	if events := m.ScrollLines(1); len(events) != 0 {
		t.Fatalf("events = %#v, want none when content fits", events)
	}
}
