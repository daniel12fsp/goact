//go:build nox11

package x11

import (
	"testing"

	"toolkit/adapter/headless"
	"toolkit/layout"
)

// TestNewRasterizer verifies that NewRasterizer returns a non-nil
// Rasterizer with the expected type.
func TestNewRasterizer(t *testing.T) {
	r := NewRasterizer(nil, nil)
	if r == nil {
		t.Fatal("NewRasterizer returned nil")
	}
}

// TestRasterizeReturnsErrX11Unavailable verifies that Rasterize returns
// the expected sentinel error.
func TestRasterizeReturnsErrX11Unavailable(t *testing.T) {
	r := NewRasterizer(nil, nil)
	buf := headless.NewPixelBuffer(100, 100)
	err := r.Rasterize(buf, []layout.DrawOp{
		{Kind: layout.DrawOpRect, Z: 0},
	})
	if err != ErrX11Unavailable {
		t.Errorf("Rasterize error = %v, want %v", err, ErrX11Unavailable)
	}
}

// TestRasterizeWithEmptyOps verifies that even with an empty op slice
// the stub returns ErrX11Unavailable.
func TestRasterizeWithEmptyOps(t *testing.T) {
	r := NewRasterizer(nil, nil)
	buf := headless.NewPixelBuffer(50, 50)
	err := r.Rasterize(buf, nil)
	if err != ErrX11Unavailable {
		t.Errorf("Rasterize error with nil ops = %v, want %v", err, ErrX11Unavailable)
	}
}

// TestRasterizeWithMultipleOps verifies that the stub works with
// multiple draw ops across different kinds.
func TestRasterizeWithMultipleOps(t *testing.T) {
	r := NewRasterizer(nil, nil)
	buf := headless.NewPixelBuffer(200, 200)
	err := r.Rasterize(buf, []layout.DrawOp{
		{Kind: layout.DrawOpRect, Z: 1},
		{Kind: layout.DrawOpBorder, Z: 2},
		{Kind: layout.DrawOpText, Z: 3},
	})
	if err != ErrX11Unavailable {
		t.Errorf("Rasterize error with multiple ops = %v, want %v", err, ErrX11Unavailable)
	}
}
