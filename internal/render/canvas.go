package render

import (
	"image"
	"image/color"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

type ClickRegion struct {
	Bounds     image.Rectangle
	Action     interface{}
	X          int
	Y          int
	Width      int
	Height     int
	ModuleName string
	Tooltip    string
}

type Canvas struct {
	img          *image.RGBA
	fonts        *FontManager
	clickRegions []ClickRegion
	width        int
	height       int
}

func NewCanvas(width, height int, fonts *FontManager) *Canvas {
	return &Canvas{
		img:          image.NewRGBA(image.Rect(0, 0, width, height)),
		fonts:        fonts,
		clickRegions: make([]ClickRegion, 0),
		width:        width,
		height:       height,
	}
}

func (c *Canvas) Clear(bg color.Color) {
	bounds := c.img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c.img.Set(x, y, bg)
		}
	}
}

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

func (c *Canvas) SetClickRegion(bounds image.Rectangle, action interface{}) {
	c.clickRegions = append(c.clickRegions, ClickRegion{
		Bounds: bounds,
		Action: action,
		X:      bounds.Min.X,
		Y:      bounds.Min.Y,
		Width:  bounds.Dx(),
		Height: bounds.Dy(),
	})
}

func (c *Canvas) GetClickRegions() []ClickRegion {
	return c.clickRegions
}

func (c *Canvas) ClearClickRegions() {
	c.clickRegions = c.clickRegions[:0]
}

func (c *Canvas) Image() *image.RGBA {
	return c.img
}

func (c *Canvas) Width() int {
	return c.width
}

func (c *Canvas) Height() int {
	return c.height
}

func (c *Canvas) DrawFilledRect(x, y, w, h int, col color.Color) {
	c.DrawRect(x, y, w, h, col)
}

func (c *Canvas) DrawBorderedRect(x, y, w, h int, fillColor, borderColor color.Color, borderWidth int) {
	c.DrawRect(x, y, w, h, fillColor)
	for i := 0; i < borderWidth; i++ {
		c.DrawHLine(x, y+i, w, borderColor)
		c.DrawHLine(x, y+h-1-i, w, borderColor)
		c.DrawVLine(x+i, y, h, borderColor)
		c.DrawVLine(x+w-1-i, y, h, borderColor)
	}
}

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
