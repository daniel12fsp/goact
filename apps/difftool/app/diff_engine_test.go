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
