package core

import "unicode"

// ClosestRuneOffset returns the rune offset whose leading edge is closest
// to xPx. advances must be the per-rune glyph advance widths for text.
// Returns 0 for xPx <= 0. Returns len(runes) when advances is nil/empty
// and xPx > 0 (fallback: click past text goes to end). Returns len(runes)
// for xPx beyond total advance.
func ClosestRuneOffset(xPx float64, text string, advances []float64) int {
	runes := []rune(text)
	if xPx <= 0 {
		return 0
	}
	if len(advances) == 0 {
		return len(runes)
	}
	n := len(runes)
	if len(advances) < n {
		n = len(advances)
	}
	var cumulative float64
	for i := range advances[:n] {
		adv := advances[i]
		midpoint := cumulative + adv/2
		if xPx < midpoint {
			return i
		}
		cumulative += adv
	}
	return n
}

// WordBoundaryAt finds the start of the word at the given position.
// Walks backward to the first word character after a non-word character.
func WordBoundaryAt(runes []rune, pos int) int {
	n := len(runes)
	if n == 0 || pos <= 0 {
		return 0
	}
	if pos > n {
		pos = n
	}
	for pos > 0 && isWordChar(runes[pos-1]) {
		pos--
	}
	return pos
}

// WordBoundaryEnd finds the end of the word at the given position.
// Walks forward through contiguous word characters.
func WordBoundaryEnd(runes []rune, pos int) int {
	n := len(runes)
	if n == 0 || pos >= n {
		return n
	}
	if pos < 0 {
		pos = 0
	}
	for pos < n && isWordChar(runes[pos]) {
		pos++
	}
	return pos
}

// isWordChar returns true for letters, digits, and underscore.
func isWordChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// IntsToFloat64s converts a slice of ints to float64s. Returns nil for
// empty input, since nil is the sentinel for "advances unavailable" in
// ClosestRuneOffset.
func IntsToFloat64s(ints []int) []float64 {
	if len(ints) == 0 {
		return nil
	}
	out := make([]float64, len(ints))
	for i, v := range ints {
		out[i] = float64(v)
	}
	return out
}
