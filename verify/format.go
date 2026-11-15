package main

import (
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

// discoverFormatFiles checks source independently of modules and build tags.
// Hidden directories (including .git and generated container state) are pruned
// before their contents are read. Other traversal errors must fail verification.
func discoverFormatFiles(source fs.FS) ([]string, error) {
	var files []string
	err := fs.WalkDir(source, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("verify/format: walk %q: %w", name, walkErr)
		}
		if entry.IsDir() {
			if name != "." && strings.HasPrefix(entry.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		if path.Ext(name) == ".go" {
			// Prefix paths so filenames beginning with '-' cannot become flags.
			files = append(files, "."+string(filepath.Separator)+filepath.FromSlash(name))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("verify/format: discover Go sources: %w", err)
	}
	// With no files, gofmt reads the runner's empty stdin, not a directory.
	return files, nil
}
