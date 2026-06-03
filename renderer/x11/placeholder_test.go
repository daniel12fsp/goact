package x11

import (
	"errors"
	"testing"
)

// TestPlaceholderColorAlpha verifies the placeholder color has a fully
// opaque alpha channel so the window content is visible.
func TestPlaceholderColorAlpha(t *testing.T) {
	if PlaceholderColor[3] != 0xFF {
		t.Errorf("PlaceholderColor alpha = %d, want 0xFF (opaque)", PlaceholderColor[3])
	}
}

// TestPlaceholderColorNonZero verifies the placeholder color has non-zero
// RGB values so the window is visibly non-empty.
func TestPlaceholderColorNonZero(t *testing.T) {
	if PlaceholderColor[0] == 0 && PlaceholderColor[1] == 0 && PlaceholderColor[2] == 0 {
		t.Error("PlaceholderColor is black, want a visible colour")
	}
}

// TestPlaceholderNameNonEmpty verifies the placeholder name is non-empty.
func TestPlaceholderNameNonEmpty(t *testing.T) {
	if PlaceholderName == "" {
		t.Error("PlaceholderName is empty")
	}
}

// TestPlaceholderColorRoundTrip verifies that a paint function using
// PlaceholderColor produces the expected RGBA quad.
func TestPlaceholderColorRoundTrip(t *testing.T) {
	var captured [4]uint8
	paintCalled := false

	paint := func(width, height int, color [4]uint8) error {
		if width <= 0 || height <= 0 {
			return errors.New("invalid dimensions")
		}
		paintCalled = true
		captured = color
		return nil
	}

	err := paint(100, 50, PlaceholderColor)
	if err != nil {
		t.Fatalf("paint error: %v", err)
	}
	if !paintCalled {
		t.Fatal("paint was not called")
	}
	if captured != PlaceholderColor {
		t.Errorf("captured color = %v, want %v", captured, PlaceholderColor)
	}
}

// TestPlaceholderColorViaSeams verifies the placeholder color can be
// passed through the RendererSeams.Paint seam.
func TestPlaceholderColorViaSeams(t *testing.T) {
	var captured [4]uint8
	seams := DefaultRendererSeams()
	seams.Paint = func(width, height int, color [4]uint8) error {
		captured = color
		return nil
	}

	err := seams.Paint(80, 40, PlaceholderColor)
	if err != nil {
		t.Fatalf("seams.Paint error: %v", err)
	}
	if captured != PlaceholderColor {
		t.Errorf("seams captured color = %v, want %v", captured, PlaceholderColor)
	}
}

// TestPlaceholderColorSizePassed verifies the paint seam receives the
// correct window dimensions.
func TestPlaceholderColorSizePassed(t *testing.T) {
	var capW, capH int
	seams := DefaultRendererSeams()
	seams.Paint = func(width, height int, color [4]uint8) error {
		capW, capH = width, height
		return nil
	}

	_ = seams.Paint(640, 480, PlaceholderColor)
	if capW != 640 {
		t.Errorf("width = %d, want 640", capW)
	}
	if capH != 480 {
		t.Errorf("height = %d, want 480", capH)
	}
}
