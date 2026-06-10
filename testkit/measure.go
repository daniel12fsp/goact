package testkit

import (
	"fmt"
	"math"
	"strings"

	"toolkit/font"
	"toolkit/layout"
)

// BitmapTextMeasurer computes deterministic intrinsic measurements for text
// using the toolkit monospace bitmap font (8x8 glyphs, font.Metrics with
// Ascent=6, Descent=2, Height=8, LineHeight=10).
//
// This avoids any dependency on platform font renderers, system fonts, or
// headless renderers, making all text measurement fully deterministic in tests.
type BitmapTextMeasurer struct {
	face font.Face
}

// NewBitmapTextMeasurer creates a BitmapTextMeasurer that uses the bitmap
// font provider at the given pixel size (size may be any value, the bitmap
// glyphs are fixed at 8x8).
//
// Returns an error if the bitmap font provider cannot load the font.
func NewBitmapTextMeasurer(size float64) (*BitmapTextMeasurer, error) {
	p := font.BitmapProvider()
	face, err := p.Face("bitmap", size)
	if err != nil {
		return nil, fmt.Errorf("testkit: cannot create BitmapTextMeasurer: %w", err)
	}
	return &BitmapTextMeasurer{face: face}, nil
}

// MustNewBitmapTextMeasurer is like NewBitmapTextMeasurer but panics on error.
// Use in test helpers and one-off setups where failure is fatal.
func MustNewBitmapTextMeasurer(size float64) *BitmapTextMeasurer {
	m, err := NewBitmapTextMeasurer(size)
	if err != nil {
		panic(fmt.Sprintf("testkit: MustNewBitmapTextMeasurer: %v", err))
	}
	return m
}

// MeasureText computes intrinsic measurements for a text string using the
// bitmap font. Each glyph is 8 pixels wide with 8-pixel advance.
// LineHeight is 10 pixels per line. Multi-line strings (with \n) are
// measured across the longest line.
func (m *BitmapTextMeasurer) MeasureText(text string) layout.IntrinsicMeasurement {
	if text == "" {
		return layout.IntrinsicMeasurement{
			HasBaseline: true,
		}
	}

	metrics := m.face.Metrics()
	glyphAdvance := 8 // bitmap font has fixed advance
	lineHeight := float64(metrics.LineHeight)

	lines := strings.Split(text, "\n")
	maxLineChars := 0
	for _, line := range lines {
		if len([]rune(line)) > maxLineChars {
			maxLineChars = len([]rune(line))
		}
	}
	numLines := len(lines)

	prefW := float64(maxLineChars) * float64(glyphAdvance)
	prefH := float64(numLines) * lineHeight
	minW := float64(glyphAdvance) // single character minimum
	minH := lineHeight
	maxW := prefW
	maxH := prefH
	baseline := float64(metrics.Ascent)

	return layout.IntrinsicMeasurement{
		PreferredWidth:   prefW,
		PreferredHeight:  prefH,
		MinContentWidth:  minW,
		MinContentHeight: minH,
		MaxContentWidth:  maxW,
		MaxContentHeight: maxH,
		FirstBaseline:    baseline,
		HasBaseline:      true,
	}
}

// MeasureImage returns an error because the BitmapTextMeasurer does not
// measure images. Use a dedicated image measurer for image nodes.
func (m *BitmapTextMeasurer) MeasureImage(source string) (layout.IntrinsicMeasurement, error) {
	return layout.IntrinsicMeasurement{}, fmt.Errorf("testkit: BitmapTextMeasurer does not measure images (source: %q)", source)
}

// MeasureCustom returns an error because the BitmapTextMeasurer does not
// support custom node payloads. Use a custom measurer for payloads.
func (m *BitmapTextMeasurer) MeasureCustom(payload interface{}) (layout.IntrinsicMeasurement, error) {
	return layout.IntrinsicMeasurement{}, fmt.Errorf("testkit: BitmapTextMeasurer does not measure custom payloads (type: %T)", payload)
}

// compile-time check that BitmapTextMeasurer satisfies layout.Measurer.
var _ layout.Measurer = (*BitmapTextMeasurer)(nil)

// NewImageMeasurer returns a layout.Measurer that measures images by
// returning their known dimensions. This is a deterministic fake for testing.
//
// The registry map maps image source strings to (width, height) pairs.
// An empty or nil registry returns ErrMissingImageProvider for any source.
func NewImageMeasurer(registry map[string][2]int) *ImageMeasurer {
	r := registry
	if r == nil {
		r = make(map[string][2]int)
	}
	return &ImageMeasurer{registry: r}
}

// ImageMeasurer provides deterministic image measurements from a
// pre-configured registry of known image dimensions.
type ImageMeasurer struct {
	registry map[string][2]int
}

// MeasureText returns an error; ImageMeasurer does not measure text.
func (im *ImageMeasurer) MeasureText(text string) layout.IntrinsicMeasurement {
	return layout.IntrinsicMeasurement{}
}

// MeasureImage returns the intrinsic measurement for the given image source
// from the registry. Returns ErrMissingImageProvider if the source is unknown.
func (im *ImageMeasurer) MeasureImage(source string) (layout.IntrinsicMeasurement, error) {
	dims, ok := im.registry[source]
	if !ok {
		return layout.IntrinsicMeasurement{}, ErrMissingImageProvider(source)
	}
	w := float64(dims[0])
	h := float64(dims[1])
	return layout.IntrinsicMeasurement{
		PreferredWidth:   w,
		PreferredHeight:  h,
		MinContentWidth:  math.Min(w, 1),
		MinContentHeight: math.Min(h, 1),
		MaxContentWidth:  w,
		MaxContentHeight: h,
		FirstBaseline:    0,
		HasBaseline:      false,
	}, nil
}

// MeasureCustom returns an error; ImageMeasurer does not measure custom payloads.
func (im *ImageMeasurer) MeasureCustom(payload interface{}) (layout.IntrinsicMeasurement, error) {
	return layout.IntrinsicMeasurement{}, fmt.Errorf("testkit: ImageMeasurer does not measure custom payloads (type: %T)", payload)
}

// compile-time check that ImageMeasurer satisfies layout.Measurer.
var _ layout.Measurer = (*ImageMeasurer)(nil)

// ErrMissingImageProvider is returned when an image node cannot be measured
// because no provider is available.
type ErrMissingImageProvider string

func (e ErrMissingImageProvider) Error() string {
	return fmt.Sprintf("testkit: missing image provider for source %q", string(e))
}
