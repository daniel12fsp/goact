package render

import (
	"image"
	"image/color"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// ClickRegion describes an interactive region on the canvas, linking a pixel
// bounding box to a module and an event payload for click handling.
type ClickRegion struct {
	Bounds       image.Rectangle
	EventPayload string
	Interactive  bool
	X            int
	Y            int
	Width        int
	Height       int
	ModuleName   string
	Tooltip      string
}

// Canvas is a pixel buffer with drawing primitives. It accumulates click
// regions during rendering so the caller can retrieve them after compositing.
type Canvas struct {
	img          *image.RGBA
	fonts        FontManager
	clickRegions []ClickRegion
	width        int
	height       int
}

// NewCanvas creates an RGBA pixel buffer of the given size and attaches the
// provided FontManager for text measurement.
func NewCanvas(width, height int, fonts FontManager) *Canvas {
	return &Canvas{
		img:          image.NewRGBA(image.Rect(0, 0, width, height)),
		fonts:        fonts,
		clickRegions: make([]ClickRegion, 0),
		width:        width,
		height:       height,
	}
}

// Clear fills the entire canvas with the supplied background colour.
func (c *Canvas) Clear(bg color.Color) {
	bounds := c.img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c.img.Set(x, y, bg)
		}
	}
}

// DrawRect fills the axis-aligned rectangle (x, y, w, h) with col, clamping to canvas bounds.
func (c *Canvas) DrawRect(x, y, w, h int, col color.Color) {
	if x < 0 {
		w += x
		x = 0
	}
	if y < 0 {
		h += y
		y = 0
	}
	if x+w > c.width {
		w = c.width - x
	}
	if y+h > c.height {
		h = c.height - y
	}

	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			c.img.Set(x+dx, y+dy, col)
		}
	}
}

// DrawText renders text using the supplied font face and colour at (x, y).
func (c *Canvas) DrawText(x, y int, text string, face font.Face, col color.RGBA) error {
	d := &font.Drawer{
		Dst:  c.img,
		Src:  image.NewUniform(col),
		Face: face,
	}

	metrics := face.Metrics()
	ascent := metrics.Ascent.Ceil()

	d.Dot.X = fixed.I(x)
	d.Dot.Y = fixed.I(y + ascent)
	d.DrawString(text)

	return nil
}

// SetClickRegion appends a clickable region to the canvas. Consumers retrieve them
// via GetClickRegions after rendering.
func (c *Canvas) SetClickRegion(bounds image.Rectangle, moduleName string, payload string, interactive bool) {
	c.clickRegions = append(c.clickRegions, ClickRegion{
		Bounds:       bounds,
		EventPayload: payload,
		Interactive:  interactive,
		X:            bounds.Min.X,
		Y:            bounds.Min.Y,
		Width:        bounds.Dx(),
		Height:       bounds.Dy(),
		ModuleName:   moduleName,
	})
}

// GetClickRegions returns all click regions registered during the current render pass.
func (c *Canvas) GetClickRegions() []ClickRegion {
	return c.clickRegions
}

// ClearClickRegions discards all tracked click regions (but does not modify pixels).
func (c *Canvas) ClearClickRegions() {
	c.clickRegions = c.clickRegions[:0]
}

// Image returns a pointer to the underlying RGBA pixel buffer.
func (c *Canvas) Image() *image.RGBA {
	return c.img
}

// Width returns the canvas width in pixels.
func (c *Canvas) Width() int {
	return c.width
}

// Height returns the canvas height in pixels.
func (c *Canvas) Height() int {
	return c.height
}

// DrawFilledRect is a convenience alias for DrawRect.
func (c *Canvas) DrawFilledRect(x, y, w, h int, col color.Color) {
	c.DrawRect(x, y, w, h, col)
}

// DrawBorderedRect draws a filled rectangle with a solid border.
func (c *Canvas) DrawBorderedRect(x, y, w, h int, fillColor, borderColor color.Color, borderWidth int) {
	c.DrawRect(x, y, w, h, fillColor)
	for i := 0; i < borderWidth; i++ {
		c.DrawHLine(x, y+i, w, borderColor)
		c.DrawHLine(x, y+h-1-i, w, borderColor)
		c.DrawVLine(x+i, y, h, borderColor)
		c.DrawVLine(x+w-1-i, y, h, borderColor)
	}
}

// DrawHLine draws a horizontal line of the given length, clipping to the canvas.
func (c *Canvas) DrawHLine(x, y, w int, col color.Color) {
	if y < 0 || y >= c.height {
		return
	}
	for dx := 0; dx < w; dx++ {
		px := x + dx
		if px >= 0 && px < c.width {
			c.img.Set(px, y, col)
		}
	}
}

// DrawVLine draws a vertical line of the given length, clipping to the canvas.
func (c *Canvas) DrawVLine(x, y, h int, col color.Color) {
	if x < 0 || x >= c.width {
		return
	}
	for dy := 0; dy < h; dy++ {
		py := y + dy
		if py >= 0 && py < c.height {
			c.img.Set(x, py, col)
		}
	}
}

// DrawTriangle fills a triangle defined by three vertices, clipped to the canvas.
func (c *Canvas) DrawTriangle(x1, y1, x2, y2, x3, y3 int, col color.Color) {
	minY, maxY := triangleYBounds(y1, y2, y3, c.height)
	edges := [][4]int{{x1, y1, x2, y2}, {x2, y2, x3, y3}, {x3, y3, x1, y1}}

	for y := minY; y <= maxY; y++ {
		c.rasterizeScanline(y, edges, col)
	}
}

func triangleYBounds(y1, y2, y3, height int) (minY, maxY int) {
	minY = min3(y1, y2, y3)
	maxY = max3(y1, y2, y3)
	if minY < 0 {
		minY = 0
	}
	if maxY >= height {
		maxY = height - 1
	}
	return
}

func min3(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}

func max3(a, b, c int) int {
	if b > a {
		a = b
	}
	if c > a {
		a = c
	}
	return a
}

func (c *Canvas) rasterizeScanline(y int, edges [][4]int, col color.Color) {
	minX, maxX := edgeIntersectionSpan(y, edges, c.width)
	if minX >= maxX {
		return
	}
	c.drawSpan(minX, maxX, y, col)
}

func edgeIntersectionSpan(y int, edges [][4]int, canvasWidth int) (minX, maxX int) {
	minX = canvasWidth
	maxX = 0
	for _, edge := range edges {
		ex1, ey1, ex2, ey2 := edge[0], edge[1], edge[2], edge[3]
		if !edgeCrossesY(ey1, ey2, y) {
			continue
		}
		xIntersect := ex1 + (y-ey1)*(ex2-ex1)/(ey2-ey1)
		if xIntersect < minX {
			minX = xIntersect
		}
		if xIntersect > maxX {
			maxX = xIntersect
		}
	}
	if minX < 0 {
		minX = 0
	}
	if maxX >= canvasWidth {
		maxX = canvasWidth - 1
	}
	return
}

func edgeCrossesY(ey1, ey2, y int) bool {
	return (ey1 <= y && ey2 > y) || (ey2 <= y && ey1 > y)
}

func (c *Canvas) drawSpan(minX, maxX, y int, col color.Color) {
	for x := minX; x <= maxX; x++ {
		c.img.Set(x, y, col)
	}
}

// DrawRoundedRect draws a filled rectangle with radius-r rounded corners.
func (c *Canvas) DrawRoundedRect(x, y, w, h, r int, col color.Color) {
	if r > h/2 {
		r = h / 2
	}
	if r > w/2 {
		r = w / 2
	}
	if r < 0 {
		r = 0
	}

	c.DrawRect(x+r, y, w-2*r, h, col)
	c.DrawRect(x, y+r, w, h-2*r, col)

	c.fillCornerPixels(x, y, w, h, r, col)
}

// fillCornerPixels draws the four rounded-corner regions as filled quarter-circles.
func (c *Canvas) fillCornerPixels(x, y, w, h, r int, col color.Color) {
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy > r*r {
				continue
			}
			corners := [][2]int{
				{x + r + dx, y + r + dy},
				{x + w - r + dx, y + r + dy},
				{x + r + dx, y + h - r + dy},
				{x + w - r + dx, y + h - r + dy},
			}
			for _, corner := range corners {
				px, py := corner[0], corner[1]
				if c.contains(px, py) {
					c.img.Set(px, py, col)
				}
			}
		}
	}
}

// contains reports whether (px, py) lies within the canvas bounds.
func (c *Canvas) contains(px, py int) bool {
	return px >= 0 && px < c.width && py >= 0 && py < c.height
}

// DrawBorderedRoundedRect draws a filled rounded rectangle with a border of the
// specified width.
func (c *Canvas) DrawBorderedRoundedRect(x, y, w, h, r int, fill, border color.Color, borderWidth int) {
	if borderWidth <= 0 {
		c.DrawRoundedRect(x, y, w, h, r, fill)
		return
	}
	c.DrawRoundedRect(x, y, w, h, r, border)
	inset := min(borderWidth, min(w, h)/2)
	c.DrawRoundedRect(x+inset, y+inset, w-2*inset, h-2*inset, max(0, r-inset), fill)
}
