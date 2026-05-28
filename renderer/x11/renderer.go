//go:build !nox11

// Package x11 — real X11 renderer with placeholder paint.
//
// This file is only compiled when the nox11 build tag is absent.
// It provides a Renderer that fills an X11 window with a solid
// placeholder colour using xgb/xproto primitives.
//
// This is the default interactive renderer path. Command wiring
// selects X11 by default; real app-tree rasterization (TASK-016)
// will replace or extend the placeholder paint.
//
// Seams are injectable: tests replace the Paint function to verify
// the renderer behaviour without connecting to an X display.

package x11

import (
	"fmt"

	xgb "github.com/BurntSushi/xgb"
	"github.com/BurntSushi/xgb/xproto"

	"toolkit/render"
)

// Renderer fills an X11 window with a solid placeholder colour.
//
// It is a minimal renderer sufficient for lifecycle smoke tests
// (init → render → present → close). Real app-tree rasterization
// (TASK-016) will replace or extend this renderer.
type Renderer struct {
	conn   *xgb.Conn
	window xproto.Window
	gc     xproto.Gcontext
	width  int
	height int
	seams  RendererSeams
	closed bool
}

// NewRenderer creates a Renderer that paints into the given X11 window.
//
// The connection and window must already be initialised by the X11
// driver. The GC is used for fill operations. The renderer does not
// own the connection or window lifecycle.
//
// If gc is 0, a temporary GC is created for the lifetime of the
// renderer. Call Close to release it.
func NewRenderer(conn *xgb.Conn, window xproto.Window, gc xproto.Gcontext, width, height int) *Renderer {
	seams := DefaultRendererSeams()
	seams.Paint = func(w, h int, color [4]uint8) error {
		if conn == nil {
			return fmt.Errorf("x11: nil connection in paint")
		}
		// Fill the entire window with the placeholder colour.
		// Use the window's existing GC or a new one.
		paintGC := gc
		if paintGC == 0 {
			newGC, err := xproto.NewGcontextId(conn)
			if err != nil {
				return fmt.Errorf("x11: NewGcontextId: %w", err)
			}
			err = xproto.CreateGCChecked(conn, newGC, xproto.Drawable(window), 0, nil).Check()
			if err != nil {
				return fmt.Errorf("x11: CreateGC: %w", err)
			}
			paintGC = newGC

			// Free the temporary GC after the paint.
			defer xproto.FreeGC(conn, paintGC)
		}

		// Set the GC foreground to the placeholder colour.
		pixel := uint32(color[2])<<16 | uint32(color[1])<<8 | uint32(color[0])
		xproto.ChangeGC(conn, paintGC, xproto.GcForeground, []uint32{pixel})

		// Fill the whole window rectangle.
		err := xproto.PolyFillRectangleChecked(conn, xproto.Drawable(window), paintGC, []xproto.Rectangle{
			{X: 0, Y: 0, Width: uint16(w), Height: uint16(h)},
		}).Check()
		if err != nil {
			return fmt.Errorf("x11: PolyFillRectangle: %w", err)
		}

		return nil
	}

	return &Renderer{
		conn:   conn,
		window: window,
		gc:     gc,
		width:  width,
		height: height,
		seams:  seams,
	}
}

// NewRendererWithSeams creates a Renderer with injectable seams for
// testing. The connection and window may be nil when testing through
// the seam layer.
func NewRendererWithSeams(seams RendererSeams, width, height int) *Renderer {
	return &Renderer{
		seams:  seams,
		width:  width,
		height: height,
	}
}

// Render fills the X11 window with the placeholder colour.
//
// The RenderFrame is accepted for API compatibility; the placeholder
// renderer ignores the frame content and always paints the entire
// window with PlaceholderColor. Real rendering (TASK-016) will
// process the draw ops.
func (r *Renderer) Render(frame render.RenderFrame) error {
	if r.closed {
		return fmt.Errorf("x11: renderer is closed")
	}

	if r.conn == nil {
		// When no connection is available (e.g. in test with
		// a fake paint seam), just invoke the seam directly.
		return r.seams.Paint(r.width, r.height, PlaceholderColor)
	}

	return r.seams.Paint(r.width, r.height, PlaceholderColor)
}

// Close marks the renderer as closed. It does not own the X11
// connection or window; those are closed by the driver.
func (r *Renderer) Close() error {
	r.closed = true
	return nil
}

// Seams returns the renderer's injectable function pointers,
// allowing callers to inspect or override seam functions.
func (r *Renderer) Seams() RendererSeams {
	return r.seams
}
