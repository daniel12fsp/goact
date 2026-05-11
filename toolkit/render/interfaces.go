// Package render provides low-level canvas rendering for UI components.
// It draws render trees onto pixel buffers, handles font management, powerline
// separators, image composition, and text sanitization for safe display.
package render

import (
	"image"

	"golang.org/x/image/font"

	"toolkit/ui/components"
)

// CanvasRenderer renders render trees into images.
type CanvasRenderer interface {
	Theme() ThemeConfig
	SetTheme(theme ThemeConfig)
	MeasureNode(node *components.RenderNode) int
	MeasureNodeDimensions(node *components.RenderNode) (int, int)
	Image(trees []*components.RenderTree, width, height int, bg, fg *components.RenderColor, units []components.LayoutUnit) (*image.RGBA, []ClickRegion, error)
}

// FontManager manages font loading and measurement.
type FontManager interface {
	GetFace(size int) (font.Face, error)
	MeasureText(text string, size int) (width, height int, err error)
	Close() error
}

// DrawableImage wraps an image.Image for rendering.
type DrawableImage interface {
	Image() image.Image
}

// ImageProvider resolves image sources to drawable images.
type ImageProvider interface {
	GetImage(src string, size int) (DrawableImage, error)
}
