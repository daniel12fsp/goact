package display

import (
	"image"
	"image/color"
	"testing"
)

func TestImageToZPixmapWithFormat_Depth24Bpp24(t *testing.T) {
	rgba := image.NewRGBA(image.Rect(0, 0, 1, 1))
	rgba.SetRGBA(0, 0, color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0x44})

	data := imageToZPixmapWithFormat(rgba, 24, 24, 32)

	if len(data) != 4 {
		t.Fatalf("unexpected data length: got=%d want=4", len(data))
	}
	if data[0] != 0x33 || data[1] != 0x22 || data[2] != 0x11 {
		t.Fatalf("unexpected pixel bytes: got=%v", data[:3])
	}
	if data[3] != 0x00 {
		t.Fatalf("unexpected row padding byte: got=%d want=0", data[3])
	}
}

func TestImageToZPixmapWithFormat_Depth24Bpp32(t *testing.T) {
	rgba := image.NewRGBA(image.Rect(0, 0, 1, 1))
	rgba.SetRGBA(0, 0, color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0x99})

	data := imageToZPixmapWithFormat(rgba, 24, 32, 32)

	if len(data) != 4 {
		t.Fatalf("unexpected data length: got=%d want=4", len(data))
	}
	if data[0] != 0x33 || data[1] != 0x22 || data[2] != 0x11 || data[3] != 0x00 {
		t.Fatalf("unexpected depth24 pixel bytes: got=%v want=[51 34 17 0]", data)
	}
}

func TestImageToZPixmapWithFormat_Depth32Bpp32(t *testing.T) {
	rgba := image.NewRGBA(image.Rect(0, 0, 1, 1))
	rgba.SetRGBA(0, 0, color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0x99})

	data := imageToZPixmapWithFormat(rgba, 32, 32, 32)

	if len(data) != 4 {
		t.Fatalf("unexpected data length: got=%d want=4", len(data))
	}
	if data[0] != 0x33 || data[1] != 0x22 || data[2] != 0x11 || data[3] != 0x99 {
		t.Fatalf("unexpected depth32 pixel bytes: got=%v want=[51 34 17 153]", data)
	}
}

func TestZPixmapRowStride_AlignsToScanlinePad(t *testing.T) {
	if got := zPixmapRowStride(1, 24, 32); got != 4 {
		t.Fatalf("stride(1,24,32) = %d, want 4", got)
	}
	if got := zPixmapRowStride(2, 24, 32); got != 8 {
		t.Fatalf("stride(2,24,32) = %d, want 8", got)
	}
}

func TestMaxPutImageRows_DefaultLimit(t *testing.T) {
	rows := maxPutImageRows(nil, 7680)
	if rows != 34 {
		t.Fatalf("rows = %d, want 34", rows)
	}
}
