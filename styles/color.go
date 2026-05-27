package styles

import "fmt"

// Color is an opaque RGBA color.
type Color struct {
	r, g, b, a uint8
}

// NewColor creates an opaque RGBA color.
func NewColor(r, g, b, a uint8) Color {
	return Color{r: r, g: g, b: b, a: a}
}

// String returns the CSS-style rgba() string.
func (c Color) String() string {
	return fmt.Sprintf("rgba(%d,%d,%d,%d)", c.r, c.g, c.b, c.a)
}

// RGBA returns the raw color components.
func (c Color) RGBA() (r, g, b, a uint8) {
	return c.r, c.g, c.b, c.a
}
