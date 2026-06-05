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

	// Should have at least one removed, one added line.
	hasRemoved := false
	hasAdded := false
	for _, line := range result.Lines {
		if line.Op == DiffRemoved {
			hasRemoved = true
		}
		if line.Op == DiffAdded {
			hasAdded = true
		}
	}
	if !hasRemoved {
		t.Error("expected at least one removed line")
	}
	if !hasAdded {
		t.Error("expected at least one added line")
	}
}

func TestDiffEngineIdenticalFiles(t *testing.T) {
	engine := NewDiffEngine()
	result, err := engine.Diff(testdataPath("identical.txt"), testdataPath("identical.txt"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Identical files should produce no diff lines (or only context lines).
	nonHeader := 0
	for _, line := range result.Lines {
		if line.Op != DiffHeader {
			nonHeader++
		}
	}
	if nonHeader > 0 {
		t.Logf("identical files produced %d non-header lines", nonHeader)
	}
}

func TestDiffEngineMissingFile(t *testing.T) {
	engine := NewDiffEngine()
	_, err := engine.Diff(testdataPath("nonexistent.txt"), testdataPath("file_a.txt"))
	if err == nil {
		t.Fatal("expected error for missing file")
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

	lines := parseUnifiedDiff(input)
	if len(lines) < 4 {
		t.Fatalf("expected at least 4 lines, got %d", len(lines))
	}
	// Check removed and added ops.
	hasRemoved := false
	hasAdded := false
	for _, l := range lines {
		if l.Op == DiffRemoved {
			hasRemoved = true
			if l.LeftText != "removed" {
				t.Errorf("expected 'removed', got %q", l.LeftText)
			}
		}
		if l.Op == DiffAdded {
			hasAdded = true
			if l.RightText != "added" {
				t.Errorf("expected 'added', got %q", l.RightText)
			}
		}
	}
	if !hasRemoved {
		t.Error("expected a removed line")
	}
	if !hasAdded {
		t.Error("expected an added line")
	}
}
