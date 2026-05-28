package core

import (
	"testing"
	"time"
)

func TestRuntimeSnapshotSnapshotCopy(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	original := NewSnapshotBuilder(now).
		WithFocus(mockTarget{}).
		WithSignals(SignalSnapshot{Name: "count", Value: "42"}).
		WithInputs(InputSnapshot{Text: "hello", Cursor: 5}).
		WithTexts([]string{"line1", "line2"}).
		WithDrawOps([]string{"View", "Text"}).
		Build()

	cp := original.Snapshot()

	// Copy should be equal via SnapshotEqual.
	if !SnapshotEqual(original, cp) {
		t.Error("SnapshotEqual(original, copy) should be true")
	}

	// Mutating the copy's exported slices should not affect the original.
	cp.DrawOps.Ops[0] = "Changed"
	if original.DrawOps.Ops[0] != "View" {
		t.Error("mutating copy DrawOps should not affect original")
	}
}

func TestRuntimeSnapshotSnapshotZeroValue(t *testing.T) {
	t.Parallel()
	var rs RuntimeSnapshot
	cp := rs.Snapshot()
	if !SnapshotEqual(rs, cp) {
		t.Error("snapshot of zero-value RuntimeSnapshot should equal itself")
	}
}

func TestRuntimeSnapshotComponentsFromSignals(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rs := NewSnapshotBuilder(now).
		WithSignals(
			SignalSnapshot{Name: "counter", Value: "10"},
			SignalSnapshot{Name: "toggle", Value: "true"},
		).
		Build()

	comps := rs.Components()
	if len(comps) != 2 {
		t.Fatalf("expected 2 component snapshots, got %d", len(comps))
	}
	if comps[0].Name != "counter" {
		t.Errorf("comps[0].Name: want %q, got %q", "counter", comps[0].Name)
	}
	if comps[0].Kind != "Signal" {
		t.Errorf("comps[0].Kind: want %q, got %q", "Signal", comps[0].Kind)
	}
	if len(comps[0].Signals) != 1 || comps[0].Signals[0].Value != "10" {
		t.Errorf("comps[0].Signals: want [counter=10], got %v", comps[0].Signals)
	}
	if comps[1].Name != "toggle" {
		t.Errorf("comps[1].Name: want %q, got %q", "toggle", comps[1].Name)
	}
}

func TestRuntimeSnapshotComponentsFromInputs(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rs := NewSnapshotBuilder(now).
		WithInputs(InputSnapshot{Text: "email", Cursor: 3}).
		Build()

	comps := rs.Components()
	var found bool
	for _, c := range comps {
		if c.Kind == "Input" && c.Input != nil && c.Input.Text == "email" {
			found = true
			if c.Input.Cursor != 3 {
				t.Errorf("Input.Cursor: want 3, got %d", c.Input.Cursor)
			}
		}
	}
	if !found {
		t.Error("expected to find Input component with text 'email'")
	}
}

func TestRuntimeSnapshotComponentsFromFocus(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rs := NewSnapshotBuilder(now).
		WithFocus(mockTarget{}).
		Build()

	comps := rs.Components()
	var found bool
	for _, c := range comps {
		if c.Kind == "Focus" && c.Name == "focus" && c.Focused {
			found = true
		}
	}
	if !found {
		t.Error("expected Focus component snapshot when focused is non-nil")
	}
}

func TestRuntimeSnapshotComponentsNilFocus(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rs := NewSnapshotBuilder(now).
		WithFocus(nil).
		Build()

	comps := rs.Components()
	for _, c := range comps {
		if c.Kind == "Focus" {
			t.Error("expected no Focus component when focused is nil")
		}
	}
}

func TestRuntimeSnapshotComponentByName(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rs := NewSnapshotBuilder(now).
		WithSignals(
			SignalSnapshot{Name: "alpha", Value: "1"},
			SignalSnapshot{Name: "beta", Value: "2"},
		).
		Build()

	c, ok := rs.ComponentByName("alpha")
	if !ok {
		t.Fatal("ComponentByName(\"alpha\") should be found")
	}
	if c.Name != "alpha" || len(c.Signals) != 1 || c.Signals[0].Value != "1" {
		t.Errorf("unexpected component: %+v", c)
	}

	_, ok = rs.ComponentByName("nonexistent")
	if ok {
		t.Error("ComponentByName(\"nonexistent\") should not be found")
	}
}

func TestComponentSnapshotSnapshot(t *testing.T) {
	t.Parallel()
	in := &InputSnapshot{Text: "test", Cursor: 2}
	original := ComponentSnapshot{
		Name:    "input1",
		Kind:    "Input",
		Focused: true,
		Input:   in,
		Signals: []SignalSnapshot{{Name: "val", Value: "x"}},
		Text:    "hello",
	}

	cp := original.Snapshot()

	// Fields should match.
	if cp.Name != original.Name {
		t.Errorf("Name: want %q, got %q", original.Name, cp.Name)
	}
	if cp.Kind != original.Kind {
		t.Errorf("Kind: want %q, got %q", original.Kind, cp.Kind)
	}
	if cp.Focused != original.Focused {
		t.Errorf("Focused: want %v, got %v", original.Focused, cp.Focused)
	}
	if cp.Text != original.Text {
		t.Errorf("Text: want %q, got %q", original.Text, cp.Text)
	}

	// Input pointer should be a copy.
	if cp.Input == in {
		t.Error("Input pointer should not be the same as original")
	}
	if cp.Input.Text != "test" || cp.Input.Cursor != 2 {
		t.Errorf("Input copy: want {text cursor}, got %+v", cp.Input)
	}

	// Signals slice should be a copy.
	if len(cp.Signals) != 1 || cp.Signals[0].Value != "x" {
		t.Errorf("Signals copy mismatch: %+v", cp.Signals)
	}

	// Mutating copy should not affect original.
	cp.Signals[0].Value = "y"
	if original.Signals[0].Value != "x" {
		t.Error("mutating copy Signals should not affect original")
	}

	cp.Input.Cursor = 99
	if original.Input.Cursor != 2 {
		t.Error("mutating copy Input should not affect original")
	}
}

func TestComponentSnapshotEqual(t *testing.T) {
	t.Parallel()
	in := &InputSnapshot{Text: "a", Cursor: 1}
	a := ComponentSnapshot{
		Name:    "comp",
		Kind:    "Input",
		Focused: true,
		Input:   in,
		Signals: []SignalSnapshot{{Name: "x", Value: "1"}},
		Text:    "text",
	}
	b := ComponentSnapshot{
		Name:    "comp",
		Kind:    "Input",
		Focused: true,
		Input:   &InputSnapshot{Text: "a", Cursor: 1},
		Signals: []SignalSnapshot{{Name: "x", Value: "1"}},
		Text:    "text",
	}

	if !ComponentSnapshotEqual(a, b) {
		t.Error("expected equal component snapshots")
	}

	// Different name.
	c := a
	c.Name = "other"
	if ComponentSnapshotEqual(a, c) {
		t.Error("different name should make snapshots unequal")
	}

	// Different kind.
	c = a
	c.Kind = "Button"
	if ComponentSnapshotEqual(a, c) {
		t.Error("different kind should make snapshots unequal")
	}

	// Different focused.
	c = a
	c.Focused = false
	if ComponentSnapshotEqual(a, c) {
		t.Error("different focused should make snapshots unequal")
	}

	// Different text.
	c = a
	c.Text = "other"
	if ComponentSnapshotEqual(a, c) {
		t.Error("different text should make snapshots unequal")
	}
}

func TestComponentSnapshotEqualInputPointer(t *testing.T) {
	t.Parallel()
	// Both nil Input.
	a := ComponentSnapshot{Name: "x", Kind: "Signal"}
	b := ComponentSnapshot{Name: "x", Kind: "Signal"}
	if !ComponentSnapshotEqual(a, b) {
		t.Error("expected equal when both Input are nil")
	}

	// One nil, one not.
	c := ComponentSnapshot{Name: "x", Kind: "Input", Input: &InputSnapshot{Text: "t"}}
	if ComponentSnapshotEqual(a, c) {
		t.Error("expected unequal when one Input is nil")
	}
	if ComponentSnapshotEqual(c, a) {
		t.Error("expected unequal when one Input is nil")
	}
}

func TestComponentSnapshotEqualSignalSlices(t *testing.T) {
	t.Parallel()
	a := ComponentSnapshot{
		Name:    "c",
		Signals: []SignalSnapshot{{Name: "a", Value: "1"}, {Name: "b", Value: "2"}},
	}
	b := ComponentSnapshot{
		Name:    "c",
		Signals: []SignalSnapshot{{Name: "a", Value: "1"}, {Name: "b", Value: "2"}},
	}
	if !ComponentSnapshotEqual(a, b) {
		t.Error("expected equal when signal slices are identical")
	}

	// Different length.
	c := a
	c.Signals = append(c.Signals, SignalSnapshot{Name: "c", Value: "3"})
	if ComponentSnapshotEqual(a, c) {
		t.Error("expected unequal when signal slice lengths differ")
	}
}

func TestRuntimeSnapshotComponentsEmpty(t *testing.T) {
	t.Parallel()
	var rs RuntimeSnapshot
	comps := rs.Components()
	if len(comps) != 0 {
		t.Errorf("expected empty Components for zero RuntimeSnapshot, got %d", len(comps))
	}
}

func TestRuntimeSnapshotComponentByNameNotFoundReturnsFalse(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rs := NewSnapshotBuilder(now).
		WithSignals(SignalSnapshot{Name: "count", Value: "1"}).
		Build()

	_, ok := rs.ComponentByName("missing")
	if ok {
		t.Error("expected ComponentByName to return false for missing name")
	}
}
