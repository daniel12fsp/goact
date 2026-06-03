package testkit

import (
	"errors"
	"testing"

	"toolkit/layout"
)

func TestNewBitmapTextMeasurer_Success(t *testing.T) {
	m, err := NewBitmapTextMeasurer(12.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m == nil {
		t.Fatal("expected non-nil BitmapTextMeasurer")
	}
}

func TestNewBitmapTextMeasurer_AnySizeWorks(t *testing.T) {
	// Size is accepted but bitmap glyphs are always 8x8.
	m, err := NewBitmapTextMeasurer(0.5)
	if err != nil {
		t.Fatalf("unexpected error for size 0.5: %v", err)
	}
	if m == nil {
		t.Fatal("expected non-nil measurer")
	}
}

func TestMustNewBitmapTextMeasurer_Works(t *testing.T) {
	m := MustNewBitmapTextMeasurer(12.0)
	if m == nil {
		t.Fatal("expected non-nil measurer")
	}
	_ = m.MeasureText("test")
}

func TestBitmapTextMeasurer_EmptyString(t *testing.T) {
	m := MustNewBitmapTextMeasurer(12.0)
	im := m.MeasureText("")
	if im.PreferredWidth != 0 {
		t.Errorf("PreferredWidth = %v, want 0", im.PreferredWidth)
	}
	if im.PreferredHeight != 0 {
		t.Errorf("PreferredHeight = %v, want 0", im.PreferredHeight)
	}
	if !im.HasBaseline {
		t.Error("HasBaseline = false, want true (even empty text has baseline)")
	}
	if err := im.Validate(); err != nil {
		t.Errorf("Validate: %v", err)
	}
}

func TestBitmapTextMeasurer_SingleChar(t *testing.T) {
	m := MustNewBitmapTextMeasurer(12.0)
	im := m.MeasureText("A")
	if im.PreferredWidth != 8 {
		t.Errorf("PreferredWidth = %v, want 8", im.PreferredWidth)
	}
	if im.PreferredHeight != 10 {
		t.Errorf("PreferredHeight = %v, want 10", im.PreferredHeight)
	}
	if im.MinContentWidth != 8 {
		t.Errorf("MinContentWidth = %v, want 8", im.MinContentWidth)
	}
	if im.MinContentHeight != 10 {
		t.Errorf("MinContentHeight = %v, want 10", im.MinContentHeight)
	}
	if im.MaxContentWidth != 8 {
		t.Errorf("MaxContentWidth = %v, want 8", im.MaxContentWidth)
	}
	if im.MaxContentHeight != 10 {
		t.Errorf("MaxContentHeight = %v, want 10", im.MaxContentHeight)
	}
	if im.FirstBaseline != 6 {
		t.Errorf("FirstBaseline = %v, want 6", im.FirstBaseline)
	}
	if !im.HasBaseline {
		t.Error("HasBaseline = false, want true")
	}
	if err := im.Validate(); err != nil {
		t.Errorf("Validate: %v", err)
	}
}

func TestBitmapTextMeasurer_MultiChar(t *testing.T) {
	m := MustNewBitmapTextMeasurer(12.0)
	im := m.MeasureText("Hello")
	// 5 chars * 8px = 40px
	if im.PreferredWidth != 40 {
		t.Errorf("PreferredWidth = %v, want 40", im.PreferredWidth)
	}
	if im.PreferredHeight != 10 {
		t.Errorf("PreferredHeight = %v, want 10", im.PreferredHeight)
	}
	if im.MinContentWidth != 8 {
		t.Errorf("MinContentWidth = %v, want 8", im.MinContentWidth)
	}
	if im.MaxContentWidth != 40 {
		t.Errorf("MaxContentWidth = %v, want 40", im.MaxContentWidth)
	}
}

func TestBitmapTextMeasurer_MultiLine(t *testing.T) {
	m := MustNewBitmapTextMeasurer(12.0)
	im := m.MeasureText("Hello\nWorld")
	// Longest line is 5 chars = 40px, 2 lines = 20px
	if im.PreferredWidth != 40 {
		t.Errorf("PreferredWidth = %v, want 40", im.PreferredWidth)
	}
	if im.PreferredHeight != 20 {
		t.Errorf("PreferredHeight = %v, want 20", im.PreferredHeight)
	}
	if im.MinContentWidth != 8 {
		t.Errorf("MinContentWidth = %v, want 8", im.MinContentWidth)
	}
	if im.MinContentHeight != 10 {
		t.Errorf("MinContentHeight = %v, want 10", im.MinContentHeight)
	}
}

func TestBitmapTextMeasurer_MultiLineUneven(t *testing.T) {
	m := MustNewBitmapTextMeasurer(12.0)
	// Longest line "ABCDE" = 5 chars, but last line is shorter.
	im := m.MeasureText("ABCDE\nXY")
	if im.PreferredWidth != 40 {
		t.Errorf("PreferredWidth = %v, want 40 (longest line)", im.PreferredWidth)
	}
	if im.PreferredHeight != 20 {
		t.Errorf("PreferredHeight = %v, want 20 (2 lines)", im.PreferredHeight)
	}
}

func TestBitmapTextMeasurer_Deterministic(t *testing.T) {
	m := MustNewBitmapTextMeasurer(12.0)
	r1 := m.MeasureText("Hello, World!")
	r2 := m.MeasureText("Hello, World!")
	if r1 != r2 {
		t.Error("same input produced different measurements")
	}
}

func TestBitmapTextMeasurer_DifferentInputsDiff(t *testing.T) {
	m := MustNewBitmapTextMeasurer(12.0)
	r1 := m.MeasureText("A")
	r2 := m.MeasureText("B")
	// Both are single chars, should have same dimensions.
	if r1.PreferredWidth != r2.PreferredWidth {
		t.Errorf("single char widths differ: %v vs %v", r1.PreferredWidth, r2.PreferredWidth)
	}
	if r1.PreferredHeight != r2.PreferredHeight {
		t.Errorf("single char heights differ: %v vs %v", r1.PreferredHeight, r2.PreferredHeight)
	}

	// Different lengths produce different widths.
	r3 := m.MeasureText("AB")
	if r3.PreferredWidth != 16 {
		t.Errorf("2-char width = %v, want 16", r3.PreferredWidth)
	}
}

func TestBitmapTextMeasurer_NonASCII(t *testing.T) {
	m := MustNewBitmapTextMeasurer(12.0)
	// Non-ASCII rune (é) returns notdef glyph, still 8px advance.
	im := m.MeasureText("é")
	if im.PreferredWidth != 8 {
		t.Errorf("PreferredWidth = %v, want 8 for notdef glyph", im.PreferredWidth)
	}
	if im.PreferredHeight != 10 {
		t.Errorf("PreferredHeight = %v, want 10", im.PreferredHeight)
	}
}

func TestBitmapTextMeasurer_ImplementsMeasurer(t *testing.T) {
	m := MustNewBitmapTextMeasurer(12.0)
	// Verify it satisfies the Measurer interface at compile time.
	var _ Measurer = m
}

// Measurer is a copy of layout.Measurer for compile-time checks in tests.
type Measurer interface {
	MeasureText(text string) layout.IntrinsicMeasurement
	MeasureImage(source string) (layout.IntrinsicMeasurement, error)
	MeasureCustom(payload any) (layout.IntrinsicMeasurement, error)
}

func TestBitmapTextMeasurer_MeasureImageError(t *testing.T) {
	m := MustNewBitmapTextMeasurer(12.0)
	_, err := m.MeasureImage("icon.png")
	if err == nil {
		t.Fatal("expected error for MeasureImage on text measurer")
	}
}

func TestBitmapTextMeasurer_MeasureCustomError(t *testing.T) {
	m := MustNewBitmapTextMeasurer(12.0)
	_, err := m.MeasureCustom("some_payload")
	if err == nil {
		t.Fatal("expected error for MeasureCustom on text measurer")
	}
}

func TestImageMeasurer_EmptyRegistry(t *testing.T) {
	im := NewImageMeasurer(nil)
	if im == nil {
		t.Fatal("expected non-nil ImageMeasurer")
	}
	_, err := im.MeasureImage("any.png")
	if err == nil {
		t.Fatal("expected error for empty registry")
	}
	var e ErrMissingImageProvider
	if !errors.As(err, &e) {
		t.Errorf("expected ErrMissingImageProvider, got %T", err)
	}
}

func TestImageMeasurer_KnownSource(t *testing.T) {
	reg := map[string][2]int{
		"icon.png": {32, 32},
		"bg.png":   {800, 600},
	}
	im := NewImageMeasurer(reg)

	m, err := im.MeasureImage("icon.png")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.PreferredWidth != 32 {
		t.Errorf("PreferredWidth = %v, want 32", m.PreferredWidth)
	}
	if m.PreferredHeight != 32 {
		t.Errorf("PreferredHeight = %v, want 32", m.PreferredHeight)
	}
	if m.HasBaseline {
		t.Error("HasBaseline = true, want false (images have no baseline)")
	}
	if err := m.Validate(); err != nil {
		t.Errorf("Validate: %v", err)
	}

	m2, err := im.MeasureImage("bg.png")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m2.PreferredWidth != 800 {
		t.Errorf("PreferredWidth = %v, want 800", m2.PreferredWidth)
	}
	if m2.PreferredHeight != 600 {
		t.Errorf("PreferredHeight = %v, want 600", m2.PreferredHeight)
	}
}

func TestImageMeasurer_UnknownSource(t *testing.T) {
	reg := map[string][2]int{
		"known.png": {100, 100},
	}
	im := NewImageMeasurer(reg)
	_, err := im.MeasureImage("unknown.png")
	if err == nil {
		t.Fatal("expected error for unknown source")
	}
}

func TestImageMeasurer_MeasureTextNoop(t *testing.T) {
	im := NewImageMeasurer(nil)
	m := im.MeasureText("hello")
	// No-op, should return zero measurement.
	if m.PreferredWidth != 0 || m.PreferredHeight != 0 {
		t.Errorf("expected zero measurement for text on ImageMeasurer, got %+v", m)
	}
}

func TestImageMeasurer_MeasureCustomError(t *testing.T) {
	im := NewImageMeasurer(nil)
	_, err := im.MeasureCustom("payload")
	if err == nil {
		t.Fatal("expected error for MeasureCustom")
	}
}

func TestImageMeasurer_ImplementsMeasurer(t *testing.T) {
	im := NewImageMeasurer(nil)
	var _ Measurer = im
}

func TestErrMissingImageProvider_Error(t *testing.T) {
	e := ErrMissingImageProvider("nope.png")
	msg := e.Error()
	if msg == "" {
		t.Error("expected non-empty error message")
	}
}

func TestBitmapTextMeasurer_AllPrintableASCII(t *testing.T) {
	m := MustNewBitmapTextMeasurer(12.0)
	// All printable ASCII should produce valid measurements.
	for r := rune(0x20); r <= 0x7E; r++ {
		im := m.MeasureText(string(r))
		if err := im.Validate(); err != nil {
			t.Errorf("U+%04X %c: Validate failed: %v", r, r, err)
		}
		if im.PreferredWidth != 8 {
			t.Errorf("U+%04X %c: PreferredWidth = %v, want 8", r, r, im.PreferredWidth)
		}
	}
}
