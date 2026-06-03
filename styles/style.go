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

// ResolvedStyle is a fully computed style ready for rendering.
// Renderers consume resolved styles; they do not build them.
// Resolved fields are filled from the Descriptor and its parent chain.
type ResolvedStyle struct {
	Descriptor
}

// Option is a functional style builder option.
type Option func(*Descriptor)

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

	// Font properties. Zero values inherit from parent.
	FontFamily string
	FontSize   float64
	FontWeight FontWeight
	FontStyle  FontStyle

	// Parent is the ID of another style to inherit from.
	// Zero-value fields in this descriptor are filled from the parent
	// (recursively) during Registry.Resolve.
	Parent ID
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

// WithMargin sets uniform margin.
func WithMargin(m float64) Option {
	return func(d *Descriptor) {
		d.Margin = [4]float64{m, m, m, m}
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

// WithParent sets the parent style ID for inheritance.
// Zero-valued fields in this descriptor are filled from the parent
// (recursively) during Registry.Resolve.
func WithParent(parentID ID) Option {
	return func(d *Descriptor) { d.Parent = parentID }
}
