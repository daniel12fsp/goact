package font

import (
	"testing"
	"unicode"
)

func TestBitmapProviderAvailable(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	avail := p.Available()
	if len(avail) != 1 {
		t.Fatalf("expected 1 available font, got %d", len(avail))
	}
	if avail[0] != "bitmap" {
		t.Errorf("expected font name 'bitmap', got %q", avail[0])
	}
}

func TestBitmapProviderFaceSuccess(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	f, err := p.Face("bitmap", 12.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f == nil {
		t.Fatal("expected non-nil Face")
	}
}

func TestBitmapProviderFaceUnknownError(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	_, err := p.Face("nonexistent", 12.0)
	if err == nil {
		t.Fatal("expected error for unknown font")
	}
}

func TestBitmapFaceName(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	f, _ := p.Face("bitmap", 12.0)
	if got := f.Name(); got != "bitmap" {
		t.Errorf("expected Name()='bitmap', got %q", got)
	}
}

func TestBitmapFaceSize(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	f, _ := p.Face("bitmap", 14.5)
	if got := f.Size(); got != 14.5 {
		t.Errorf("expected Size()=14.5, got %f", got)
	}
}

func TestBitmapFaceZeroKerning(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	f, _ := p.Face("bitmap", 12.0)
	if k := f.Kerning('A', 'B'); k != 0 {
		t.Errorf("expected kerning 0, got %d", k)
	}
	if k := f.Kerning(' ', ' '); k != 0 {
		t.Errorf("expected kerning 0 for spaces, got %d", k)
	}
}

func TestBitmapMetricsGolden(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	f, _ := p.Face("bitmap", 12.0)
	m := f.Metrics()

	want := Metrics{
		Ascent:     6,
		Descent:    2,
		Height:     8,
		LineHeight: 10,
		XHeight:    4,
		CapHeight:  5,
	}

	if m != want {
		t.Errorf("Metrics mismatch:\n  got:  %+v\n  want: %+v", m, want)
	}
}

func TestBitmapGlyphSpace(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	f, _ := p.Face("bitmap", 12.0)

	g := f.Glyph(' ')
	if g == nil {
		t.Fatal("expected non-nil glyph for space")
	}
	if g.ID != GlyphID(' ') {
		t.Errorf("expected GlyphID ' ', got %d (%c)", g.ID, g.ID)
	}
	if g.Width != 8 {
		t.Errorf("expected Width 8, got %d", g.Width)
	}
	if g.Height != 8 {
		t.Errorf("expected Height 8, got %d", g.Height)
	}
	if g.Advance != 8 {
		t.Errorf("expected Advance 8, got %d", g.Advance)
	}
	if want := 64; len(g.Pixels) != want {
		t.Fatalf("expected %d pixels (8-bit alpha), got %d", want, len(g.Pixels))
	}
	// Space should be entirely empty.
	for i, b := range g.Pixels {
		if b != 0 {
			t.Errorf("space glyph pixel %d: expected 0x00, got 0x%02X", i, b)
		}
	}
}

// TestBitmapGlyphLetterA checks the 'A' glyph bitmap shape.
func TestBitmapGlyphLetterA(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	f, _ := p.Face("bitmap", 12.0)

	g := f.Glyph('A')
	if g == nil {
		t.Fatal("expected non-nil glyph for 'A'")
	}
	if want := 64; len(g.Pixels) != want {
		t.Fatalf("expected %d pixels (8-bit alpha), got %d", want, len(g.Pixels))
	}

	// Verify non-empty: 'A' should have at least 8 opaque pixels.
	opaque := 0
	for _, b := range g.Pixels {
		if b == 0xFF {
			opaque++
		}
	}
	if opaque < 8 {
		t.Errorf("expected at least 8 opaque pixels for 'A', got %d", opaque)
	}
	// Verify it's not all-opaque.
	transparent := 0
	for _, b := range g.Pixels {
		if b == 0x00 {
			transparent++
		}
	}
	if transparent == 0 {
		t.Error("expected some transparent pixels in 'A' glyph")
	}
}

// TestBitmapGlyphDigit0 checks the '0' glyph bitmap shape.
func TestBitmapGlyphDigit0(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	f, _ := p.Face("bitmap", 12.0)

	g := f.Glyph('0')
	if g == nil {
		t.Fatal("expected non-nil glyph for '0'")
	}
	if want := 64; len(g.Pixels) != want {
		t.Fatalf("expected %d pixels (8-bit alpha), got %d", want, len(g.Pixels))
	}
	// '0' should have some opaque and some transparent pixels.
	opaque := 0
	for _, b := range g.Pixels {
		if b == 0xFF {
			opaque++
		}
	}
	if opaque < 8 {
		t.Errorf("expected at least 8 opaque pixels for '0', got %d", opaque)
	}
}

func TestBitmapGlyphAllAsciiPrintable(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	f, _ := p.Face("bitmap", 12.0)

	for r := rune(0x20); r <= 0x7E; r++ {
		g := f.Glyph(r)
		if g == nil {
			t.Errorf("expected non-nil glyph for U+%04X (%c)", r, r)
			continue
		}
		if g.Width != 8 {
			t.Errorf("U+%04X (%c): expected Width 8, got %d", r, r, g.Width)
		}
		if g.Height != 8 {
			t.Errorf("U+%04X (%c): expected Height 8, got %d", r, r, g.Height)
		}
		if g.Advance != 8 {
			t.Errorf("U+%04X (%c): expected Advance 8, got %d", r, r, g.Advance)
		}
		if g.BearingX != 0 {
			t.Errorf("U+%04X (%c): expected BearingX 0, got %d", r, r, g.BearingX)
		}
		if g.BearingY != 6 {
			t.Errorf("U+%04X (%c): expected BearingY 6, got %d", r, r, g.BearingY)
		}
		if want := 64; len(g.Pixels) != want {
			t.Errorf("U+%04X (%c): expected %d pixel bytes (8-bit alpha), got %d", r, r, want, len(g.Pixels))
		}
	}
}

func TestBitmapGlyphNonASCII(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	f, _ := p.Face("bitmap", 12.0)

	// Should return notdef for non-ASCII runes.
	g := f.Glyph('é')
	if g == nil {
		t.Fatal("expected non-nil glyph for non-ASCII rune")
	}
	if rune(g.ID) != unicode.ReplacementChar {
		t.Errorf("expected ReplacementChar glyph, got U+%04X", g.ID)
	}
}

func TestBitmapGlyphBelowASCII(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	f, _ := p.Face("bitmap", 12.0)

	g := f.Glyph(0x01)
	if g == nil {
		t.Fatal("expected non-nil glyph for control rune")
	}
	if rune(g.ID) != unicode.ReplacementChar {
		t.Errorf("expected ReplacementChar glyph, got U+%04X", g.ID)
	}
}

func TestBitmapGlyphDelete(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	f, _ := p.Face("bitmap", 12.0)

	// 0x7F (DEL) is beyond ASCII printable range.
	g := f.Glyph(0x7F)
	if g == nil {
		t.Fatal("expected non-nil glyph for DEL")
	}
	if rune(g.ID) != unicode.ReplacementChar {
		t.Errorf("expected ReplacementChar glyph, got U+%04X", g.ID)
	}
}

// TestBitmapGlyphAllBearingFields verifies bearing fields for all printable
// ASCII glyphs are set to the expected golden values.
func TestBitmapGlyphAllBearingFields(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	f, _ := p.Face("bitmap", 12.0)

	for r := rune(0x20); r <= 0x7E; r++ {
		g := f.Glyph(r)
		if g == nil {
			t.Fatalf("unexpected nil glyph for U+%04X", r)
		}
		if g.BearingX != 0 {
			t.Errorf("U+%04X (%c): BearingX = %d, want 0", r, r, g.BearingX)
		}
		if g.BearingY != 6 {
			t.Errorf("U+%04X (%c): BearingY = %d, want 6", r, r, g.BearingY)
		}
	}
}

func TestBitmapGlyphNotdefBitmap(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	f, _ := p.Face("bitmap", 12.0)

	g := f.Glyph(unicode.ReplacementChar)
	if g == nil {
		t.Fatal("expected non-nil glyph for ReplacementChar")
	}
	if want := 64; len(g.Pixels) != want {
		t.Fatalf("expected %d pixels (8-bit alpha), got %d", want, len(g.Pixels))
	}

	// Notdef should be a frame (border) rectangle: row 0 all opaque,
	// rows 1-6 first and last pixel opaque, row 7 all opaque.
	// Row 0 (all opaque).
	for col := 0; col < 8; col++ {
		if g.Pixels[col] != 0xFF {
			t.Errorf("notdef row 0 col %d: expected 0xFF, got 0x%02X", col, g.Pixels[col])
		}
	}
	// Row 7 (all opaque).
	for col := 0; col < 8; col++ {
		idx := 7*8 + col
		if g.Pixels[idx] != 0xFF {
			t.Errorf("notdef row 7 col %d: expected 0xFF, got 0x%02X", col, g.Pixels[idx])
		}
	}
	// Rows 1-6: first and last pixel opaque, middle pixels transparent.
	for row := 1; row < 7; row++ {
		if g.Pixels[row*8+0] != 0xFF {
			t.Errorf("notdef row %d col 0: expected 0xFF, got 0x%02X", row, g.Pixels[row*8+0])
		}
		if g.Pixels[row*8+7] != 0xFF {
			t.Errorf("notdef row %d col 7: expected 0xFF, got 0x%02X", row, g.Pixels[row*8+7])
		}
		for col := 1; col < 7; col++ {
			if g.Pixels[row*8+col] != 0x00 {
				t.Errorf("notdef row %d col %d: expected 0x00, got 0x%02X", row, col, g.Pixels[row*8+col])
			}
		}
	}
}

// TestGlyphIDType ensures GlyphID is based on rune.
func TestGlyphIDType(t *testing.T) {
	t.Parallel()
	id := GlyphID('A')
	if int32(id) != 65 {
		t.Errorf("expected GlyphID('A') == 65, got %d", id)
	}
}

// TestMetricsZeroValues validates that a zero-value Metrics struct has
// all-zero fields.
func TestMetricsZeroValues(t *testing.T) {
	t.Parallel()
	var m Metrics
	if m.Ascent != 0 {
		t.Errorf("expected Ascent 0, got %d", m.Ascent)
	}
	if m.Descent != 0 {
		t.Errorf("expected Descent 0, got %d", m.Descent)
	}
	if m.Height != 0 {
		t.Errorf("expected Height 0, got %d", m.Height)
	}
	if m.LineHeight != 0 {
		t.Errorf("expected LineHeight 0, got %d", m.LineHeight)
	}
	if m.XHeight != 0 {
		t.Errorf("expected XHeight 0, got %d", m.XHeight)
	}
	if m.CapHeight != 0 {
		t.Errorf("expected CapHeight 0, got %d", m.CapHeight)
	}
}

// TestBitmapGlyphLowerA checks lowercase 'a' bitmap shape.
func TestBitmapGlyphLowerA(t *testing.T) {
	t.Parallel()
	p := BitmapProvider()
	f, _ := p.Face("bitmap", 12.0)

	g := f.Glyph('a')
	if g == nil {
		t.Fatal("expected non-nil glyph for 'a'")
	}
	if want := 64; len(g.Pixels) != want {
		t.Fatalf("expected %d pixels (8-bit alpha), got %d", want, len(g.Pixels))
	}
	// 'a' should have at least 8 opaque pixels.
	opaque := 0
	for _, b := range g.Pixels {
		if b == 0xFF {
			opaque++
		}
	}
	if opaque < 8 {
		t.Errorf("expected at least 8 opaque pixels for 'a', got %d", opaque)
	}
}
