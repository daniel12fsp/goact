//go:build !nox11

// Package x11 — app-tree rendering integration tests.
//
// These tests verify that the X11 renderer correctly processes
// draw operations from the layout pipeline, converting render.DrawOp
// to layout.DrawOp and passing them to the rasterizer seam.

package x11

import (
	"errors"
	"testing"

	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/styles"
)

// ---------------------------------------------------------------------------
// RenderFrame with draw ops → layout draw ops → rasterizer seam
// ---------------------------------------------------------------------------

// TestRendererRasterizeViaRender verifies that Render() with a non-empty
// RenderFrame converts draw ops and calls the rasterize seam.
func TestRendererRasterizeViaRender(t *testing.T) {
	var capturedOps []layout.DrawOp
	r := NewRendererWithSeams(DefaultRendererSeams(), 100, 100)
	r.rasterizeFunc = func(ops []layout.DrawOp) error {
		capturedOps = ops
		return nil
	}

	frame := render.RenderFrame{
		AppIdentity: "test",
		LogicalSize: render.Size{Width: 100, Height: 100},
		DrawOps: []render.DrawOp{
			{
				Type:    render.DrawOpFill,
				Kind:    render.KindView,
				Style:   "bg",
				Z:       0,
				Payload: render.DrawFillPayload{X: 0, Y: 0, Width: 100, Height: 100, Color: 0xFF0000FF},
			},
		},
		Dirty: true,
	}

	if err := r.Render(frame); err != nil {
		t.Fatalf("Render error: %v", err)
	}

	if len(capturedOps) == 0 {
		t.Fatal("rasterizeFunc was not called with any ops")
	}
	if capturedOps[0].Kind != layout.DrawOpRect {
		t.Errorf("op[0].Kind = %v, want DrawOpRect", capturedOps[0].Kind)
	}
	if capturedOps[0].Style != "bg" {
		t.Errorf("op[0].Style = %q, want %q", capturedOps[0].Style, "bg")
	}
}

// TestRendererRasterizeMultipleOps verifies that multiple render.DrawOps
// of different types are converted and passed correctly.
func TestRendererRasterizeMultipleOps(t *testing.T) {
	var capturedOps []layout.DrawOp
	r := NewRendererWithSeams(DefaultRendererSeams(), 200, 200)
	r.rasterizeFunc = func(ops []layout.DrawOp) error {
		capturedOps = ops
		return nil
	}

	frame := render.RenderFrame{
		AppIdentity: "test",
		LogicalSize: render.Size{Width: 200, Height: 200},
		DrawOps: []render.DrawOp{
			{
				Type:    render.DrawOpFill,
				Style:   "bg",
				Z:       0,
				Payload: render.DrawFillPayload{X: 0, Y: 0, Width: 200, Height: 200, Color: 0x333333FF},
			},
			{
				Type:    render.DrawOpText,
				Style:   "title",
				Z:       1,
				Payload: render.DrawTextPayload{X: 10, Y: 10, Text: "Hello", Size: 12, Color: 0xFFFFFFFF},
			},
			{
				Type:    render.DrawOpRect,
				Style:   "border",
				Z:       2,
				Payload: render.DrawRectPayload{X: 5, Y: 5, Width: 190, Height: 190, StrokeWidth: 2, Color: 0xFFFFFF00},
			},
		},
		Dirty: true,
	}

	if err := r.Render(frame); err != nil {
		t.Fatalf("Render error: %v", err)
	}

	if len(capturedOps) < 3 {
		t.Fatalf("expected at least 3 layout ops (rect text + 4 borders), got %d", len(capturedOps))
	}

	// First op: fill rect
	if capturedOps[0].Kind != layout.DrawOpRect {
		t.Errorf("op[0].Kind = %v, want DrawOpRect", capturedOps[0].Kind)
	}

	// Second op: text
	if capturedOps[1].Kind != layout.DrawOpText {
		t.Errorf("op[1].Kind = %v, want DrawOpText", capturedOps[1].Kind)
	}
	if text, ok := capturedOps[1].Data.(string); !ok || text != "Hello" {
		t.Errorf("op[1].Data = %v, want 'Hello'", capturedOps[1].Data)
	}

	// Border rect produces 4 border ops (top, bottom, left, right).
	// They should all be layout.DrawOpBorder.
	for i := 2; i < 6 && i < len(capturedOps); i++ {
		if capturedOps[i].Kind != layout.DrawOpBorder {
			t.Errorf("border op[%d].Kind = %v, want DrawOpBorder", i, capturedOps[i].Kind)
		}
	}
}

// TestRendererRasterizeEmptyFrame verifies that an empty RenderFrame
// falls back to the placeholder paint seam.
func TestRendererRasterizeEmptyFrame(t *testing.T) {
	paintCalled := false
	seams := DefaultRendererSeams()
	seams.Paint = func(width, height int, color [4]uint8) error {
		paintCalled = true
		return nil
	}

	r := NewRendererWithSeams(seams, 100, 100)
	r.rasterizeFunc = func(ops []layout.DrawOp) error {
		t.Error("rasterizeFunc should not be called for empty frame")
		return nil
	}

	frame := render.RenderFrame{
		AppIdentity: "test",
		LogicalSize: render.Size{Width: 100, Height: 100},
		Dirty:       true,
	}

	if err := r.Render(frame); err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if !paintCalled {
		t.Error("paint seam was not called for empty frame")
	}
}

// TestRendererRasterizeViaDirectMethod verifies that the Renderer.Rasterize
// method passes layout.DrawOps directly to the rasterizer.
func TestRendererRasterizeViaDirectMethod(t *testing.T) {
	var capturedOps []layout.DrawOp
	r := NewRendererWithSeams(DefaultRendererSeams(), 100, 100)
	r.rasterizeFunc = func(ops []layout.DrawOp) error {
		capturedOps = ops
		return nil
	}

	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpRect,
			Rect:  flex.Rect{X: 0, Y: 0, Width: 50, Height: 50},
			Style: "panel",
			Z:     0,
		},
	}

	if err := r.Rasterize(ops); err != nil {
		t.Fatalf("Rasterize error: %v", err)
	}
	if len(capturedOps) != 1 {
		t.Fatalf("expected 1 op, got %d", len(capturedOps))
	}
	if capturedOps[0].Style != "panel" {
		t.Errorf("op.Style = %q, want %q", capturedOps[0].Style, "panel")
	}
}

// TestRendererRasterizeAfterClose verifies that Render/Rasterize
// returns an error after Close.
func TestRendererRasterizeAfterClose(t *testing.T) {
	r := NewRendererWithSeams(DefaultRendererSeams(), 50, 50)
	r.Close()

	err := r.Render(render.RenderFrame{
		AppIdentity: "test",
		DrawOps:     []render.DrawOp{{Type: render.DrawOpFill, Z: 0}},
	})
	if err == nil {
		t.Error("Render after Close: expected error")
	}

	err = r.Rasterize([]layout.DrawOp{{Kind: layout.DrawOpRect, Z: 0}})
	if err == nil {
		t.Error("Rasterize after Close: expected error")
	}
}

// ---------------------------------------------------------------------------
// RasterizeFunc injection
// ---------------------------------------------------------------------------

// TestRasterizeFuncInjected verifies that the rasterizeFunc seam is
// called with the expected ops and its error is propagated.
func TestRasterizeFuncInjected(t *testing.T) {
	expectedErr := ErrX11Paint
	called := false
	r := NewRendererWithSeams(DefaultRendererSeams(), 100, 100)
	r.rasterizeFunc = func(ops []layout.DrawOp) error {
		called = true
		if len(ops) == 0 {
			t.Error("rasterizeFunc called with empty ops")
		}
		return expectedErr
	}

	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "test", Z: 0},
	}
	err := r.Rasterize(ops)
	if !errors.Is(err, expectedErr) {
		t.Errorf("Rasterize error = %v, want %v", err, expectedErr)
	}
	if !called {
		t.Error("rasterizeFunc was not called")
	}
}

// ---------------------------------------------------------------------------
// Conversion: empty / unknown ops
// ---------------------------------------------------------------------------

func TestConvertUnknownOp(t *testing.T) {
	// An op with an unknown type should produce no layout ops.
	ops := convertToLayoutDrawOps(render.DrawOp{
		Type: render.DrawOpType(99), // unknown
		Z:    0,
	})
	if len(ops) != 0 {
		t.Errorf("unknown type produced %d ops, want 0", len(ops))
	}
}

func TestConvertEmptyTextOp(t *testing.T) {
	// A text op with empty text should produce no layout ops.
	ops := convertToLayoutDrawOps(render.DrawOp{
		Type:    render.DrawOpText,
		Payload: render.DrawTextPayload{Text: ""},
	})
	if len(ops) != 0 {
		t.Errorf("empty text produced %d ops, want 0", len(ops))
	}
}

func TestConvertClearOp(t *testing.T) {
	// Clear ops should be treated as fill ops.
	ops := convertToLayoutDrawOps(render.DrawOp{
		Type:    render.DrawOpClear,
		Payload: render.DrawFillPayload{X: 0, Y: 0, Width: 10, Height: 10},
	})
	if len(ops) != 1 {
		t.Fatalf("clear produced %d ops, want 1", len(ops))
	}
	if ops[0].Kind != layout.DrawOpRect {
		t.Errorf("clear op kind = %v, want DrawOpRect", ops[0].Kind)
	}
}

// ---------------------------------------------------------------------------
// RasterizerFromRenderer
// ---------------------------------------------------------------------------

func TestRasterizerFromRenderer_NilForSeams(t *testing.T) {
	r := NewRendererWithSeams(DefaultRendererSeams(), 100, 100)
	if rast := RasterizerFromRenderer(r); rast != nil {
		t.Error("expected nil Rasterizer for seam-based renderer")
	}
}

// ---------------------------------------------------------------------------
// Determinism
// ---------------------------------------------------------------------------

func TestConvertToLayoutOps_Deterministic(t *testing.T) {
	// Same input should produce identical output.
	fill := render.DrawFillPayload{X: 0, Y: 0, Width: 50, Height: 50, Color: 0xFF0000FF}
	op := render.DrawOp{Type: render.DrawOpFill, Payload: fill, Z: 0}

	ops1 := convertToLayoutDrawOps(op)
	ops2 := convertToLayoutDrawOps(op)

	if len(ops1) != len(ops2) {
		t.Fatalf("op count differs: %d vs %d", len(ops1), len(ops2))
	}
	for i := range ops1 {
		if ops1[i].Rect.X != ops2[i].Rect.X ||
			ops1[i].Rect.Y != ops2[i].Rect.Y ||
			ops1[i].Rect.Width != ops2[i].Rect.Width ||
			ops1[i].Rect.Height != ops2[i].Rect.Height {
			t.Errorf("op[%d] rect differs", i)
		}
	}
}

// ---------------------------------------------------------------------------
// Placeholder color backward compat
// ---------------------------------------------------------------------------

func TestRendererBackwardCompatPaint(t *testing.T) {
	// A Renderer created with connections expects Paint to still be
	// available via Seams() for backward compat.
	seams := DefaultRendererSeams()
	paintCalled := false
	seams.Paint = func(width, height int, color [4]uint8) error {
		paintCalled = true
		return nil
	}

	r := NewRendererWithSeams(seams, 80, 60)

	// Empty frame should trigger paint fallback.
	err := r.Render(render.RenderFrame{
		AppIdentity: "test",
		LogicalSize: render.Size{Width: 80, Height: 60},
	})
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if !paintCalled {
		t.Error("paint fallback was not called for empty frame")
	}
}

var _ = styles.ID("")
var _ = flex.Rect{}
