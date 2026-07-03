package styles

// ID is a reference to a resolved style set.
type ID string

// FontWeight is a font weight enumeration.
// Zero means "inherit from parent".
type FontWeight uint8

const (
	FontWeightNormal FontWeight = 4 // corresponds to CSS 400
	FontWeightBold   FontWeight = 7 // corresponds to CSS 700
)

// FontStyle is a font style enumeration.
// Zero value means "inherit from parent"; FontStyleNormal is the explicit normal.
type FontStyle uint8

const (
	FontStyleNormal FontStyle = 1 + iota
	FontStyleItalic
)

// TextWrap is a text wrapping mode.
// Zero means "inherit from parent"; TextWrapNoWrap is the default renderer behavior.
type TextWrap uint8

const (
	TextWrapInherit TextWrap = iota
	TextWrapNoWrap
	TextWrapWrap
)

// ResolvedStyle is a fully computed style ready for rendering.
// Renderers consume resolved styles; they do not build them.
// Resolved fields are filled from the Descriptor and its parent chain.
type ResolvedStyle struct {
	Descriptor
}

// Option is a functional style builder option.
type Option func(*Descriptor)

// Border describes a uniform border.
type Border struct {
	Color Color
	Width float64
}

// IsZero reports whether b has no visible border settings.
func (b Border) IsZero() bool {
	return b == Border{}
}

// GradientDirection describes the axis used to interpolate a background gradient.
type GradientDirection uint8

const (
	// GradientDown interpolates from top to bottom.
	GradientDown GradientDirection = iota
	// GradientRight interpolates from left to right.
	GradientRight
	// GradientUp interpolates from bottom to top.
	GradientUp
	// GradientLeft interpolates from right to left.
	GradientLeft
)

// GradientStop describes one color stop in a linear gradient.
type GradientStop struct {
	Color  Color
	Offset float64
}

// Gradient describes a linear background gradient.
type Gradient struct {
	From      Color
	To        Color
	Direction GradientDirection
	Stops     []GradientStop
	Enabled   bool
}

// IsZero reports whether g has no gradient settings.
func (g Gradient) IsZero() bool {
	return !g.Enabled
}

// Shadow describes a deterministic soft drop shadow.
type Shadow struct {
	OffsetX float64
	OffsetY float64
	Blur    float64
	Color   Color
}

// IsZero reports whether s has no visible shadow settings.
func (s Shadow) IsZero() bool {
	_, _, _, a := s.Color.RGBA()
	return s == Shadow{} || a == 0
}

// Descriptor describes a complete style before resolution.
// Zero-valued fields are inherited from the parent Descriptor
// during Registry.Resolve (walking the Parent chain).
type Descriptor struct {
	Background Color
	Foreground Color
	Opacity    float64
	Width      float64
	Height     float64
	Padding    [4]float64 // top, right, bottom, left
	Margin     [4]float64
	Border     Border
	Radius     float64
	Gradient   Gradient
	Shadow     Shadow

	// Font properties. Zero values inherit from parent.
	FontFamily string
	FontSize   float64
	FontWeight FontWeight
	FontStyle  FontStyle

	// Text layout properties. Zero values inherit from parent.
	TextWrap TextWrap

	// Parent is the ID of another style to inherit from.
	// Zero-value fields in this descriptor are filled from the parent
	// (recursively) during Registry.Resolve.
	Parent ID
}

// IsZero reports whether d has no fields set.
func (d Descriptor) IsZero() bool {
	return d.Background == (Color{}) &&
		d.Foreground == (Color{}) &&
		d.Opacity == 0 &&
		d.Width == 0 &&
		d.Height == 0 &&
		d.Padding == [4]float64{} &&
		d.Margin == [4]float64{} &&
		d.Border == (Border{}) &&
		d.Radius == 0 &&
		d.Gradient.IsZero() &&
		d.Shadow == (Shadow{}) &&
		d.FontFamily == "" &&
		d.FontSize == 0 &&
		d.FontWeight == 0 &&
		d.FontStyle == 0 &&
		d.TextWrap == 0 &&
		d.Parent == ""
}

// New creates a Descriptor with the given options.
func New(opts ...Option) Descriptor {
	d := Descriptor{
		Opacity:    1.0,
		FontWeight: FontWeightNormal,
		FontStyle:  FontStyleNormal,
	}
	for _, o := range opts {
		o(&d)
	}
	return d
}

// WithBackground sets the background color.
func WithBackground(c Color) Option {
	return func(d *Descriptor) { d.Background = c }
}

// WithForeground sets the foreground color.
func WithForeground(c Color) Option {
	return func(d *Descriptor) { d.Foreground = c }
}

// WithOpacity sets the opacity (0.0–1.0).
func WithOpacity(o float64) Option {
	return func(d *Descriptor) { d.Opacity = o }
}

// WithSize sets width and height.
func WithSize(w, h float64) Option {
	return func(d *Descriptor) {
		d.Width = w
		d.Height = h
	}
}

// WithPadding sets uniform padding.
func WithPadding(p float64) Option {
	return func(d *Descriptor) {
		d.Padding = [4]float64{p, p, p, p}
	}
}

// WithPaddingTRBL sets padding per side in clockwise order (top, right, bottom, left).
func WithPaddingTRBL(top, right, bottom, left float64) Option {
	return func(d *Descriptor) {
		d.Padding = [4]float64{top, right, bottom, left}
	}
}

// WithMargin sets uniform margin.
func WithMargin(m float64) Option {
	return func(d *Descriptor) {
		d.Margin = [4]float64{m, m, m, m}
	}
}

// WithBorder sets a uniform border.
func WithBorder(c Color, width float64) Option {
	return func(d *Descriptor) {
		d.Border = Border{Color: c, Width: width}
	}
}

// WithRadius sets a uniform corner radius in pixels.
func WithRadius(radius float64) Option {
	return func(d *Descriptor) { d.Radius = radius }
}

// WithLinearGradient sets a linear background gradient with evenly spaced color stops.
func WithLinearGradient(direction GradientDirection, colors ...Color) Option {
	return func(d *Descriptor) {
		d.Gradient = newLinearGradient(direction, colors...)
	}
}

// WithVerticalGradient sets a two-stop top-to-bottom background gradient.
func WithVerticalGradient(from, to Color) Option {
	return WithLinearGradient(GradientDown, from, to)
}

func newLinearGradient(direction GradientDirection, colors ...Color) Gradient {
	if len(colors) == 0 {
		return Gradient{}
	}
	if len(colors) == 1 {
		colors = []Color{colors[0], colors[0]}
	}
	stops := make([]GradientStop, len(colors))
	last := len(colors) - 1
	for i, color := range colors {
		stops[i] = GradientStop{Color: color, Offset: float64(i) / float64(last)}
	}
	return Gradient{
		From:      colors[0],
		To:        colors[last],
		Direction: direction,
		Stops:     stops,
		Enabled:   true,
	}
}

// WithShadow sets a deterministic soft drop shadow.
func WithShadow(offsetX, offsetY, blur float64, c Color) Option {
	return func(d *Descriptor) {
		d.Shadow = Shadow{OffsetX: offsetX, OffsetY: offsetY, Blur: blur, Color: c}
	}
}

// FontName sets the font family name.
func FontName(name string) Option {
	return func(d *Descriptor) { d.FontFamily = name }
}

// FontSize sets the font size in pixels.
func FontSize(size float64) Option {
	return func(d *Descriptor) { d.FontSize = size }
}

// WithFontWeight sets the font weight.
func WithFontWeight(w FontWeight) Option {
	return func(d *Descriptor) { d.FontWeight = w }
}

// WithFontStyle sets the font style.
func WithFontStyle(s FontStyle) Option {
	return func(d *Descriptor) { d.FontStyle = s }
}

// WithTextWrap sets the text wrapping mode.
func WithTextWrap(w TextWrap) Option {
	return func(d *Descriptor) { d.TextWrap = w }
}

// WithParent sets the parent style ID for inheritance.
// Zero-valued fields in this descriptor are filled from the parent
// (recursively) during Registry.Resolve.
func WithParent(parentID ID) Option {
	return func(d *Descriptor) { d.Parent = parentID }
}
