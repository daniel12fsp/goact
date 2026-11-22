package render

import "image"

// ClipRoundedImage caps alpha to a rounded window outline. Already-antialiased
// pixels are not multiplied a second time, so a rendered frame stays sharp.
func ClipRoundedImage(img *image.RGBA, radius int) {
	bounds := img.Bounds()
	radius = min(max(0, radius), min(bounds.Dx(), bounds.Dy())/2)
	for y := 0; y < radius; y++ {
		for x := 0; x < radius; x++ {
			alpha := uint8((roundedCornerCoverage(x, y, radius)*255 + roundedCoverageFull/2) / roundedCoverageFull)
			for _, point := range []image.Point{
				{X: bounds.Min.X + x, Y: bounds.Min.Y + y}, {X: bounds.Max.X - 1 - x, Y: bounds.Min.Y + y},
				{X: bounds.Min.X + x, Y: bounds.Max.Y - 1 - y}, {X: bounds.Max.X - 1 - x, Y: bounds.Max.Y - 1 - y},
			} {
				capPixelAlpha(img, point, alpha)
			}
		}
	}
}

func capPixelAlpha(img *image.RGBA, point image.Point, alpha uint8) {
	pixel := img.RGBAAt(point.X, point.Y)
	if pixel.A <= alpha {
		return
	}
	pixel.R = uint8(uint32(pixel.R) * uint32(alpha) / uint32(pixel.A))
	pixel.G = uint8(uint32(pixel.G) * uint32(alpha) / uint32(pixel.A))
	pixel.B = uint8(uint32(pixel.B) * uint32(alpha) / uint32(pixel.A))
	pixel.A = alpha
	img.SetRGBA(point.X, point.Y, pixel)
}

// AlphaRegions returns half-open surface-local rectangles containing pixels at
// or above the alpha threshold. Adjacent identical scanlines are coalesced.
func AlphaRegions(img image.Image, threshold uint8) []image.Rectangle {
	bounds := img.Bounds()
	var regions []image.Rectangle
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		regions = alphaScanline(img, y, max(1, threshold), regions)
	}
	return regions
}

func alphaScanline(img image.Image, y int, threshold uint8, regions []image.Rectangle) []image.Rectangle {
	bounds := img.Bounds()
	start := -1
	for x := bounds.Min.X; x <= bounds.Max.X; x++ {
		covered := false
		if x < bounds.Max.X {
			covered = surfaceAlpha(img, x, y) >= threshold
		}
		if covered && start < 0 {
			start = x
		}
		if !covered && start >= 0 {
			rect := image.Rect(start-bounds.Min.X, y-bounds.Min.Y, x-bounds.Min.X, y-bounds.Min.Y+1)
			regions = appendAlphaRegion(regions, rect)
			start = -1
		}
	}
	return regions
}

// Canvas frames are RGBA: avoid boxing a color.Color for every pixel while
// scanning input regions. Other image implementations keep the generic path.
func surfaceAlpha(img image.Image, x, y int) uint8 {
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba.RGBAAt(x, y).A
	}
	_, _, _, alpha := img.At(x, y).RGBA()
	return uint8(alpha >> 8)
}

func appendAlphaRegion(regions []image.Rectangle, rect image.Rectangle) []image.Rectangle {
	last := len(regions) - 1
	if last >= 0 && regions[last].Min.X == rect.Min.X && regions[last].Max.X == rect.Max.X && regions[last].Max.Y == rect.Min.Y {
		regions[last].Max.Y = rect.Max.Y
		return regions
	}
	return append(regions, rect)
}
