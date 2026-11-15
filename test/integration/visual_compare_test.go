//go:build integration

package integration

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompareImagesRejectsGeometryMismatch(t *testing.T) {
	golden := image.NewRGBA(image.Rect(0, 0, 20, 10))
	for _, bounds := range []image.Rectangle{image.Rect(0, 0, 21, 10), image.Rect(0, 0, 20, 11), image.Rect(1, 0, 21, 10)} {
		t.Run(bounds.String(), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "diff.png")
			_, err := compareImages(golden, image.NewRGBA(bounds), path)
			if err == nil || !strings.Contains(err.Error(), "image bounds differ") {
				t.Fatalf("expected geometry rejection, got %v", err)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatalf("geometry mismatch should not write a pixel diff: %v", err)
			}
		})
	}
}

func TestCompareImagesCountsChangedPixels(t *testing.T) {
	golden := image.NewRGBA(image.Rect(0, 0, 20, 10))
	current := image.NewRGBA(golden.Bounds())
	path := filepath.Join(t.TempDir(), "diff.png")
	count, err := compareImages(golden, current, path)
	if err != nil || count != 0 {
		t.Fatalf("identical images: count=%d, err=%v", count, err)
	}
	current.Set(3, 4, color.White)
	count, err = compareImages(golden, current, path)
	if err != nil || count != 1 {
		t.Fatalf("changed pixel: count=%d, err=%v", count, err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("missing pixel diff: %v", err)
	}
}
