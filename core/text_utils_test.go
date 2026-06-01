package core

import (
	"testing"
)

func TestClosestRuneOffset(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		xPx      float64
		text     string
		advances []float64
		want     int
	}{
		{"empty text", 10, "", nil, 0},
		{"nil advances with xPx > 0 returns len", 10, "hello", nil, 5},
		{"negative x returns 0", -5, "hello", []float64{10, 10, 10, 10, 10}, 0},
		{"zero x returns 0", 0, "hello", []float64{10, 10, 10, 10, 10}, 0},
		{"left edge of first char", 4, "ab", []float64{10, 10}, 0},
		{"midpoint of first char", 5, "ab", []float64{10, 10}, 1},
		{"right half of first char", 8, "ab", []float64{10, 10}, 1},
		{"start of second char", 10, "ab", []float64{10, 10}, 1},
		{"midpoint of second char", 15, "ab", []float64{10, 10}, 2},
		{"past end returns len", 25, "ab", []float64{10, 10}, 2},
		{"empty advances with xPx > 0 returns len", 20, "test", []float64{}, 4},
		{"advances shorter than text", 25, "abc", []float64{10, 10}, 2},
		{"unequal advances", 3, "ab", []float64{4, 12}, 1},
		{"between unequal advances", 6, "ab", []float64{4, 12}, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ClosestRuneOffset(tt.xPx, tt.text, tt.advances)
			if got != tt.want {
				t.Errorf("ClosestRuneOffset(%v, %q, %v) = %d, want %d",
					tt.xPx, tt.text, tt.advances, got, tt.want)
			}
		})
	}
}

func TestWordBoundaryAt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		runes []rune
		pos   int
		want  int
	}{
		{"empty", []rune(""), 0, 0},
		{"pos 0", []rune("abc"), 0, 0},
		{"middle of word", []rune("abc"), 1, 0},
		{"end of word", []rune("abc"), 3, 0},
		{"past end", []rune("abc"), 5, 0},
		{"after space", []rune("hello world"), 6, 6},
		{"middle of second word", []rune("hello world"), 8, 6},
		{"word after punctuation", []rune("a,b"), 2, 2}, // ',' is boundary, 'b' starts at pos 2
		{"underscore is word char", []rune("a_b"), 2, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := WordBoundaryAt(tt.runes, tt.pos)
			if got != tt.want {
				t.Errorf("WordBoundaryAt(%v, %d) = %d, want %d",
					tt.runes, tt.pos, got, tt.want)
			}
		})
	}
}

func TestWordBoundaryEnd(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		runes []rune
		pos   int
		want  int
	}{
		{"empty", []rune(""), 0, 0},
		{"pos 0", []rune("abc"), 0, 3},
		{"middle of word", []rune("abc"), 1, 3},
		{"end of word", []rune("abc"), 3, 3},
		{"two words start", []rune("hello world"), 0, 5},
		{"space", []rune("hello world"), 5, 5},
		{"second word start", []rune("hello world"), 6, 11},
		{"second word middle", []rune("hello world"), 8, 11},
		{"past end", []rune("abc"), 5, 3},
		{"negative pos", []rune("abc"), -1, 3},
		{"underscore", []rune("a_b"), 1, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := WordBoundaryEnd(tt.runes, tt.pos)
			if got != tt.want {
				t.Errorf("WordBoundaryEnd(%v, %d) = %d, want %d",
					tt.runes, tt.pos, got, tt.want)
			}
		})
	}
}

func TestClosestRuneOffsetNilAdvancesFallback(t *testing.T) {
	t.Parallel()

	// xPx > 0 with nil advances → len(runes).
	if got := ClosestRuneOffset(10, "hello", nil); got != 5 {
		t.Errorf("ClosestRuneOffset(10, hello, nil) = %d, want 5", got)
	}

	// xPx <= 0 with nil advances → 0 (unchanged).
	if got := ClosestRuneOffset(0, "hello", nil); got != 0 {
		t.Errorf("ClosestRuneOffset(0, hello, nil) = %d, want 0", got)
	}
	if got := ClosestRuneOffset(-5, "hello", nil); got != 0 {
		t.Errorf("ClosestRuneOffset(-5, hello, nil) = %d, want 0", got)
	}

	// xPx > 0 with empty advances → len(runes).
	if got := ClosestRuneOffset(20, "test", []float64{}); got != 4 {
		t.Errorf("ClosestRuneOffset(20, test, []) = %d, want 4", got)
	}

	// xPx <= 0 with empty advances → 0.
	if got := ClosestRuneOffset(0, "test", []float64{}); got != 0 {
		t.Errorf("ClosestRuneOffset(0, test, []) = %d, want 0", got)
	}

	// Empty text, nil advances: xPx > 0 → 0 (len of empty).
	if got := ClosestRuneOffset(10, "", nil); got != 0 {
		t.Errorf("ClosestRuneOffset(10, \"\", nil) = %d, want 0", got)
	}
}
