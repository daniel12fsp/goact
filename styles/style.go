package styles

// ID is a reference to a resolved style set.
type ID string

// ResolvedStyle is a fully computed style ready for rendering.
// Renderers consume resolved styles; they do not build them.
type ResolvedStyle struct {
	Descriptor
}

// Option is a functional style builder option.
type Option func(*Descriptor)

// Descriptor describes a complete style before resolution.
type Descriptor struct {
	Background Color
	Foreground Color
	Opacity    float64
	Width      float64
	Height     float64
	Padding    [4]float64 // top, right, bottom, left
	Margin     [4]float64
}

// New creates a Descriptor with the given options.
func New(opts ...Option) Descriptor {
	d := Descriptor{
		Opacity: 1.0,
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
