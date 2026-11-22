package render

import (
	"image"
	"image/color"
	"testing"
)

func TestRoundedBorderStaysInsideBounds(t *testing.T) {
	for _, size := range []image.Point{image.Pt(40, 30), image.Pt(40, 20), image.Pt(41, 21)} {
		canvas := NewCanvas(60, 50, nil)
		bounds := image.Rect(5, 7, 5+size.X, 7+size.Y)
		canvas.DrawBorderedRoundedRect(bounds.Min.X, bounds.Min.Y, size.X, size.Y, 12, color.RGBA{R: 31, A: 255}, color.RGBA{R: 108, A: 255}, 1)
		assertRoundedBounds(t, canvas.Image(), bounds)
		assertRoundedSymmetry(t, canvas.Image(), bounds)
	}
}

func TestRoundedBorderIsOneConnectedOutline(t *testing.T) {
	border := color.RGBA{R: 108, G: 115, B: 127, A: 255}
	for _, thickness := range []int{1, 2, 4} {
		canvas := NewCanvas(60, 50, nil)
		canvas.DrawBorderedRoundedRect(5, 7, 40, 30, 12, color.RGBA{R: 31, A: 255}, border, thickness)
		connected := connectedBorderPixels(canvas.Image(), image.Pt(25, 7))
		for y := 0; y < canvas.Height(); y++ {
			for x := 0; x < canvas.Width(); x++ {
				// Fill/background have no blue; include partially covered stroke pixels.
				if canvas.Image().RGBAAt(x, y).B > 0 && !connected[image.Pt(x, y)] {
					t.Fatalf("disconnected border at %d,%d (thickness %d)", x, y, thickness)
				}
			}
		}
	}
}

func connectedBorderPixels(img *image.RGBA, seed image.Point) map[image.Point]bool {
	seen := map[image.Point]bool{seed: true}
	pending := []image.Point{seed}
	for len(pending) > 0 {
		point := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				next := point.Add(image.Pt(dx, dy))
				if seen[next] || !next.In(img.Bounds()) || img.RGBAAt(next.X, next.Y).B == 0 {
					continue
				}
				seen[next] = true
				pending = append(pending, next)
			}
		}
	}
	return seen
}

func TestRoundedBorderAntialiasesOnlyCurves(t *testing.T) {
	canvas := NewCanvas(60, 50, nil)
	fill := color.RGBA{R: 31, G: 35, B: 43, A: 255}
	border := color.RGBA{R: 128, G: 139, B: 155, A: 255}
	canvas.DrawBorderedRoundedRect(5, 7, 40, 30, 12, fill, border, 1)
	if got := canvas.Image().RGBAAt(25, 7); got != border {
		t.Fatalf("straight stroke is not exact: %v", got)
	}
	if got := canvas.Image().RGBAAt(25, 8); got != fill {
		t.Fatalf("stroke exceeds one pixel: %v", got)
	}
	partial := 0
	for y := 7; y < 19; y++ {
		for x := 5; x < 17; x++ {
			alpha := canvas.Image().RGBAAt(x, y).A
			if alpha > 0 && alpha < 255 {
				partial++
			}
		}
	}
	if partial == 0 {
		t.Fatal("rounded corner has no subpixel coverage")
	}
}

func TestRoundedOutlinePreservesTransparentInterior(t *testing.T) {
	canvas := NewCanvas(40, 30, nil)
	background := color.RGBA{R: 20, G: 30, B: 40, A: 255}
	canvas.Clear(background)
	canvas.DrawBorderedRoundedRect(0, 0, 40, 30, 12, color.RGBA{}, color.RGBA{R: 255, A: 255}, 1)
	if got := canvas.Image().RGBAAt(20, 15); got != background {
		t.Fatalf("transparent interior overwrote background: %v", got)
	}
	if got := canvas.Image().RGBAAt(0, 0); got != background {
		t.Fatalf("outline escaped its corner bounds: %v", got)
	}
}

func assertRoundedBounds(t *testing.T, img *image.RGBA, bounds image.Rectangle) {
	t.Helper()
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if !image.Pt(x, y).In(bounds) && img.RGBAAt(x, y).A != 0 {
				t.Fatalf("rounded border painted outside %v at %d,%d", bounds, x, y)
			}
		}
	}
}

func assertRoundedSymmetry(t *testing.T, img *image.RGBA, bounds image.Rectangle) {
	t.Helper()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixel := img.RGBAAt(x, y)
			if pixel != img.RGBAAt(bounds.Min.X+bounds.Max.X-1-x, y) {
				t.Fatalf("border is not horizontally symmetric at %d,%d", x, y)
			}
			if pixel != img.RGBAAt(x, bounds.Min.Y+bounds.Max.Y-1-y) {
				t.Fatalf("border is not vertically symmetric at %d,%d", x, y)
			}
		}
	}
}
