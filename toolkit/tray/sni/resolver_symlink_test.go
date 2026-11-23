package sni

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDesktopIconSymlinkDirectories(t *testing.T) {
	for _, level := range []string{"root", "theme", "category", "file"} {
		t.Run(level, func(t *testing.T) {
			store := t.TempDir()
			artwork := filepath.Join(store, "artwork.svg")
			must(t, os.WriteFile(artwork, []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="22" height="22"><rect width="22" height="22" fill="#00ff00"/></svg>`), 0600))
			theme := filepath.Join(store, "custom", "scalable", "apps")
			must(t, os.MkdirAll(theme, 0700))
			must(t, os.Symlink(artwork, filepath.Join(theme, "test.svg")))
			root := filepath.Join(t.TempDir(), "icons")
			switch level {
			case "root":
				must(t, os.Symlink(store, root))
			case "theme":
				must(t, os.MkdirAll(root, 0700))
				must(t, os.Symlink(filepath.Join(store, "custom"), filepath.Join(root, "custom")))
			case "category":
				parent := filepath.Join(root, "custom", "scalable")
				must(t, os.MkdirAll(parent, 0700))
				must(t, os.Symlink(theme, filepath.Join(parent, "apps")))
			case "file":
				must(t, os.MkdirAll(root, 0700))
				must(t, os.Symlink(artwork, filepath.Join(root, "test.svg")))
			}
			must(t, os.Symlink(store, filepath.Join(store, "cycle")))
			must(t, os.Symlink(filepath.Join(store, "missing"), filepath.Join(store, "broken")))
			resolver := PNGResolver{Roots: []string{root}}
			expect(t, resolver.Resolve("test", "", 22) != nil, "symlinked artwork not found")
			expect(t, resolver.Resolve("absent", "", 22) == nil, "missing icon found")
		})
	}
}
