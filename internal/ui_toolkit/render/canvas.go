package render

import (
	"image"
	"image/color"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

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

//nolint:gocyclo // triangle rasterization handles clipping and edge intersections per scanline
func (c *Canvas) DrawTriangle(x1, y1, x2, y2, x3, y3 int, col color.Color) {
	minY := y1
	maxY := y1
	if y2 < minY {
		minY = y2
	}
	if y3 < minY {
		minY = y3
	}
	if y2 > maxY {
		maxY = y2
	}
	if y3 > maxY {
		maxY = y3
	}
	if minY < 0 {
		minY = 0
	}
	if maxY >= c.height {
		maxY = c.height - 1
	}

	for y := minY; y <= maxY; y++ {
		minX := c.width
		maxX := 0
		edges := [][4]int{{x1, y1, x2, y2}, {x2, y2, x3, y3}, {x3, y3, x1, y1}}
		for _, edge := range edges {
			ex1, ey1, ex2, ey2 := edge[0], edge[1], edge[2], edge[3]
			if (ey1 <= y && ey2 > y) || (ey2 <= y && ey1 > y) {
				xIntersect := ex1 + (y-ey1)*(ex2-ex1)/(ey2-ey1)
				if xIntersect < minX {
					minX = xIntersect
				}
				if xIntersect > maxX {
					maxX = xIntersect
				}
			}
		}
		if minX < maxX {
			if minX < 0 {
				minX = 0
			}
			if maxX >= c.width {
				maxX = c.width - 1
			}
			for x := minX; x <= maxX; x++ {
				c.img.Set(x, y, col)
			}
		}
	}
}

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

	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r {
				corners := [][2]int{
					{x + r + dx, y + r + dy},
					{x + w - r + dx, y + r + dy},
					{x + r + dx, y + h - r + dy},
					{x + w - r + dx, y + h - r + dy},
				}
				for _, corner := range corners {
					px, py := corner[0], corner[1]
					if px >= 0 && px < c.width && py >= 0 && py < c.height {
						c.img.Set(px, py, col)
					}
				}
			}
		}
	}
}

func (c *Canvas) DrawBorderedRoundedRect(x, y, w, h, r int, fill, border color.Color, borderWidth int) {
	c.DrawRoundedRect(x, y, w, h, r, fill)
	if borderWidth > 0 {
		for i := 0; i < borderWidth; i++ {
			c.DrawRoundedRect(x+i, y+i, w-2*i, h-2*i, r-i, border)
		}
	}
}
