package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Behavior verification tasks
//
// - [ ] Test: DiffDirs classifies shared, removed, and added directory entries
//   - Action: DiffDirs(left, right) on two directories
//   - Locator: DiffResult.Lines (op classification)
//   - Expect: shared names are context, left-only removed, right-only added
//   - Level: unit
//
// - [ ] Test: DiffDirs errors when a directory is missing
//   - Action: DiffDirs with a nonexistent directory
//   - Locator: returned error
//   - Expect: non-nil error naming the missing directory
//   - Level: unit
//
// - [ ] Test: readDirEntries suffixes directory names with "/"
//   - Action: readDirEntries on a directory with files and subdirs
//   - Locator: returned name slice
//   - Expect: subdirectory names end with "/" and the slice is sorted
//   - Level: unit
//
// - [ ] Test: readLines rejects non-UTF8 (binary) data
//   - Action: readLines on a binary file
//   - Locator: returned error
//   - Expect: non-nil error
//   - Level: unit

func writeTempTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		full := filepath.Join(dir, name)
		if strings.HasSuffix(name, "/") {
			// Trailing slash denotes a directory entry.
			if err := os.MkdirAll(full, 0o755); err != nil {
				t.Fatalf("mkdir %s: %v", name, err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return dir
}

func TestDiffDirsClassifiesEntries(t *testing.T) {
	left := writeTempTree(t, map[string]string{
		"shared.txt": "same\n",
		"only_left":  "left\n",
	})
	right := writeTempTree(t, map[string]string{
		"shared.txt":  "same\n",
		"only_right/": "",
	})

	engine := NewDiffEngine()
	result, err := engine.DiffDirs(left, right)
	if err != nil {
		t.Fatalf("DiffDirs: %v", err)
	}
	if result.LeftFile != left || result.RightFile != right {
		t.Fatalf("DiffDirs files = %q / %q", result.LeftFile, result.RightFile)
	}

	class := map[string]DiffOp{}
	for _, l := range result.Lines {
		if l.Op == DiffHeader {
			continue
		}
		name := l.LeftText
		if name == "" {
			name = l.RightText
		}
		class[name] = l.Op
	}
	if class["shared.txt"] != DiffContext {
		t.Errorf("shared.txt op = %v, want DiffContext", class["shared.txt"])
	}
	if class["only_left"] != DiffRemoved {
		t.Errorf("only_left op = %v, want DiffRemoved", class["only_left"])
	}
	if class["only_right/"] != DiffAdded {
		t.Errorf("only_right/ op = %v, want DiffAdded", class["only_right/"])
	}
}

func TestDiffDirsMissingDirErrors(t *testing.T) {
	engine := NewDiffEngine()
	_, err := engine.DiffDirs("does/not/exist", "testdata")
	if err == nil {
		t.Fatal("expected error for missing left directory")
	}
}

func TestReadDirEntriesSuffixesAndSorts(t *testing.T) {
	dir := writeTempTree(t, map[string]string{
		"zfile":  "1\n",
		"afile":  "2\n",
		"msub/x": "3\n",
	})
	names, err := readDirEntries(dir)
	if err != nil {
		t.Fatalf("readDirEntries: %v", err)
	}
	if len(names) < 3 {
		t.Fatalf("expected >=3 entries, got %d", len(names))
	}
	if !isSorted(names) {
		t.Fatalf("entries not sorted: %v", names)
	}
	sawSubDir := false
	for _, n := range names {
		if n == "msub/" {
			sawSubDir = true
		}
	}
	if !sawSubDir {
		t.Errorf("expected msub/ (dir suffix) in %v", names)
	}
}

func isSorted(s []string) bool {
	for i := 1; i < len(s); i++ {
		if s[i-1] > s[i] {
			return false
		}
	}
	return true
}

func TestReadLinesRejectsBinary(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "binary.bin")
	if err := os.WriteFile(binPath, []byte{0xff, 0xfe, 0x00, 0x80}, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := readLines(binPath); err == nil {
		t.Fatal("expected error for non-UTF8 binary file")
	}
}
