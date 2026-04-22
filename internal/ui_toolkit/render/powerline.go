package render

import (
	"image/color"

	"my_bar/internal/ui_toolkit/ui/components"
)

type PowerlineDirection int

const (
	PowerlineRight PowerlineDirection = iota
	PowerlineLeft
)

func DrawPowerlineSeparator(canvas *Canvas, x, barHeight, sepWidth int, leftColor, rightColor color.Color, direction PowerlineDirection) {
	if sepWidth <= 0 || barHeight <= 0 {
		return
	}

	switch direction {
	case PowerlineRight:
		canvas.DrawTriangle(
			x, 0,
			x, barHeight,
			x+sepWidth, barHeight/2,
			leftColor,
		)
		if rightColor != nil {
			canvas.DrawTriangle(
				x, 0,
				x+sepWidth, barHeight/2,
				x+sepWidth, 0,
				rightColor,
			)
			canvas.DrawTriangle(
				x, barHeight,
				x+sepWidth, barHeight/2,
				x+sepWidth, barHeight,
				rightColor,
			)
		}
	case PowerlineLeft:
		canvas.DrawTriangle(
			x+sepWidth, 0,
			x+sepWidth, barHeight,
			x, barHeight/2,
			leftColor,
		)
		if rightColor != nil {
			canvas.DrawTriangle(
				x+sepWidth, 0,
				x, barHeight/2,
				x, 0,
				rightColor,
			)
			canvas.DrawTriangle(
				x+sepWidth, barHeight,
				x, barHeight/2,
				x, barHeight,
				rightColor,
			)
		}
	}
}

func ColorFromModuleColor(c *components.RenderColor) color.RGBA {
	if c == nil {
		return mustRGBAFromHex("#00000000")
	}
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}
