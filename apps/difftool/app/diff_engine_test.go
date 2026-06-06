package app

import (
	"path/filepath"
	"testing"
)

func testdataPath(name string) string {
	return filepath.Join("testdata", name)
}

func TestDiffEngineValidDiff(t *testing.T) {
	engine := NewDiffEngine()
	result, err := engine.Diff(testdataPath("file_a.txt"), testdataPath("file_b.txt"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == nil {
		t.Fatal("expected result, got nil")
	}

	// Should have at least one modified, removed, or added line.
	hasDiff := false
	for _, line := range result.Lines {
		if line.Op == DiffRemoved || line.Op == DiffAdded || line.Op == DiffModified {
			hasDiff = true
		}
	}
	if !hasDiff {
		t.Error("expected at least one diff line (removed, added, or modified)")
	}
}

func TestDiffEngineIdenticalFiles(t *testing.T) {
	engine := NewDiffEngine()
	result, err := engine.Diff(testdataPath("identical.txt"), testdataPath("identical.txt"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != DiffStatusIdentical {
		t.Fatalf("expected Status=DiffStatusIdentical, got %d", result.Status)
	}
	// identical.txt is "same content\n" — difflib.SplitLines may produce >1 line.
	if len(result.Lines) < 1 {
		t.Fatalf("expected at least 1 context line for identical content, got %d", len(result.Lines))
	}
	for i, l := range result.Lines {
		if l.Op != DiffContext {
			t.Errorf("line %d: expected DiffContext, got %d", i, l.Op)
		}
		if l.LeftText != l.RightText {
			t.Errorf("line %d: LeftText != RightText (%q vs %q)", i, l.LeftText, l.RightText)
		}
	}
}

func TestDiffEngineMissingFile(t *testing.T) {
	engine := NewDiffEngine()
	_, err := engine.Diff(testdataPath("nonexistent.txt"), testdataPath("file_a.txt"))
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestDiffEngineIdenticalEmptyFiles(t *testing.T) {
	engine := NewDiffEngine()
	result, err := engine.Diff(testdataPath("empty.txt"), testdataPath("empty.txt"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != DiffStatusIdentical {
		t.Fatalf("expected Status=DiffStatusIdentical, got %d", result.Status)
	}
	// readLines for an empty file returns ["\n"] — difflib.SplitLines appends \n to the final element.
	if len(result.Lines) != 1 {
		t.Fatalf("expected 1 context line for empty identical files, got %d", len(result.Lines))
	}
	if result.Lines[0].LeftText != "\n" || result.Lines[0].RightText != "\n" {
		t.Errorf("expected \\n context line text, got left=%q right=%q", result.Lines[0].LeftText, result.Lines[0].RightText)
	}
}

func TestDiffEngineDifferentFilesStatus(t *testing.T) {
	engine := NewDiffEngine()
	result, err := engine.Diff(testdataPath("file_a.txt"), testdataPath("file_b.txt"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != DiffStatusChanged {
		t.Errorf("expected Status=DiffStatusChanged for different files, got %d", result.Status)
	}
}

func TestDiffEngineEmptyFile(t *testing.T) {
	engine := NewDiffEngine()
	result, err := engine.Diff(testdataPath("empty.txt"), testdataPath("file_a.txt"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("expected result")
	}
	// Empty vs non-empty should produce diff lines.
	if len(result.Lines) == 0 {
		t.Error("expected diff lines for empty vs non-empty")
	}
}

func TestParseUnifiedDiff(t *testing.T) {
	input := `--- a/file.txt
+++ b/file.txt
@@ -1,5 +1,5 @@
 context
-removed
+added
 context
`

	lines := ParseUnifiedDiff(input)
	if len(lines) < 4 {
		t.Fatalf("expected at least 4 lines, got %d", len(lines))
	}
	// Check we have diff lines (may be merged as modified, removed, or added).
	hasDiff := false
	for _, l := range lines {
		if l.Op == DiffRemoved || l.Op == DiffAdded || l.Op == DiffModified {
			hasDiff = true
		}
	}
	if !hasDiff {
		t.Error("expected at least one diff line")
	}
}

func TestDiffBuffersIdentical(t *testing.T) {
	engine := NewDiffEngine()
	// Non-empty identical.
	result, err := engine.DiffBuffers([]string{"a\n", "b\n"}, []string{"a\n", "b\n"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != DiffStatusIdentical {
		t.Fatalf("expected Identical status, got %d", result.Status)
	}
	if len(result.Lines) != 2 {
		t.Fatalf("expected 2 context lines, got %d", len(result.Lines))
	}
	for i, l := range result.Lines {
		if l.Op != DiffContext {
			t.Errorf("line %d: expected DiffContext, got %d", i, l.Op)
		}
		if l.LeftText != l.RightText {
			t.Errorf("line %d: LeftText != RightText (%q vs %q)", i, l.LeftText, l.RightText)
		}
	}

	// Nil identical (empty buffers).
	result, err = engine.DiffBuffers(nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != DiffStatusIdentical {
		t.Fatalf("expected Identical status for nil buffers, got %d", result.Status)
	}
	// identicalBuffers matches nil == nil, so it builds from the buffers (len 0 → empty slice).
	if len(result.Lines) != 0 {
		t.Fatalf("expected 0 lines for nil identical buffers, got %d", len(result.Lines))
	}

	// Different buffers.
	result, err = engine.DiffBuffers([]string{"a\n"}, []string{"b\n"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != DiffStatusChanged {
		t.Fatalf("expected Changed status, got %d", result.Status)
	}
}

func TestIdenticalBuffersHelper(t *testing.T) {
	if !identicalBuffers([]string{"a", "b"}, []string{"a", "b"}) {
		t.Error("expected identical")
	}
	if identicalBuffers([]string{"a"}, []string{"b"}) {
		t.Error("expected not identical")
	}
	if identicalBuffers([]string{"a"}, []string{"a", "b"}) {
		t.Error("expected not identical (different lengths)")
	}
	if !identicalBuffers(nil, nil) {
		t.Error("expected identical (both nil)")
	}
	if !identicalBuffers([]string{}, []string{}) {
		t.Error("expected identical (both empty)")
	}
}
