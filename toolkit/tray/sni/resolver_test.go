package sni

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestDesktopIconFormatsAndThemes(t *testing.T) {
	for _, relative := range []string{
		"hicolor/512x512/apps/zed.png",
		"custom/128x128/apps/zed.png",
		"hicolor/scalable/apps/zed.svg",
		"custom/scalable/apps/zed.svg",
	} {
		t.Run(relative, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, relative)
			must(t, os.MkdirAll(filepath.Dir(path), 0700))
			if filepath.Ext(path) == ".svg" {
				must(t, os.WriteFile(path, []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32"><rect width="32" height="32" fill="#00ff00"/></svg>`), 0600))
			} else {
				file, err := os.Create(filepath.Clean(path))
				must(t, err)
				img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
				img.SetNRGBA(0, 0, color.NRGBA{G: 255, A: 255})
				must(t, png.Encode(file, img))
				must(t, file.Close())
			}
			resolver := PNGResolver{Roots: []string{root}}
			for _, name := range []string{"zed", "zed" + filepath.Ext(path), path} {
				img := resolver.Resolve(name, "", 20)
				if img == nil {
					t.Fatalf("icon %q not resolved", name)
				}
				_, green, _, alpha := img.At(img.Bounds().Dx()/2, img.Bounds().Dy()/2).RGBA()
				if green == 0 || alpha == 0 {
					t.Fatal("resolved icon is not the application artwork")
				}
			}
		})
	}
}

func TestPNGResolver(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "hicolor", "24x24", "status", "test.png")
	must(t, os.MkdirAll(filepath.Dir(path), 0700))
	file, err := os.Create(filepath.Clean(path))
	must(t, err)
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	img.SetNRGBA(0, 0, color.NRGBA{G: 255, A: 255})
	must(t, png.Encode(file, img))
	must(t, file.Close())
	resolver := PNGResolver{Roots: []string{root}}
	expect(t, resolver.Resolve("test", "", 24) != nil, "themed icon not found")
	expect(t, resolver.Resolve(path, "", 24) != nil, "absolute icon not found")
	expect(t, resolver.Resolve("test.png", filepath.Dir(path), 24) != nil, "item theme path ignored")
	expect(t, resolver.Resolve("", "", 24) == nil, "empty name accepted")
	expect(t, resolver.Resolve("../test", "", 24) == nil, "path traversal accepted")
	expect(t, resolver.Resolve("..", "", 24) == nil, "parent path accepted")
	expect(t, resolver.Resolve("missing", "", 24) == nil, "missing icon found")
}
