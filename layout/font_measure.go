// Package layout provides deterministic flex layout.
package layout

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"

	"toolkit/font"
)

const (
	defaultFontFamily = "Inter"
	defaultFontSize   = 12
)

// FontMeasurer computes intrinsic sizes and glyph advances from a font provider.
type FontMeasurer struct {
	provider  font.Provider
	faceCache map[string]font.Face // key: "family:size"
}

// NewFontMeasurer creates a FontMeasurer backed by the given font provider.
func NewFontMeasurer(provider font.Provider) *FontMeasurer {
	if provider == nil {
		provider = font.BitmapProvider()
	}
	return &FontMeasurer{
		provider:  provider,
		faceCache: make(map[string]font.Face),
	}
}

// MeasureText returns intrinsic measurements for the given text string.
func (m *FontMeasurer) MeasureText(text string) IntrinsicMeasurement {
	if text == "" {
		return IntrinsicMeasurement{HasBaseline: true}
	}
	face := m.resolveFace(defaultFontFamily, defaultFontSize)
	if face == nil {
		return IntrinsicMeasurement{}
	}

	lines := strings.Split(text, "\n")
	metrics := face.Metrics()
	lineHeight := float64(metrics.LineHeight)
	if lineHeight <= 0 {
		lineHeight = 16
	}

	var maxLineWidth float64
	for _, line := range lines {
		w := measureLineWidth(face, line)
		if w > maxLineWidth {
			maxLineWidth = w
		}
	}

	prefH := float64(len(lines)) * lineHeight
	return IntrinsicMeasurement{
		PreferredWidth:   maxLineWidth,
		PreferredHeight:  prefH,
		MinContentWidth:  maxLineWidth,
		MinContentHeight: lineHeight,
		MaxContentWidth:  maxLineWidth,
		MaxContentHeight: prefH,
		FirstBaseline:    float64(metrics.Ascent),
		HasBaseline:      true,
	}
}

// MeasureImage returns an error; FontMeasurer does not measure images.
func (m *FontMeasurer) MeasureImage(source string) (IntrinsicMeasurement, error) {
	return IntrinsicMeasurement{}, fmt.Errorf("layout: font measurer does not measure images (source: %q)", source)
}

// MeasureCustom returns an error; FontMeasurer does not measure custom payloads.
func (m *FontMeasurer) MeasureCustom(payload interface{}) (IntrinsicMeasurement, error) {
	return IntrinsicMeasurement{}, fmt.Errorf("layout: font measurer does not measure custom payloads (type: %T)", payload)
}

// GlyphAdvances returns per-rune pixel advance widths for text.
// Returns nil when the face is unavailable.
func (m *FontMeasurer) GlyphAdvances(text string) []int {
	if text == "" {
		return nil
	}
	face := m.resolveFace(defaultFontFamily, defaultFontSize)
	if face == nil {
		return nil
	}
	return computeGlyphAdvances(face, text)
}

func (m *FontMeasurer) resolveFace(family string, size float64) font.Face {
	key := fmt.Sprintf("%s:%.1f", strings.ToLower(family), size)
	if f, ok := m.faceCache[key]; ok {
		return f
	}

	for _, candidate := range fontCandidates(m.provider, family) {
		face, err := m.provider.Face(candidate, size)
		if err == nil && face != nil {
			m.faceCache[key] = face
			return face
		}
	}
	face, err := font.BitmapProvider().Face("bitmap", size)
	if err != nil {
		return nil
	}
	m.faceCache[key] = face
	return face
}

func fontCandidates(provider font.Provider, preferred string) []string {
	available := append([]string(nil), provider.Available()...)
	sort.Strings(available)
	byLower := make(map[string]string, len(available))
	for _, family := range available {
		key := strings.ToLower(strings.TrimSpace(family))
		if key != "" {
			byLower[key] = family
		}
	}

	var candidates []string
	if actual, ok := byLower[strings.ToLower(preferred)]; ok {
		candidates = append(candidates, actual)
	}
	for _, fallback := range []string{"roboto", "arial", "dejavu sans", "liberation sans", "helvetica", "noto sans", "bitmap"} {
		if actual, ok := byLower[fallback]; ok {
			candidates = append(candidates, actual)
		}
	}
	if len(candidates) == 0 {
		candidates = available
	}
	return dedupeStrings(candidates)
}

func dedupeStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		key := strings.ToLower(strings.TrimSpace(value))
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, value)
	}
	return out
}

func measureLineWidth(face font.Face, text string) float64 {
	if face == nil || text == "" {
		return 0
	}
	return float64(sumAdvances(computeGlyphAdvances(face, text)))
}

func sumAdvances(adv []int) int {
	s := 0
	for _, a := range adv {
		s += a
	}
	return s
}

func computeGlyphAdvances(face font.Face, text string) []int {
	runes := []rune(text)
	adv := make([]int, len(runes))
	var prev rune
	for i, r := range runes {
		a := glyphAdvance(face, r)
		if prev != 0 {
			a += face.Kerning(prev, r)
		}
		if a < 1 {
			a = 1
		}
		adv[i] = a
		prev = r
	}
	return adv
}

func glyphAdvance(face font.Face, r rune) int {
	if glyph := face.Glyph(r); glyph != nil && glyph.Advance > 0 {
		return glyph.Advance
	}
	if r != unicode.ReplacementChar {
		if glyph := face.Glyph(unicode.ReplacementChar); glyph != nil && glyph.Advance > 0 {
			return glyph.Advance
		}
	}
	return int(math.Ceil(face.Size()))
}
