// Package persist provides atomic file persistence helpers.
//
// WriteFile writes data to a temporary file in the same directory as the
// destination, then renames it over the destination. The destination is
// replaced atomically with respect to readers: concurrent readers never
// observe a partially written file. This is atomic-rename semantics, not
// crash-durability (no fsync); a power loss may lose the most recent write.
//
// The destination directory is created with mode 0o700 if it does not exist.
package persist

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"toolkit/ferror"
)

// WriteFile writes data to path atomically via rename. perm sets the file
// mode of the written file. The parent directory of path is created if it
// does not exist. On any failure the temporary file is closed and removed
// so no partial artifact remains; the returned error describes the failure.
func WriteFile(path string, data []byte, perm os.FileMode) (retErr error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return ferror.ErrorfWith("persist", "MkdirAll", err, "dir=%q", dir)
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return ferror.ErrorfWith("persist", "CreateTemp", err, "dir=%q", dir)
	}
	tmpName := tmp.Name()
	// On the failure path, close and remove the temp file so no partial
	// artifact remains. On success, rename has already consumed it. Cleanup
	// errors are emitted as diagnostics; the primary failure is in retErr.
	defer func() {
		if retErr == nil {
			return
		}
		if err := tmp.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "persist: close temp %q: %v\n", tmpName, err)
		}
		if err := os.Remove(tmpName); err != nil {
			fmt.Fprintf(os.Stderr, "persist: remove temp %q: %v\n", tmpName, err)
		}
	}()
	if err := tmp.Chmod(perm); err != nil {
		return ferror.ErrorfWith("persist", "Chmod", err, "file=%q", tmpName)
	}
	if _, err := tmp.Write(data); err != nil {
		return ferror.ErrorfWith("persist", "Write", err, "file=%q", tmpName)
	}
	if err := tmp.Close(); err != nil {
		return ferror.ErrorfWith("persist", "Close", err, "file=%q", tmpName)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return ferror.ErrorfWith("persist", "Rename", err, "from=%q to=%q", tmpName, path)
	}
	return nil
}

// WriteJSON marshals v to JSON and writes it to path atomically via WriteFile.
func WriteJSON(path string, v any, perm os.FileMode) error {
	data, err := json.Marshal(v)
	if err != nil {
		return ferror.ErrorfWith("persist", "Marshal", err, "type=%T", v)
	}
	return WriteFile(path, data, perm)
}
