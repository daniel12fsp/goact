package app

import (
	"math"
	"sort"
	"strings"
	"unicode"

	"toolkit/font"
)

const (
	barTextFontFamily = "Inter"
	barTextFontSize   = 12
)

var defaultTextMeasurer = newBarTextMeasurer(nil)

type textMeasurer interface {
	TextWidth(text string) float64
}

type fontTextMeasurer struct {
	face font.Face
}

func newBarTextMeasurer(provider font.Provider) textMeasurer {
	face := resolveBarFontFace(provider)
	return fontTextMeasurer{face: face}
}

func resolveBarFontFace(provider font.Provider) font.Face {
	if provider == nil {
		provider = font.BitmapProvider()
	}
	for _, family := range barFontCandidates(provider) {
		face, err := provider.Face(family, barTextFontSize)
		if err == nil && face != nil {
			return face
		}
	}
	face, err := font.BitmapProvider().Face("bitmap", barTextFontSize)
	if err != nil {
		return nil
	}
	return face
}

func barFontCandidates(provider font.Provider) []string {
	available := append([]string(nil), provider.Available()...)
	sort.Strings(available)
	byLower := make(map[string]string, len(available))
	for _, family := range available {
		key := strings.ToLower(strings.TrimSpace(family))
		if key != "" {
			byLower[key] = family
		}
	}

	candidates := make([]string, 0, 8)
	if actual, ok := byLower[strings.ToLower(barTextFontFamily)]; ok {
		candidates = append(candidates, actual)
	}
	for _, preferred := range []string{"roboto", "arial", "dejavu sans", "liberation sans", "helvetica", "noto sans", "bitmap"} {
		if actual, ok := byLower[preferred]; ok {
			candidates = append(candidates, actual)
		}
	}
	if len(candidates) == 0 {
		candidates = append(candidates, available...)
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

func (m fontTextMeasurer) TextWidth(text string) float64 {
	if m.face == nil || text == "" {
		return 0
	}
	width := 0
	var prev rune
	for _, r := range text {
		advance := glyphAdvance(m.face, r)
		if prev != 0 {
			advance += m.face.Kerning(prev, r)
		}
		if advance < 1 {
			advance = 1
		}
		width += advance
		prev = r
	}
	return float64(width)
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
