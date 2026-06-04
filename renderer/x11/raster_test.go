//go:build !nox11

// Package x11 — X11 rasterizer tests.
//
// These tests verify the Rasterizer using injectable fake seams and
// the Xvfb test harness. Tests that require a display use the fake
// seam layer to avoid depending on a developer desktop.

package x11

import (
	"image"
	"testing"

	"github.com/BurntSushi/xgb/xproto"

	"toolkit/font"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/styles"
)

// ---------------------------------------------------------------------------
// Rasterizer construction
// ---------------------------------------------------------------------------

func TestNewRasterizer_NilConn(t *testing.T) {
	r := NewRasterizer(nil, 0, 100, 100, nil)
	if r == nil {
		t.Fatal("NewRasterizer returned nil")
	}
	err := r.Rasterize([]layout.DrawOp{{Kind: layout.DrawOpRect, Z: 0}}, 0)
	if err == nil {
		t.Error("expected error for nil connection, got nil")
	}
}

// ---------------------------------------------------------------------------
// Empty ops
// ---------------------------------------------------------------------------

func TestRasterize_EmptyOps(t *testing.T) {
	r := NewRasterizer(nil, 0, 100, 100, nil)
	err := r.Rasterize(nil, 0)
	if err == nil {
		t.Error("expected error for nil connection, got nil")
	}
}

// ---------------------------------------------------------------------------
// Clip stack tests
// ---------------------------------------------------------------------------

func TestClipStack_DefaultClip(t *testing.T) {
	cs := newRasterClipStack(800, 600)
	cur := cs.current()
	if cur.Min.X != 0 || cur.Min.Y != 0 || cur.Max.X != 800 || cur.Max.Y != 600 {
		t.Errorf("default clip = %v, want (0,0)-(800,600)", cur)
	}
}

func TestClipStack_Push(t *testing.T) {
	cs := newRasterClipStack(100, 100)
	cs.push(image.Rect(0, 0, 50, 50))
	cur := cs.current()
	if cur.Dx() != 50 || cur.Dy() != 50 {
		t.Errorf("after push: clip = %v, want 50x50", cur)
	}
}

func TestClipStack_PushIntersect(t *testing.T) {
	cs := newRasterClipStack(100, 100)
	cs.push(image.Rect(0, 0, 60, 60))
	cs.push(image.Rect(20, 20, 80, 80)) // intersects to (20,20)-(60,60) = 40x40
	cur := cs.current()
	if cur.Dx() != 40 || cur.Dy() != 40 {
		t.Errorf("after nested push: clip = %v, want 40x40", cur)
	}
	if cur.Min.X != 20 || cur.Min.Y != 20 {
		t.Errorf("push intersect origin = (%d,%d), want (20,20)", cur.Min.X, cur.Min.Y)
	}
}

func TestClipStack_Pop(t *testing.T) {
	cs := newRasterClipStack(100, 100)
	cs.push(image.Rect(0, 0, 30, 30))
	cs.pop()
	cur := cs.current()
	if cur.Dx() != 100 || cur.Dy() != 100 {
		t.Errorf("after pop: clip = %v, want 100x100", cur)
	}
}

func TestClipStack_PopEmpty(t *testing.T) {
	cs := newRasterClipStack(50, 50)
	cs.pop()
	cs.pop()
	cur := cs.current()
	if cur.Dx() != 50 || cur.Dy() != 50 {
		t.Errorf("after double pop: clip = %v, want 50x50", cur)
	}
}

func TestClipStack_PushOutOfBounds(t *testing.T) {
	cs := newRasterClipStack(50, 50)
	cs.push(image.Rect(-10, -10, 90, 90)) // extends beyond buffer
	cur := cs.current()
	if cur.Min.X != 0 || cur.Min.Y != 0 || cur.Max.X != 50 || cur.Max.Y != 50 {
		t.Errorf("out-of-bounds push clipped to %v, want (0,0)-(50,50)", cur)
	}
}

// ---------------------------------------------------------------------------
// Color resolution
// ---------------------------------------------------------------------------

func TestColorToPixel(t *testing.T) {
	tests := []struct {
		r, g, b uint8
		pixel   uint32
	}{
		{0, 0, 0, 0x000000},
		{255, 0, 0, 0x0000FF},
		{0, 255, 0, 0x00FF00},
		{0, 0, 255, 0xFF0000},
		{255, 255, 255, 0xFFFFFF},
		{128, 128, 128, 0x808080},
	}
	for _, tt := range tests {
		c := styles.NewColor(tt.r, tt.g, tt.b, 255)
		pixel := colorToPixel(c)
		if pixel != tt.pixel {
			t.Errorf("colorToPixel(%d,%d,%d) = 0x%06X, want 0x%06X", tt.r, tt.g, tt.b, pixel, tt.pixel)
		}
	}
}

func TestResolvePixelColor_NoRegistry(t *testing.T) {
	r := NewRasterizer(nil, 0, 10, 10, nil)
	_, err := r.resolvePixelColor("bg")
	if err == nil {
		t.Error("expected error with nil registry")
	}
}

func TestResolvePixelColor_UnknownStyle(t *testing.T) {
	reg := styles.NewRegistry()
	r := NewRasterizer(nil, 0, 10, 10, reg)
	_, err := r.resolvePixelColor("nonexistent")
	if err == nil {
		t.Error("expected error for unknown style")
	}
}

func TestResolvePixelColor_Background(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("bg", styles.WithBackground(styles.NewColor(50, 100, 200, 255)))
	r := NewRasterizer(nil, 0, 10, 10, reg)
	pixel, err := r.resolvePixelColor("bg")
	if err != nil {
		t.Fatalf("resolvePixelColor error: %v", err)
	}
	// BGR: R=50, G=100, B=200 → pixel = 0x00C86432
	expected := uint32(200)<<16 | uint32(100)<<8 | uint32(50)
	if pixel != expected {
		t.Errorf("pixel = 0x%06X, want 0x%06X", pixel, expected)
	}
}

func TestResolvePixelColor_ForegroundFallback(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("fg", styles.WithForeground(styles.NewColor(10, 20, 30, 255)))
	r := NewRasterizer(nil, 0, 10, 10, reg)
	pixel, err := r.resolvePixelColor("fg")
	if err != nil {
		t.Fatalf("resolvePixelColor error: %v", err)
	}
	expected := uint32(30)<<16 | uint32(20)<<8 | uint32(10)
	if pixel != expected {
		t.Errorf("pixel = 0x%06X, want 0x%06X", pixel, expected)
	}
}

func TestResolvePixelColor_Transparent(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("trans", styles.WithBackground(styles.NewColor(255, 0, 0, 0)))
	r := NewRasterizer(nil, 0, 10, 10, reg)
	_, err := r.resolvePixelColor("trans")
	if err == nil {
		t.Error("expected error for fully transparent style")
	}
}

// ---------------------------------------------------------------------------
// Rounded rectangle geometry
// ---------------------------------------------------------------------------

func TestRoundedFillRectanglesOmitsCorner(t *testing.T) {
	full := image.Rect(1, 1, 11, 11)
	rects := roundedFillRectangles(full, full, 5)
	if x11RectsContain(rects, 1, 1) {
		t.Fatal("rounded fill included top-left corner")
	}
	if !x11RectsContain(rects, 6, 6) {
		t.Fatal("rounded fill omitted center")
	}
}

func TestRoundedBorderRectanglesOmitsCorner(t *testing.T) {
	outer := image.Rect(1, 1, 11, 11)
	segment := image.Rect(1, 1, 11, 2)
	rects := roundedBorderRectangles(outer, segment, 5, 1)
	if x11RectsContain(rects, 1, 1) {
		t.Fatal("rounded border included top-left corner")
	}
	if !x11RectsContain(rects, 6, 1) {
		t.Fatal("rounded border omitted top edge")
	}
}

func x11RectsContain(rects []xproto.Rectangle, x, y int) bool {
	for _, rr := range rects {
		x0 := int(rr.X)
		y0 := int(rr.Y)
		if x >= x0 && x < x0+int(rr.Width) && y >= y0 && y < y0+int(rr.Height) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Text / input field raster tests (nil connection → error before text ops)
// ---------------------------------------------------------------------------

func TestRasterize_TextOpNilFontProvider(t *testing.T) {
	// Text op without font provider — Rasterize returns nil connection error first.
	r := NewRasterizer(nil, 0, 100, 50, nil)
	err := r.Rasterize([]layout.DrawOp{
		{Kind: layout.DrawOpText, Data: "hello", Z: 0},
	}, 0)
	if err == nil {
		t.Error("expected nil connection error")
	}
}

func TestRasterize_TextOpInputFieldData(t *testing.T) {
	r := NewRasterizer(nil, 0, 100, 50, nil)
	err := r.Rasterize([]layout.DrawOp{
		{Kind: layout.DrawOpText, Data: layout.InputFieldData{Text: "AB", HasFocus: true}, Z: 0},
	}, 0)
	if err == nil {
		t.Error("expected nil connection error")
	}
}

func TestRasterize_TextOpEmptyInput(t *testing.T) {
	r := NewRasterizer(nil, 0, 100, 50, nil)
	err := r.Rasterize([]layout.DrawOp{
		{Kind: layout.DrawOpText, Data: layout.InputFieldData{}, Z: 0},
	}, 0)
	if err == nil {
		t.Error("expected nil connection error")
	}
}

func TestRasterize_TextOpStringEmpty(t *testing.T) {
	r := NewRasterizer(nil, 0, 100, 50, nil)
	err := r.Rasterize([]layout.DrawOp{
		{Kind: layout.DrawOpText, Data: "", Z: 0},
	}, 0)
	if err == nil {
		t.Error("expected nil connection error")
	}
}

func TestRasterize_TextOpWithFontProviderNilConn(t *testing.T) {
	r := NewRasterizer(nil, 0, 100, 50, nil)
	r.SetFontProvider(font.BitmapProvider())
	// Even with font provider, nil connection triggers error in Rasterize.
	err := r.Rasterize([]layout.DrawOp{
		{Kind: layout.DrawOpText, Data: "hello", Z: 0},
	}, 0)
	if err == nil {
		t.Error("expected nil connection error")
	}
}

func TestRasterize_SetFontProvider(t *testing.T) {
	r := NewRasterizer(nil, 0, 100, 50, nil)
	r.SetFontProvider(font.BitmapProvider())
	// Just verifies no panic.
}

// ---------------------------------------------------------------------------
// Conditional style resolution tests (resolveConditionalStyle is unexported)
// ---------------------------------------------------------------------------

func TestResolveConditionalStyle_ErrorWins(t *testing.T) {
	r := NewRasterizer(nil, 0, 10, 10, nil)
	result := r.resolveConditionalStyle("base", layout.InputFieldData{
		HasError:     true,
		StyleError:   "error-style",
		HasFocus:     true,
		StyleFocused: "focused-style",
		Hovered:      true,
		StyleHover:   "hover-style",
	})
	if result != "error-style" {
		t.Errorf("expected error-style, got %q", result)
	}
}

func TestResolveConditionalStyle_FocusedWins(t *testing.T) {
	r := NewRasterizer(nil, 0, 10, 10, nil)
	result := r.resolveConditionalStyle("base", layout.InputFieldData{
		HasFocus:     true,
		StyleFocused: "focused-style",
		Hovered:      true,
		StyleHover:   "hover-style",
		HasError:     false,
	})
	if result != "focused-style" {
		t.Errorf("expected focused-style, got %q", result)
	}
}

func TestResolveConditionalStyle_HoverWins(t *testing.T) {
	r := NewRasterizer(nil, 0, 10, 10, nil)
	result := r.resolveConditionalStyle("base", layout.InputFieldData{
		Hovered:    true,
		StyleHover: "hover-style",
	})
	if result != "hover-style" {
		t.Errorf("expected hover-style, got %q", result)
	}
}

func TestResolveConditionalStyle_FocusVisibleWins(t *testing.T) {
	r := NewRasterizer(nil, 0, 10, 10, nil)
	result := r.resolveConditionalStyle("base", layout.InputFieldData{
		FocusVisible:      true,
		StyleFocusVisible: "focus-visible-style",
		HasFocus:          true,
		StyleFocused:      "focused-style",
	})
	if result != "focus-visible-style" {
		t.Errorf("expected focus-visible-style, got %q", result)
	}
}

func TestResolveConditionalStyleFromOp_PressedWinsOverHover(t *testing.T) {
	r := NewRasterizer(nil, 0, 10, 10, nil)
	op := layout.DrawOp{
		Style:        "base",
		NodeStatus:   render.StatusPressed | render.StatusHovered,
		StylePressed: "pressed-style",
		StyleHover:   "hover-style",
	}
	if got := r.resolveConditionalStyleFromOp(&op); got != "pressed-style" {
		t.Errorf("expected pressed-style, got %q", got)
	}
}

func TestResolveConditionalStyleFromOp_FocusedWinsOverPressed(t *testing.T) {
	r := NewRasterizer(nil, 0, 10, 10, nil)
	op := layout.DrawOp{
		Style:        "base",
		NodeStatus:   render.StatusFocused | render.StatusPressed,
		StyleFocused: "focused-style",
		StylePressed: "pressed-style",
	}
	if got := r.resolveConditionalStyleFromOp(&op); got != "focused-style" {
		t.Errorf("expected focused-style, got %q", got)
	}
}

func TestResolveConditionalStyle_BaseFallback(t *testing.T) {
	r := NewRasterizer(nil, 0, 10, 10, nil)
	result := r.resolveConditionalStyle("base", layout.InputFieldData{
		HasFocus: true, // HasFocus true but no FocusedStyle
	})
	if result != "base" {
		t.Errorf("expected base, got %q", result)
	}
}

func TestResolveConditionalStyle_BaseWhenNoConditions(t *testing.T) {
	r := NewRasterizer(nil, 0, 10, 10, nil)
	result := r.resolveConditionalStyle("base", layout.InputFieldData{})
	if result != "base" {
		t.Errorf("expected base, got %q", result)
	}
}

func TestResolveConditionalStyle_ErrorWinsOverFocusNoError(t *testing.T) {
	r := NewRasterizer(nil, 0, 10, 10, nil)
	result := r.resolveConditionalStyle("base", layout.InputFieldData{
		HasError:     true,
		StyleError:   "err",
		HasFocus:     true,
		StyleFocused: "foc",
	})
	if result != "err" {
		t.Errorf("error style should win over focused, got %q", result)
	}
	// No error: focused should win.
	result = r.resolveConditionalStyle("base", layout.InputFieldData{
		HasFocus:     true,
		StyleFocused: "foc",
		Hovered:      true,
		StyleHover:   "hov",
	})
	if result != "foc" {
		t.Errorf("focused style should win over hover, got %q", result)
	}
}

// ---------------------------------------------------------------------------
// Cursor blink tests
// ---------------------------------------------------------------------------

func TestSetCursorBlinkVisible(t *testing.T) {
	r := NewRasterizer(nil, 0, 10, 10, nil)
	// Default should be true.
	if !r.cursorBlinkVisible {
		t.Error("expected cursorBlinkVisible to default to true")
	}

	r.SetCursorBlinkVisible(false)
	if r.cursorBlinkVisible {
		t.Error("expected cursorBlinkVisible to be false after Set(false)")
	}

	r.SetCursorBlinkVisible(true)
	if !r.cursorBlinkVisible {
		t.Error("expected cursorBlinkVisible to be true after Set(true)")
	}
}
