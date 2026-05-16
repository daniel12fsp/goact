package render

import (
	"image"
	"image/color"
	"testing"
)

func TestClampedCopySize(t *testing.T) {
	tests := []struct{ srcW, srcH, maxW, maxH, wantW, wantH int }{
		{10, 20, 5, 15, 5, 15},
		{10, 20, 30, 40, 10, 20},
		{10, 20, 5, 5, 5, 5},
		{10, 20, 10, 20, 10, 20},
		{100, 200, 10, 20, 10, 20},
	}
	for _, tc := range tests {
		w, h := clampedCopySize(tc.srcW, tc.srcH, tc.maxW, tc.maxH)
		if w != tc.wantW || h != tc.wantH {
			t.Errorf("clampedCopySize(%d,%d,%d,%d) = (%d,%d), want (%d,%d)",
				tc.srcW, tc.srcH, tc.maxW, tc.maxH, w, h, tc.wantW, tc.wantH)
		}
	}
}

func TestCopySingleRow(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 5, 1))
	src.Set(0, 0, color.RGBA{255, 0, 0, 255})
	src.Set(1, 0, color.RGBA{0, 255, 0, 255})
	src.Set(2, 0, color.RGBA{0, 0, 255, 255})
	src.Set(3, 0, color.RGBA{255, 255, 0, 255})
	src.Set(4, 0, color.RGBA{0, 255, 255, 255})

	dst := image.NewRGBA(image.Rect(0, 0, 5, 5))
	bounds := image.Rect(0, 0, 5, 1)
	dstBounds := image.Rect(0, 0, 5, 5)

	copySingleRow(dst, src, bounds, 0, 0, 0, 5, dstBounds)

	// Verify pixels were copied
	for x := 0; x < 5; x++ {
		if dst.RGBAAt(x, 0) == (color.RGBA{}) {
			t.Errorf("pixel %d not copied", x)
		}
	}
}

func TestCopySingleRow_OutOfBounds(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.Set(0, 0, color.RGBA{255, 0, 0, 255})
	src.Set(1, 0, color.RGBA{0, 255, 0, 255})

	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	bounds := image.Rect(0, 0, 2, 1)
	dstBounds := image.Rect(0, 0, 1, 1)

	// dstStartX=-1 → out of bounds, should be skipped
	copySingleRow(dst, src, bounds, -1, 0, 0, 3, dstBounds)
	// Should not panic
}

func TestClampedCopySize_NoClamp(t *testing.T) {
	w, h := clampedCopySize(50, 50, 100, 100)
	if w != 50 || h != 50 {
		t.Errorf("got (%d,%d), want (50,50)", w, h)
	}
}
