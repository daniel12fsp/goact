package render

import (
	"image"
	"image/color"
	"image/draw"
	"reflect"
	"testing"
)

func TestRoundedWindowClipIsTransparentAndIdempotent(t *testing.T) {
	img := image.NewRGBA(image.Rect(4, 6, 44, 36))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{R: 90, G: 100, B: 110, A: 255}), image.Point{}, draw.Src)
	ClipRoundedImage(img, 12)
	if img.RGBAAt(4, 6) != (color.RGBA{}) || img.RGBAAt(43, 35) != (color.RGBA{}) {
		t.Fatal("rounded window corners are not transparent")
	}
	if img.RGBAAt(24, 20).A != 255 {
		t.Fatal("window interior must remain opaque")
	}
	before := append([]byte(nil), img.Pix...)
	ClipRoundedImage(img, 12)
	if !reflect.DeepEqual(before, img.Pix) {
		t.Fatal("window clip double-multiplied antialias coverage")
	}
}

func TestAlphaRegionsCoalesceAndRespectThreshold(t *testing.T) {
	img := image.NewRGBA(image.Rect(3, 5, 7, 8))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{A: 255}), image.Point{}, draw.Src)
	if got := AlphaRegions(img, 128); !reflect.DeepEqual(got, []image.Rectangle{image.Rect(0, 0, 4, 3)}) {
		t.Fatalf("opaque regions = %v", got)
	}
	img.SetRGBA(3, 5, color.RGBA{})
	img.SetRGBA(4, 5, color.RGBA{A: 64})
	regions := AlphaRegions(img, 128)
	if pointInRegions(image.Pt(0, 0), regions) || pointInRegions(image.Pt(1, 0), regions) {
		t.Fatal("input region includes transparent or low-coverage pixels")
	}
	if !pointInRegions(image.Pt(1, 0), AlphaRegions(img, 1)) {
		t.Fatal("visible region lost an antialiased edge")
	}
	if !pointInRegions(image.Pt(0, 2), regions) {
		t.Fatal("opaque interior missing from region")
	}
}

func pointInRegions(point image.Point, regions []image.Rectangle) bool {
	for _, region := range regions {
		if point.In(region) {
			return true
		}
	}
	return false
}
