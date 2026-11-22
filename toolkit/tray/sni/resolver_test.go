package sni

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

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
