// Package font defines core font contracts, metrics, and glyph types.
//
// Architecture notes:
//   - Contracts live in this package (core-like, but not in core/ to avoid
//     circular deps and to keep toolkits separable).
//   - Providers are injected via adapters; bitmap.go provides a minimal
//     deterministic provider for testing.
//   - Rendering is separate: this package has no drawing code.
package font

// GlyphID identifies a specific glyph in a font face.
type GlyphID rune

// Metrics describes font-level typographic metrics in pixels.
// All values are relative to the font's nominal size.
type Metrics struct {
	// Ascent is the distance from the baseline to the top of ascenders.
	Ascent int

	// Descent is the distance from the baseline to the bottom of descenders
	// (positive value).
	Descent int

	// Height is the total bounding height (Ascent + Descent + internal leading).
	Height int

	// LineHeight is the full line height including external leading.
	LineHeight int

	// XHeight is the height of the lowercase 'x' (x-height).
	XHeight int

	// CapHeight is the height of uppercase letters.
	CapHeight int
}

// Glyph holds metrics and bitmap data for a single glyph.
//
// Bitmap data is 8-bit alpha per pixel, row-major, Width×Height bytes with
// no padding. 0xFF represents fully opaque; 0x00 represents transparent.
type Glyph struct {
	// ID is the rune this glyph represents.
	ID GlyphID

	// Width and Height are the dimensions of the glyph bitmap in pixels.
	Width  int
	Height int

	// BearingX is the horizontal offset from the origin to the bitmap start.
	BearingX int

	// BearingY is the vertical offset from the baseline to the bitmap top.
	BearingY int

	// Advance is the horizontal distance to the next glyph origin.
	Advance int

	// Pixels is the 1-bit-per-pixel bitmap data, row-major, each row padded.
	Pixels []byte
}

// Face represents a loaded font face that can provide glyphs and metrics.
type Face interface {
	// Metrics returns the font face's global typographic metrics.
	Metrics() Metrics

	// Glyph returns the glyph data for the given rune.
	// Returns nil if the glyph is not supported.
	Glyph(r rune) *Glyph

	// Kerning returns the horizontal kerning adjustment between two runes.
	Kerning(prev, next rune) int

	// Name returns the font family name.
	Name() string

	// Size returns the nominal pixel size at which this face was loaded.
	Size() float64
}

// Provider loads font faces by name and size.
type Provider interface {
	// Face loads a font face by family name at the given pixel size.
	// Returns an error if the font is not available.
	Face(name string, size float64) (Face, error)

	// Available returns the list of font family names this provider can load.
	Available() []string
}
