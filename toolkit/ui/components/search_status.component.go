package components

import (
	"image"
	"image/color"
	"math"
)

func (c *SearchTowerComponent) backgroundStatus() SearchTowerStatus {
	if provider, ok := c.props.Controller.(SearchTowerStatusProvider); ok {
		return provider.UISearchStatus()
	}
	return SearchTowerStatus{}
}

// Status artwork is inline and font/theme independent. Label remains available
// as image alternative text, but is never drawn as a status word.
func (c *SearchTowerComponent) launcherStatusIndicator() *RenderNode {
	status := c.backgroundStatus()
	if status.Label == "" {
		return launcherText("switch mode", 11, launcherColor(153, 161, 176))
	}
	return &RenderNode{Type: RenderNodeImage, Image: searchStatusIcon(status), ImageAlt: status.Label,
		ImageFit: "contain", Style: RenderStyle{Width: 16, Height: 16}}
}

func searchStatusIcon(status SearchTowerStatus) image.Image {
	ink := color.RGBA{R: 133, G: 201, B: 153, A: 255}
	if status.Failed {
		ink = color.RGBA{R: 235, G: 178, B: 100, A: 255}
	} else if status.Busy {
		ink = color.RGBA{R: 113, G: 181, B: 235, A: 255}
	}
	// Draw at 2x for smooth downsampling by the shared image renderer.
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 32 {
			if statusIconPixel(status, float64(x)/2, float64(y)/2) {
				img.SetRGBA(x, y, ink)
			}
		}
	}
	return img
}

func statusIconPixel(status SearchTowerStatus, x, y float64) bool {
	switch {
	case status.Failed:
		return warningIconPixel(x, y)
	case status.Busy:
		radius := math.Hypot(x-8, y-8)
		return radius >= 4.5 && radius <= 6 && !(x > 9 && y < 7)
	default:
		return statusStroke(x, y, 2, 8, 6, 12) || statusStroke(x, y, 6, 12, 14, 3)
	}
}

func warningIconPixel(x, y float64) bool {
	outline := statusStroke(x, y, 8, 2, 1, 14) || statusStroke(x, y, 1, 14, 15, 14) || statusStroke(x, y, 15, 14, 8, 2)
	mark := statusStroke(x, y, 8, 6, 8, 9) || math.Hypot(x-8, y-12) <= 0.8
	return outline || mark
}

func statusStroke(x, y, ax, ay, bx, by float64) bool {
	dx, dy := bx-ax, by-ay
	projection := ((x-ax)*dx + (y-ay)*dy) / (dx*dx + dy*dy)
	projection = math.Max(0, math.Min(1, projection))
	return math.Hypot(x-ax-projection*dx, y-ay-projection*dy) <= 0.8
}
