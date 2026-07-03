package ui

import "toolkit/styles"

// NewStyle creates a style descriptor with the given options.
func NewStyle(opts ...styles.Option) styles.Descriptor {
	return styles.New(opts...)
}

// Background sets the background color.
func Background(c styles.Color) styles.Option {
	return styles.WithBackground(c)
}

// Foreground sets the foreground color.
func Foreground(c styles.Color) styles.Option {
	return styles.WithForeground(c)
}

// Opacity sets the opacity (0.0–1.0).
func Opacity(o float64) styles.Option {
	return styles.WithOpacity(o)
}

// Size sets width and height.
func Size(w, h float64) styles.Option {
	return styles.WithSize(w, h)
}

// Padding sets uniform padding.
func Padding(p float64) styles.Option {
	return styles.WithPadding(p)
}

// PaddingTRBL sets padding per side in clockwise order (top, right, bottom, left).
func PaddingTRBL(top, right, bottom, left float64) styles.Option {
	return styles.WithPaddingTRBL(top, right, bottom, left)
}

// Margin sets uniform margin.
func Margin(m float64) styles.Option {
	return styles.WithMargin(m)
}

// Border sets a uniform border.
func Border(c styles.Color, width float64) styles.Option {
	return styles.WithBorder(c, width)
}

// Radius sets a uniform corner radius.
func Radius(r float64) styles.Option {
	return styles.WithRadius(r)
}

// LinearGradient sets a linear background gradient with evenly spaced color stops.
func LinearGradient(direction styles.GradientDirection, colors ...styles.Color) styles.Option {
	return styles.WithLinearGradient(direction, colors...)
}

// Gradient sets a two-stop top-to-bottom background gradient.
func Gradient(from, to styles.Color) styles.Option {
	return styles.WithVerticalGradient(from, to)
}

// Shadow sets a deterministic soft drop shadow.
func Shadow(offsetX, offsetY, blur float64, c styles.Color) styles.Option {
	return styles.WithShadow(offsetX, offsetY, blur, c)
}

// FontName sets the font family name.
func FontName(name string) styles.Option {
	return styles.FontName(name)
}

// FontSize sets the font size in pixels.
func FontSize(size float64) styles.Option {
	return styles.FontSize(size)
}

// TextWrap sets the text wrapping mode.
func TextWrap(w styles.TextWrap) styles.Option {
	return styles.WithTextWrap(w)
}

// Bold is a FontWeight option for bold text.
func Bold(desc *styles.Descriptor) {
	desc.FontWeight = styles.FontWeightBold
}

// RGB creates a fully opaque color from r, g, b components (0-255).
func RGB(r, g, b uint8) styles.Color {
	return styles.NewColor(r, g, b, 255)
}

// RGBA creates a color from r, g, b, a components (0-255).
func RGBA(r, g, b, a uint8) styles.Color {
	return styles.NewColor(r, g, b, a)
}

// Extend creates a new descriptor that inherits all fields from base,
// then applies the given options on top. This replaces the old
// styles.WithParent(string) pattern with a value-based composition.
func Extend(base styles.Descriptor, opts ...styles.Option) styles.Descriptor {
	d := base
	// Reset Parent so base fields are copied, not referenced.
	d.Parent = ""
	for _, o := range opts {
		o(&d)
	}
	return d
}
