package render

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"toolkit/ui/components"
)

func TestIconsPreserveAspectRatioAndCenter(t *testing.T) {
	cases := []struct {
		name   string
		source image.Rectangle
		want   image.Rectangle
	}{
		{"wide", image.Rect(5, 7, 45, 27), image.Rect(3, 12, 23, 22)},
		{"tall", image.Rect(5, 7, 15, 47), image.Rect(10, 7, 15, 27)},
		{"square", image.Rect(5, 7, 15, 17), image.Rect(3, 7, 23, 27)},
	}
	for _, tc := range cases {
		for _, inline := range []bool{false, true} {
			t.Run(tc.name+map[bool]string{false: "/provider", true: "/inline"}[inline], func(t *testing.T) {
				source := image.NewNRGBA(tc.source)
				draw.Draw(source, source.Bounds(), image.NewUniform(color.NRGBA{R: 255, A: 255}), image.Point{}, draw.Src)
				renderer := &canvasRenderer{images: &mockImageProvider{img: source}}
				node := &components.RenderNode{Type: components.RenderNodeImage, ImageSrc: "app", ImageFit: "contain", Style: components.RenderStyle{Width: 20, Height: 20}}
				if inline {
					node.Image = source
				}
				canvas := NewCanvas(26, 34, nil)
				renderer.renderImageWithFallback(node, canvas, 3, 2, 20, 30)
				assertIconPixels(t, canvas, tc.want)
			})
		}
	}
}

func assertIconPixels(t *testing.T, canvas *Canvas, want image.Rectangle) {
	t.Helper()
	for y := 0; y < canvas.Height(); y++ {
		for x := 0; x < canvas.Width(); x++ {
			expected := color.RGBA{}
			if image.Pt(x, y).In(want) {
				expected = color.RGBA{R: 255, A: 255}
			}
			if got := canvas.Image().RGBAAt(x, y); got != expected {
				t.Fatalf("pixel %d,%d=%v, want %v (icon bounds %v)", x, y, got, expected, want)
			}
		}
	}
}

func TestFitImageEmptySource(t *testing.T) {
	empty := image.NewNRGBA(image.Rectangle{})
	if fittedImage(empty, 20, 20) != empty {
		t.Fatal("empty source should not be scaled")
	}
}
