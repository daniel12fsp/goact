package sni

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"

	"toolkit/log"
)

// PNGResolver looks up PNG and SVG icons in explicitly supplied XDG icon roots.
// The name is retained for compatibility; PNG candidates are preferred.
type PNGResolver struct{ Roots []string }

// Resolve handles absolute icon paths, item theme paths and standard icon roots.
func (r PNGResolver) Resolve(name, themePath string, size int) image.Image {
	return r.ResolveContext(context.Background(), name, themePath, size)
}

// ResolveContext permits cancellation of recursive theme traversal on shutdown.
func (r PNGResolver) ResolveContext(ctx context.Context, name, themePath string, size int) image.Image {
	if name == "" || ctx.Err() != nil {
		return nil
	}
	if filepath.IsAbs(name) {
		return readDesktopIcon(name, size)
	}
	// Icon names must not escape the search directories.
	if filepath.Base(name) != name || name == "." || name == ".." {
		return nil
	}
	file := name
	if filepath.Ext(file) == "" {
		file += ".png"
	}
	return resolveIconRoots(ctx, append([]string{themePath}, r.Roots...), file, name, size)
}

func resolveIconRoots(ctx context.Context, roots []string, file, name string, size int) image.Image {
	for _, root := range roots {
		if root == "" {
			continue
		}
		if ctx.Err() != nil {
			return nil
		}
		if img := lookupIconRootContext(ctx, root, file, name, size); img != nil {
			return img
		}
	}
	return nil
}

func lookupIconRootContext(ctx context.Context, root, file, name string, size int) image.Image {
	if img := lookupPNG(root, file, size); img != nil {
		return img
	}
	return lookupDesktopIconContext(ctx, root, name, size)
}

func lookupPNG(root, file string, size int) image.Image {
	if img := readPNG(filepath.Join(root, file)); img != nil {
		return img
	}
	for _, theme := range []string{"", "hicolor", "Adwaita"} {
		for _, pixels := range []int{size, 16, 22, 24, 32, 48, 64} {
			for _, category := range []string{"status", "apps", "devices", "actions"} {
				path := filepath.Join(root, theme, fmt.Sprintf("%dx%d", pixels, pixels), category, file)
				if img := readPNG(path); img != nil {
					return img
				}
			}
		}
	}
	return nil
}

// lookupDesktopIconContext handles scalable artwork and nonstandard themes/sizes.
func lookupDesktopIconContext(ctx context.Context, root, name string, size int) image.Image {
	names := map[string]bool{name: true}
	if filepath.Ext(name) == "" {
		names[name+".png"] = true
		names[name+".svg"] = true
	}
	return searchDesktopIcons(ctx, root, names, size, make(map[string]bool))
}

// Follow directory symlinks used by NixOS profiles, without revisiting cycles.
func searchDesktopIcons(ctx context.Context, root string, names map[string]bool, size int, visited map[string]bool) image.Image {
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil || visited[resolved] {
		return nil
	}
	visited[resolved] = true
	var img image.Image
	err = filepath.WalkDir(resolved, func(path string, entry fs.DirEntry, walkErr error) error {
		if ctx.Err() != nil {
			return fs.SkipAll
		}
		if walkErr != nil {
			return nil
		}
		img = readMatchedIcon(path, entry, names, size)
		if img == nil && entry.Type()&os.ModeSymlink != 0 {
			img = searchDesktopIcons(ctx, path, names, size, visited)
		}
		if img != nil {
			return fs.SkipAll
		}
		return nil
	})
	if err != nil {
		log.Error("sni: search icon", "root", root, "error", err)
	}
	return img
}

func readMatchedIcon(path string, entry fs.DirEntry, names map[string]bool, size int) image.Image {
	if entry.IsDir() || !names[entry.Name()] {
		return nil
	}
	return readDesktopIcon(path, size)
}

func readDesktopIcon(path string, size int) image.Image {
	if filepath.Ext(path) == ".svg" {
		return readSVG(path, size)
	}
	return readPNG(path)
}

func readPNG(path string) image.Image {
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil
	} // A missing candidate is an expected lookup miss.
	defer func() {
		if err := file.Close(); err != nil {
			log.Error("sni: close icon", "path", path, "error", err)
		}
	}()
	config, err := png.DecodeConfig(file)
	if err != nil || config.Width > 4096 || config.Height > 4096 {
		return nil
	}
	if _, err := file.Seek(0, 0); err != nil {
		log.Error("sni: seek icon", "error", err)
		return nil
	}
	img, err := png.Decode(file)
	if err != nil {
		log.Error("sni: decode icon", "path", path, "error", err)
		return nil
	}
	return img
}
