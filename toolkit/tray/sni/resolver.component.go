package sni

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"toolkit/log"
)

// PNGResolver looks up PNG icons in explicitly supplied XDG icon roots.
// Pixmaps are preferred; SVG-only themes require an injected SVG-aware resolver.
type PNGResolver struct{ Roots []string }

// Resolve handles absolute icon paths, item theme paths and standard icon roots.
func (r PNGResolver) Resolve(name, themePath string, size int) image.Image {
	if name == "" {
		return nil
	}
	if filepath.IsAbs(name) {
		return readPNG(name)
	}
	// Icon names must not escape the search directories.
	if filepath.Base(name) != name || name == "." || name == ".." {
		return nil
	}
	file := name
	if !strings.HasSuffix(file, ".png") {
		file += ".png"
	}
	roots := append([]string{themePath}, r.Roots...)
	for _, root := range roots {
		if root == "" {
			continue
		}
		if img := lookupPNG(root, file, size); img != nil {
			return img
		}
	}
	return nil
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
