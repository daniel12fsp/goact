package render

import (
	"image"
	"image/color"
)

const roundedSamples = 32
const roundedCoverageFull = roundedSamples * roundedSamples

type roundedFrame struct {
	bounds image.Rectangle
	radius int
	stroke int
	fill   color.RGBA
	border color.RGBA
}

// drawRoundedFrame rasterizes fill and inside stroke together. Sampling both
// contours on the same grid avoids blurred straight edges and double-blended
// corner seams from painting an inset fill over an antialiased outer stroke.
func (c *Canvas) drawRoundedFrame(x, y, w, h, radius int, fill, border color.Color, stroke int) {
	if w <= 0 || h <= 0 {
		return
	}
	frame := roundedFrame{
		bounds: image.Rect(x, y, x+w, y+h),
		radius: min(max(0, radius), min(w, h)/2),
		stroke: min(max(0, stroke), min(w, h)/2),
		fill:   premultipliedColor(fill),
		border: premultipliedColor(border),
	}
	clipped := frame.bounds.Intersect(c.img.Bounds())
	for py := clipped.Min.Y; py < clipped.Max.Y; py++ {
		for px := clipped.Min.X; px < clipped.Max.X; px++ {
			pixel := frame.pixel(px, py, c.img.RGBAAt(px, py))
			c.img.SetRGBA(px, py, pixel)
		}
	}
}

func premultipliedColor(value color.Color) color.RGBA {
	r, g, b, a := value.RGBA()
	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}

func (f roundedFrame) pixel(x, y int, background color.RGBA) color.RGBA {
	x = min(x-f.bounds.Min.X, f.bounds.Max.X-1-x)
	y = min(y-f.bounds.Min.Y, f.bounds.Max.Y-1-y)
	outer := roundedCornerCoverage(x, y, f.radius)
	inner := 0
	if x >= f.stroke && y >= f.stroke {
		inner = roundedCornerCoverage(x-f.stroke, y-f.stroke, max(0, f.radius-f.stroke))
	}
	return roundedPixel(f.fill, f.border, background, min(inner, outer), outer)
}

// Coverage is exact on horizontal/vertical edges; only corner quadrants need
// subpixel samples. Integer coordinates make mirrored corners deterministic.
func roundedCornerCoverage(x, y, radius int) int {
	if x >= radius || y >= radius {
		return roundedCoverageFull
	}
	dx, dy := radius-x, radius-y
	if dx*dx+dy*dy <= radius*radius {
		return roundedCoverageFull
	}
	if (dx-1)*(dx-1)+(dy-1)*(dy-1) >= radius*radius {
		return 0
	}
	// Only boundary pixels need fine coverage. Count covered samples per row
	// with a monotonic search instead of evaluating the entire 32×32 grid.
	coverage := 0
	limit := 2 * roundedSamples * radius
	edge := 2*roundedSamples*dx - 1
	for sy := 0; sy < roundedSamples; sy++ {
		sampleY := 2*roundedSamples*dy - 2*sy - 1
		coverage += roundedRowCoverage(edge, limit*limit-sampleY*sampleY)
	}
	return coverage
}

func roundedRowCoverage(edge, squaredLimit int) int {
	low, high := 0, roundedSamples
	for low < high {
		middle := (low + high) / 2
		dx := edge - 2*middle
		if dx*dx <= squaredLimit {
			high = middle
		} else {
			low = middle + 1
		}
	}
	return roundedSamples - low
}

func roundedPixel(fill, border, background color.RGBA, inner, outer int) color.RGBA {
	ring := outer - inner
	alpha := roundedChannel(fill.A, border.A, inner, ring)
	remaining := uint32(255 - alpha)
	// RGBA channels are premultiplied. Combine disjoint fill/stroke coverage
	// before compositing once over the existing pixel, including transparent fills.
	return color.RGBA{
		R: roundedChannel(fill.R, border.R, inner, ring) + uint8((uint32(background.R)*remaining+127)/255),
		G: roundedChannel(fill.G, border.G, inner, ring) + uint8((uint32(background.G)*remaining+127)/255),
		B: roundedChannel(fill.B, border.B, inner, ring) + uint8((uint32(background.B)*remaining+127)/255),
		A: alpha + uint8((uint32(background.A)*remaining+127)/255),
	}
}

func roundedChannel(fill, border uint8, inner, ring int) uint8 {
	return uint8((int(fill)*inner + int(border)*ring + roundedCoverageFull/2) / roundedCoverageFull)
}
