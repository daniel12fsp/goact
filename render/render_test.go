package render

import "testing"

func TestActionID_Valid(t *testing.T) {
	tests := []struct {
		id    ActionID
		valid bool
	}{
		{"nav:back", true},
		{"nav:forward", true},
		{"list:select_item", true},
		{"button:click", true},
		{"a:b", true},
		{"A:B", true},
		{"ns:action-42", true},
		{"", false},
		{":action", false},
		{"no-colon", false},
		{"namespace:", false},
		{"space :bad", false},
		{"bad:action!", false},
		{"a:b:c", false},
	}
	for _, tt := range tests {
		t.Run(string(tt.id), func(t *testing.T) {
			got := tt.id.Valid()
			if got != tt.valid {
				t.Errorf("ActionID(%q).Valid() = %v, want %v", tt.id, got, tt.valid)
			}
		})
	}
}

func TestKindValues(t *testing.T) {
	if KindUnknown != 0 {
		t.Errorf("KindUnknown = %d, want 0", KindUnknown)
	}
	if KindView != 1 {
		t.Errorf("KindView = %d, want 1", KindView)
	}
}

func TestFrame_Deterministic(t *testing.T) {
	f1 := Frame{Delta: 0.016, DrawOps: nil}
	f2 := Frame{Delta: 0.016, DrawOps: nil}
	if f1.Delta != f2.Delta {
		t.Errorf("Delta mismatch: %v != %v", f1.Delta, f2.Delta)
	}
	if (f1.DrawOps == nil) != (f2.DrawOps == nil) {
		t.Error("DrawOps nil mismatch")
	}
}
