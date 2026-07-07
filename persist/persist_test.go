package persist

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"toolkit/ferror"
)

// TestWriteFile_Success round-trips bytes and verifies mode and no temp leftover.
func TestWriteFile_Success(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "out.bin")

	if err := WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(got) != "hello" {
		t.Fatalf("content = %q, want %q", got, "hello")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("perm = %o, want 600", perm)
	}
	if leftovers := tempLeftovers(dir); len(leftovers) != 0 {
		t.Fatalf("temp leftovers = %v, want none", leftovers)
	}
}

// TestWriteFile_CreatesParentDir verifies the destination directory is created.
func TestWriteFile_CreatesParentDir(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "a", "b", "c", "out.bin")
	if err := WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("dest not created: %v", err)
	}
}

// TestWriteJSON_RoundTrip marshals, writes, reads back, unmarshals.
func TestWriteJSON_RoundTrip(t *testing.T) {
	t.Parallel()
	type item struct {
		Name string
		N    int
	}
	path := filepath.Join(t.TempDir(), "out.json")
	want := []item{{Name: "a", N: 1}, {Name: "b", N: 2}}

	if err := WriteJSON(path, want, 0o600); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	var got []item
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(got) != len(want) || got[0].Name != "a" || got[1].N != 2 {
		t.Fatalf("round-trip = %+v, want %+v", got, want)
	}
}

// TestWriteFile_Concurrent verifies atomic-rename under concurrency: the
// final file holds exactly one writer's payload and no temp files remain.
func TestWriteFile_Concurrent(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "out.bin")
	const n = 64
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(b byte) {
			defer wg.Done()
			if err := WriteFile(path, []byte{b}, 0o600); err != nil {
				t.Errorf("WriteFile %d: %v", b, err)
			}
		}(byte('A' + i))
	}
	wg.Wait()

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("content len = %d, want 1", len(got))
	}
	if got[0] < 'A' || got[0] > 'A'+n-1 {
		t.Fatalf("content = %q, want one of A..%c", got, byte('A'+n-1))
	}
	if leftovers := tempLeftovers(filepath.Dir(path)); len(leftovers) != 0 {
		t.Fatalf("temp leftovers = %v, want none", leftovers)
	}
}

// TestWriteFile_ReplacesExisting verifies the destination is overwritten.
func TestWriteFile_ReplacesExisting(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "out.bin")
	if err := WriteFile(path, []byte("old-long-content"), 0o600); err != nil {
		t.Fatalf("WriteFile old: %v", err)
	}
	if err := WriteFile(path, []byte("new"), 0o600); err != nil {
		t.Fatalf("WriteFile new: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(got) != "new" {
		t.Fatalf("content = %q, want %q", got, "new")
	}
}

// TestWriteFile_MkdirAllFails verifies error propagation when the parent
// path is not a directory (so MkdirAll cannot succeed).
func TestWriteFile_MkdirAllFails(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	// Trying to write beneath a regular file fails at MkdirAll.
	err := WriteFile(filepath.Join(file, "child", "out.bin"), []byte("y"), 0o600)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if ferror.As(err) == nil {
		t.Fatalf("error is not a *ferror.FrameError: %v", err)
	}
}

// tempLeftovers returns temp file names under dir, excluding the run's own
// ability to race with concurrent OS cleanup. It is read after writers join.
func tempLeftovers(dir string) []string {
	var out []string
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Ext(path) == ".tmp" {
			out = append(out, path)
		}
		return nil
	})
	return out
}
