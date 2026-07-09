package app

import (
	"testing"
)

// Behavior verification tasks
//
// - [ ] Test: merging a removed-only line copies it into the other buffer
//   - Action: mergeLineLR on a DiffRemoved line
//   - Locator: rightBuffer length + dirty signal
//   - Expect: right buffer grows by one; dirty increments; undo entry recorded
//   - Negative: a no-op direction does not mutate buffers
//   - Level: integration
//
// - [ ] Test: merging an added-only line copies it into the other buffer
//   - Action: mergeLineRL on a DiffAdded line
//   - Locator: leftBuffer length + dirty signal
//   - Expect: left buffer grows by one; dirty increments
//   - Level: integration
//
// - [ ] Test: merge is a no-op without real buffers
//   - Action: mergeLine on an app with nil buffers
//   - Locator: undo stack depth
//   - Expect: no state change (no undo entry pushed)
//   - Level: unit

func TestMergeRemovedLineCopiesToRightBuffer(t *testing.T) {
	m := newTestAppWithResult(t, &DiffResult{Lines: []DiffLine{
		{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1, LeftText: "a\n", RightText: "a\n"},
		{Op: DiffRemoved, LeftLineNo: 2, RightLineNo: 0, LeftText: "b\n"},
	}})
	m.leftBuffer = []string{"a\n", "b\n"}
	m.rightBuffer = []string{"a\n"}

	dirtyBefore := m.Dirty().Get()
	m.mergeLineLR(1)

	if len(m.rightBuffer) != 2 {
		t.Fatalf("rightBuffer len = %d, want 2", len(m.rightBuffer))
	}
	if m.Dirty().Get() <= dirtyBefore {
		t.Fatal("expected dirty signal to increment after merge")
	}
	if m.UndoDepth() != 1 {
		t.Fatalf("undo depth = %d, want 1", m.UndoDepth())
	}
}

func TestMergeAddedLineCopiesToLeftBuffer(t *testing.T) {
	m := newTestAppWithResult(t, &DiffResult{Lines: []DiffLine{
		{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1, LeftText: "a\n", RightText: "a\n"},
		{Op: DiffAdded, LeftLineNo: 0, RightLineNo: 2, RightText: "b\n"},
	}})
	m.leftBuffer = []string{"a\n"}
	m.rightBuffer = []string{"a\n", "b\n"}

	m.mergeLineRL(1)

	if len(m.leftBuffer) != 2 {
		t.Fatalf("leftBuffer len = %d, want 2", len(m.leftBuffer))
	}
	if m.UndoDepth() != 1 {
		t.Fatalf("undo depth = %d, want 1", m.UndoDepth())
	}
}

func TestMergeNoOpWithNilBuffers(t *testing.T) {
	m := newTestAppWithResult(t, &DiffResult{Lines: []DiffLine{
		{Op: DiffRemoved, LeftLineNo: 1, LeftText: "b\n"},
	}})
	m.mergeLineLR(0) // leftBuffer/rightBuffer are nil → no-op.
	if m.UndoDepth() != 0 {
		t.Fatalf("undo depth = %d, want 0 (nil buffers should not push)", m.UndoDepth())
	}
}

func TestMergeLineBoundsChecked(t *testing.T) {
	m := newTestAppWithResult(t, &DiffResult{Lines: []DiffLine{
		{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1},
	}})
	m.leftBuffer = []string{"a"}
	m.rightBuffer = []string{"a"}
	// Out-of-range indices are ignored without panicking or pushing undo.
	m.mergeLineLR(-1)
	m.mergeLineLR(99)
	if m.UndoDepth() != 0 {
		t.Fatalf("undo depth = %d, want 0 for out-of-range merge", m.UndoDepth())
	}
}

func TestInsertPositionHelpers(t *testing.T) {
	ctx := func(ln, rn int) DiffLine { return DiffLine{Op: DiffContext, LeftLineNo: ln, RightLineNo: rn} }

	// Removed: position derived from the context line above's RightLineNo.
	lines := []DiffLine{ctx(1, 1), {Op: DiffRemoved}}
	if pos := insertPositionForRemoved(lines, 1); pos != 1 {
		t.Errorf("insertPositionForRemoved = %d, want 1", pos)
	}
	// No usable context above → 0.
	if pos := insertPositionForRemoved([]DiffLine{{Op: DiffRemoved}}, 0); pos != 0 {
		t.Errorf("insertPositionForRemoved(no ctx) = %d, want 0", pos)
	}
	// Context with RightLineNo == 0 is skipped.
	if pos := insertPositionForRemoved([]DiffLine{ctx(1, 0), {Op: DiffRemoved}}, 1); pos != 0 {
		t.Errorf("insertPositionForRemoved(zero rn) = %d, want 0", pos)
	}

	// Added: position derived from the context line above's LeftLineNo.
	added := []DiffLine{ctx(1, 1), {Op: DiffAdded}}
	if pos := insertPositionForAdded(added, 1); pos != 1 {
		t.Errorf("insertPositionForAdded = %d, want 1", pos)
	}
	if pos := insertPositionForAdded([]DiffLine{{Op: DiffAdded}}, 0); pos != 0 {
		t.Errorf("insertPositionForAdded(no ctx) = %d, want 0", pos)
	}
}

func TestNeedsNewlineForMerge(t *testing.T) {
	cases := []struct {
		name string
		dst  []string
		pos  int
		want bool
	}{
		{"adjacent_above_newline", []string{"a\n", "b"}, 1, true},
		{"target_newline", []string{"a\n", ""}, 0, true},
		{"no_newlines", []string{"a", "b"}, 1, false},
		{"append_end_no_newline", []string{"a", "b"}, 2, false},
	}
	for _, c := range cases {
		if got := needsNewlineForMerge(c.dst, c.pos); got != c.want {
			t.Errorf("%s: needsNewlineForMerge = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestPreserveNewline(t *testing.T) {
	if got := preserveNewline("x", "orig\n"); got != "x\n" {
		t.Errorf("preserveNewline(x, orig\\n) = %q, want x\\n", got)
	}
	if got := preserveNewline("x\n", "orig\n"); got != "x\n" {
		t.Errorf("preserveNewline(x\\n, orig\\n) = %q, want x\\n", got)
	}
	if got := preserveNewline("x", ""); got != "x" {
		t.Errorf("preserveNewline(x, empty) = %q, want x", got)
	}
	if got := preserveNewline("x", "orig"); got != "x" {
		t.Errorf("preserveNewline(x, orig) = %q, want x", got)
	}
}

func TestCopyStringSliceNil(t *testing.T) {
	if got := copyStringSlice(nil); got != nil {
		t.Errorf("copyStringSlice(nil) = %v, want nil", got)
	}
	src := []string{"a", "b"}
	cpy := copyStringSlice(src)
	if &cpy[0] == &src[0] {
		t.Error("copyStringSlice should return a new backing array")
	}
}

// rowAppearance / gutterMarks must classify header lines without panic.
func TestRowAppearanceAndGutterMarksHeaderBranch(t *testing.T) {
	if _, _, marker := rowAppearance(DiffHeader, paneLeft); marker != "" {
		t.Errorf("header marker = %q, want empty", marker)
	}
	left, right, _, _ := gutterMarks(DiffHeader)
	if !left || !right {
		t.Errorf("gutterMarks(DiffHeader) = left=%v right=%v, want both true", left, right)
	}
}
