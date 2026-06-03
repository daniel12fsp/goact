package component

import (
	"errors"
	"testing"
	"time"
)

type testProps struct {
	Title string
	Value int
	Nested
}

type Nested struct {
	Items []string
	Meta  map[string]int
}

func TestPropsBoxFingerprintInitial(t *testing.T) {
	t.Parallel()
	p := testProps{Title: "hello", Value: 42}
	box := NewPropsBox(p)
	got := box.Get()
	if got.Title != p.Title || got.Value != p.Value {
		t.Errorf("expected Get() to return initial props, got %+v", got)
	}
	if box.Fingerprint() == 0 {
		t.Error("expected non-zero initial fingerprint")
	}
}

func TestPropsFingerprintMismatchErrors(t *testing.T) {
	t.Parallel()
	box := NewPropsBox(testProps{Title: "a", Value: 1})

	// Same props — no mismatch
	if err := box.VerifyFingerprint(box.Fingerprint()); err != nil {
		t.Errorf("expected no error for matching fingerprint, got %v", err)
	}

	// Wrong expected fingerprint
	if err := box.VerifyFingerprint(0); err == nil {
		t.Fatal("expected ErrMismatch for wrong fingerprint")
	} else {
		var e ErrMismatch
		if !errors.As(err, &e) {
			t.Fatalf("expected ErrMismatch type, got %T: %v", err, err)
		} else if e.Expected != 0 {
			t.Errorf("expected Expected=0, got %d", e.Expected)
		} else if e.Actual != box.Fingerprint() {
			t.Errorf("expected Actual=%d, got %d", box.Fingerprint(), e.Actual)
		}
	}
}

func TestPropsBoxChanged(t *testing.T) {
	t.Parallel()
	box := NewPropsBox(testProps{Title: "same", Value: 1})

	if box.Changed(testProps{Title: "same", Value: 1}) {
		t.Error("expected Changed() == false for identical props")
	}
	if !box.Changed(testProps{Title: "different", Value: 1}) {
		t.Error("expected Changed() == true when Title differs")
	}
	if !box.Changed(testProps{Title: "same", Value: 99}) {
		t.Error("expected Changed() == true when Value differs")
	}
}

func TestPropsBoxDeepCopy(t *testing.T) {
	t.Parallel()
	original := testProps{
		Title: "original",
		Value: 10,
		Nested: Nested{
			Items: []string{"a", "b"},
			Meta:  map[string]int{"x": 1},
		},
	}
	box := NewPropsBox(original)
	copied := box.DeepCopy()

	// Check values match
	if copied.Title != original.Title {
		t.Errorf("Title: got %q, want %q", copied.Title, original.Title)
	}
	if copied.Value != original.Value {
		t.Errorf("Value: got %d, want %d", copied.Value, original.Value)
	}
	if len(copied.Items) != len(original.Items) {
		t.Errorf("Items length: got %d, want %d", len(copied.Items), len(original.Items))
	}

	// Mutate original to verify deep independence
	original.Title = "modified"
	original.Value = 99
	original.Items[0] = "modified"
	original.Meta["x"] = 999

	if copied.Title == "modified" {
		t.Error("DeepCopy: Title should be independent after mutation")
	}
	if copied.Value == 99 {
		t.Error("DeepCopy: Value should be independent after mutation")
	}
	if copied.Items[0] == "modified" {
		t.Error("DeepCopy: Items should be independent after mutation")
	}
	if copied.Meta["x"] == 999 {
		t.Error("DeepCopy: Map should be independent after mutation")
	}
}

func TestPropsBoxSetUpdatesFingerprint(t *testing.T) {
	t.Parallel()
	box := NewPropsBox(testProps{Title: "before", Value: 0})
	before := box.Fingerprint()

	box.Set(testProps{Title: "after", Value: 1})
	after := box.Fingerprint()

	if before == after {
		t.Error("expected fingerprint to change after Set with different props")
	}
	if got := box.Get(); got.Title != "after" || got.Value != 1 {
		t.Errorf("Get() after Set: got %+v, want {Title:after Value:1}", got)
	}
}

func TestPropsBoxBudget(t *testing.T) {
	t.Parallel()
	box := NewPropsBox(testProps{})
	if box.Budget() != 0 {
		t.Errorf("expected initial Budget=0, got %v", box.Budget())
	}
	d := 5 * time.Millisecond
	box.SetBudget(d)
	if box.Budget() != d {
		t.Errorf("expected Budget=%v, got %v", d, box.Budget())
	}
}
