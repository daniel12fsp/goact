package app

import (
	"testing"
)

// Behavior verification tasks
//
// - [ ] Test: parseInt rejects empty and non-numeric input
//   - Action: parseInt("") and parseInt("abc")
//   - Locator: returned error
//   - Expect: non-nil errors; valid digits parse correctly
//   - Level: unit
//
// - [ ] Test: parseHunkHeader handles well-formed and malformed headers
//   - Action: parse hunk headers with valid ranges, missing ranges, garbage
//   - Locator: returned left/right line offsets
//   - Expect: valid headers decrement to 0-based offsets; malformed → (0,0)
//   - Level: unit
//
// - [ ] Test: ParseUnifiedDiff returns nil for empty input
//   - Action: ParseUnifiedDiff("")
//   - Locator: returned slice
//   - Expect: nil
//   - Level: unit

func TestParseIntEdges(t *testing.T) {
	if _, err := parseInt(""); err == nil {
		t.Error("parseInt(\"\") should error")
	}
	if _, err := parseInt("12a"); err == nil {
		t.Error("parseInt(\"12a\") should error")
	}
	if n, err := parseInt("42"); err != nil || n != 42 {
		t.Errorf("parseInt(\"42\") = %d, err=%v, want 42", n, err)
	}
}

func TestParseHunkHeaderShapes(t *testing.T) {
	cases := []struct {
		name      string
		line      string
		wantLeft  int
		wantRight int
	}{
		{"standard", "@@ -1,5 +1,5 @@", 0, 0},
		{"single_ranges", "@@ -5 +7 @@", 4, 6},
		{"garbage_no_at", "garbage", 0, 0},
		{"empty_inner", "@@ @@", 0, 0},
	}
	for _, c := range cases {
		left, right := parseHunkHeader(c.line)
		if left != c.wantLeft || right != c.wantRight {
			t.Errorf("%s: parseHunkHeader(%q) = (%d,%d), want (%d,%d)",
				c.name, c.line, left, right, c.wantLeft, c.wantRight)
		}
	}
}

func TestParseUnifiedDiffEmpty(t *testing.T) {
	if lines := ParseUnifiedDiff(""); lines != nil {
		t.Errorf("ParseUnifiedDiff(\"\") = %v, want nil", lines)
	}
}

func TestDiffBufferStatusChanged(t *testing.T) {
	engine := NewDiffEngine()
	result, err := engine.DiffBuffers([]string{"x\n", "y\n"}, []string{"x\n", "z\n"})
	if err != nil {
		t.Fatalf("DiffBuffers: %v", err)
	}
	if result.Status != DiffStatusChanged {
		t.Errorf("Status = %d, want DiffStatusChanged", result.Status)
	}
	hasModified := false
	for _, l := range result.Lines {
		if l.Op == DiffModified {
			hasModified = true
		}
	}
	if !hasModified {
		t.Error("expected a DiffModified line for an edited line")
	}
}
