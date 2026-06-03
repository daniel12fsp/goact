//go:build !nox11

// Package x11 — real X11 renderer tests.
//
// These tests verify the Renderer using injectable fake seams and
// the Xvfb test harness. Tests that require a display use fake
// seams to avoid depending on a developer desktop.

package x11

import (
	"errors"
	"testing"

	"toolkit/layout"
	"toolkit/render"
)

// ---------------------------------------------------------------------------
// Paint seam tests
// ---------------------------------------------------------------------------

// TestRendererCallsPaintSeam verifies that Render calls the Paint
// seam with the correct window dimensions and placeholder colour.
func TestRendererCallsPaintSeam(t *testing.T) {
	var capturedColor [4]uint8
	var capW, capH int
	paintCalled := false

	seams := DefaultRendererSeams()
	seams.Paint = func(width, height int, color [4]uint8) error {
		paintCalled = true
		capW, capH = width, height
		capturedColor = color
		return nil
	}

	r := NewRendererWithSeams(seams, 640, 480)
	err := r.Render(render.RenderFrame{
		LogicalSize: render.Size{Width: 640, Height: 480},
	})
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if !paintCalled {
		t.Fatal("Paint seam was not called")
	}
	if capW != 640 {
		t.Errorf("Paint width = %d, want 640", capW)
	}
	if capH != 480 {
		t.Errorf("Paint height = %d, want 480", capH)
	}
	if capturedColor != PlaceholderColor {
		t.Errorf("Paint color = %v, want %v", capturedColor, PlaceholderColor)
	}
}

// TestRendererCallsPaintOnEachRender verifies each Render call
// triggers the Paint seam independently.
func TestRendererCallsPaintOnEachRender(t *testing.T) {
	paintCount := 0
	seams := DefaultRendererSeams()
	seams.Paint = func(width, height int, color [4]uint8) error {
		paintCount++
		return nil
	}

	r := NewRendererWithSeams(seams, 320, 200)
	for i := 0; i < 3; i++ {
		if err := r.Render(render.RenderFrame{}); err != nil {
			t.Fatalf("Render call %d error: %v", i, err)
		}
	}
	if paintCount != 3 {
		t.Errorf("Paint called %d times, want 3", paintCount)
	}
}

// TestRendererClosePreventsRender verifies that Render returns an
// error after Close is called.
func TestRendererClosePreventsRender(t *testing.T) {
	paintCalled := false
	seams := DefaultRendererSeams()
	seams.Paint = func(width, height int, color [4]uint8) error {
		paintCalled = true
		return nil
	}

	r := NewRendererWithSeams(seams, 100, 100)
	if err := r.Close(); err != nil {
		t.Fatalf("Close error: %v", err)
	}

	err := r.Render(render.RenderFrame{})
	if err == nil {
		t.Error("Render after Close: expected error, got nil")
	}
	if paintCalled {
		t.Error("Paint was called after Close")
	}
}

// TestRendererCloseIdempotent verifies that calling Close multiple
// times does not panic or return an error.
func TestRendererCloseIdempotent(t *testing.T) {
	seams := DefaultRendererSeams()
	r := NewRendererWithSeams(seams, 50, 50)

	if err := r.Close(); err != nil {
		t.Fatalf("first Close error: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("second Close error: %v", err)
	}
}

// TestRendererSeamsAccessor verifies that Seams() returns the
// seams the renderer was constructed with.
func TestRendererSeamsAccessor(t *testing.T) {
	seams := DefaultRendererSeams()
	seams.Paint = func(width, height int, color [4]uint8) error {
		return nil
	}

	r := NewRendererWithSeams(seams, 100, 100)
	got := r.Seams()

	// Verify the Paint seam is the one we injected.
	err := got.Paint(10, 10, [4]uint8{})
	if err != nil {
		t.Errorf("Seams().Paint error: %v", err)
	}
}

// TestRendererPaintErrorPropagates verifies that an error from the
// Paint seam is returned by Render.
func TestRendererPaintErrorPropagates(t *testing.T) {
	expectedErr := ErrX11Paint
	seams := DefaultRendererSeams()
	seams.Paint = func(width, height int, color [4]uint8) error {
		return expectedErr
	}

	r := NewRendererWithSeams(seams, 100, 100)
	err := r.Render(render.RenderFrame{})
	if !errors.Is(err, expectedErr) {
		t.Errorf("Render error = %v, want %v", err, expectedErr)
	}
}

// TestRendererZeroSizeDoesNotPanic verifies that a zero-size
// renderer does not panic; paint receives zero dimensions.
func TestRendererZeroSizeDoesNotPanic(t *testing.T) {
	var capW, capH int
	seams := DefaultRendererSeams()
	seams.Paint = func(width, height int, color [4]uint8) error {
		capW, capH = width, height
		return nil
	}

	r := NewRendererWithSeams(seams, 0, 0)
	err := r.Render(render.RenderFrame{})
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if capW != 0 || capH != 0 {
		t.Errorf("Paint dimensions = %dx%d, want 0x0", capW, capH)
	}
}

// TestRendererRenderFrameWithDrawOps verifies the renderer
// processes draw ops through the rasterizer instead of the
// paint seam when a populated RenderFrame is provided.
func TestRendererRenderFrameWithDrawOps(t *testing.T) {
	paintCalled := false
	rasterizeCalled := false
	seams := DefaultRendererSeams()
	seams.Paint = func(width, height int, color [4]uint8) error {
		paintCalled = true
		return nil
	}

	r := NewRendererWithSeams(seams, 200, 100)
	r.rasterizeFunc = func(ops []layout.DrawOp) error {
		rasterizeCalled = true
		return nil
	}

	// Render with a fully populated frame.
	err := r.Render(render.RenderFrame{
		AppIdentity: "bar",
		LogicalSize: render.Size{Width: 200, Height: 100},
		DrawOps: []render.DrawOp{
			{Type: render.DrawOpFill, Z: 1},
			{Type: render.DrawOpText, Z: 2, Payload: render.DrawTextPayload{Text: "test"}},
		},
		Dirty: true,
	})
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if !rasterizeCalled {
		t.Error("Rasterize was not called for frame with draw ops")
	}
	if paintCalled {
		t.Error("Paint should not be called when draw ops are provided")
	}
}

// TestRendererRenderEmptyFrameDoesNotPanic verifies that an empty
// RenderFrame (zero LogicalSize, no ops) does not cause a panic.
func TestRendererRenderEmptyFrameDoesNotPanic(t *testing.T) {
	seams := DefaultRendererSeams()
	seams.Paint = func(width, height int, color [4]uint8) error {
		return nil
	}

	r := NewRendererWithSeams(seams, 100, 100)
	err := r.Render(render.RenderFrame{})
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Lifecycle smoke test
// ---------------------------------------------------------------------------

// TestRendererLifecycleSmoke verifies the full lifecycle of the
// renderer using fake seams: construct, render, repeat, close.
func TestRendererLifecycleSmoke(t *testing.T) {
	paintCount := 0
	seams := DefaultRendererSeams()
	seams.Paint = func(width, height int, color [4]uint8) error {
		paintCount++
		return nil
	}

	r := NewRendererWithSeams(seams, 800, 600)

	// Cycle 1: render
	if err := r.Render(render.RenderFrame{LogicalSize: render.Size{Width: 800, Height: 600}}); err != nil {
		t.Fatalf("cycle 1 Render error: %v", err)
	}

	// Cycle 2: render again
	if err := r.Render(render.RenderFrame{LogicalSize: render.Size{Width: 800, Height: 600}}); err != nil {
		t.Fatalf("cycle 2 Render error: %v", err)
	}

	// Close
	if err := r.Close(); err != nil {
		t.Fatalf("Close error: %v", err)
	}

	// After close, render should fail
	if err := r.Render(render.RenderFrame{}); err == nil {
		t.Error("Render after Close: expected error")
	}

	if paintCount != 2 {
		t.Errorf("Paint called %d times, want 2", paintCount)
	}
}
