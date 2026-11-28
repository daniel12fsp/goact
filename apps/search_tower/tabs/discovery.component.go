package tabs

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"toolkit/log"
)

// ScanDesktopEntries is the cancellable, error-reporting background scanner.
// Missing roots are normal; unreadable roots must not erase a good cache.
func ScanDesktopEntries(ctx context.Context) ([]DesktopEntry, error) {
	var entries []DesktopEntry
	for _, root := range defaultDesktopPaths() {
		resolved, err := filepath.EvalSymlinks(root)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("search_tower/tabs: resolve desktop root: %w", err)
		}
		err = filepath.WalkDir(resolved, func(path string, d fs.DirEntry, walkErr error) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() || !strings.HasSuffix(d.Name(), ".desktop") {
				return nil
			}
			return appendScannedDesktop(&entries, path)
		})
		if err != nil {
			return nil, fmt.Errorf("search_tower/tabs: scan desktop root %s: %w", root, err)
		}
	}
	sort.SliceStable(entries, func(i, j int) bool { return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name) })
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("search_tower/tabs: desktop scan cancelled: %w", err)
	}
	return entries, nil
}

func appendScannedDesktop(entries *[]DesktopEntry, path string) error {
	file, err := os.Open(filepath.Clean(path))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	} // Removed during discovery.
	if err != nil {
		return err
	}
	entry, parseErr := scanDesktopEntryWithError(file)
	if err := file.Close(); err != nil {
		log.Warn("search_tower/tabs: close desktop entry", "path", path, "error", err)
	}
	if parseErr != nil {
		return parseErr
	}
	if entry.Name != "" || entry.GenericName != "" {
		*entries = append(*entries, entry)
	}
	return nil
}

// ScanPathEntries scans only when requested by the background loader.
func ScanPathEntries(ctx context.Context) ([]TabItem, error) {
	seen := make(map[string]bool)
	var items []TabItem
	for _, dir := range runSearchPaths() {
		if err := scanPathDirectory(ctx, dir, seen, &items); err != nil {
			return nil, fmt.Errorf("search_tower/tabs: scan PATH %s: %w", dir, err)
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return strings.ToLower(items[i].Label) < strings.ToLower(items[j].Label) })
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("search_tower/tabs: PATH scan cancelled: %w", err)
	}
	return items, nil
}

func scanPathDirectory(ctx context.Context, dir string, seen map[string]bool, items *[]TabItem) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.IsDir() || seen[entry.Name()] {
			continue
		}
		info, err := os.Stat(filepath.Join(dir, entry.Name()))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !isExecutable(info) {
			continue
		}
		name := entry.Name()
		seen[name] = true
		*items = append(*items, TabItem{ID: name, Label: name, MatchStr: strings.ToLower(name), Exec: filepath.Join(dir, name)})
	}
	return nil
}
