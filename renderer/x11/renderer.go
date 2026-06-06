//go:build !nox11

// Package x11 — real X11 renderer with app-tree rasterization.
//
// This file is only compiled when the nox11 build tag is absent.
// It provides a Renderer that processes layout draw operations and
// renders them into an X11 window using xgb/xproto primitives.
//
// This is the default interactive renderer path. Command wiring
// selects X11 by default; the rasterizer (raster.go) handles the
// actual drawing, replacing the earlier placeholder-only paint.
//
// Seams are injectable: tests replace the rasterizer to verify
// the renderer behaviour without connecting to an X display.
package x11

import (
	"toolkit/ferror"

	xgb "github.com/BurntSushi/xgb"
	"github.com/BurntSushi/xgb/xproto"

	"toolkit/flex"
	"toolkit/font"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/styles"

	adapter "toolkit/adapter/headless"
)

// RasterizeFunc is the seam function type for rasterizing layout draw
// ops into the X11 window. Tests replace this to verify behaviour
// without an X display.
type RasterizeFunc func(ops []layout.DrawOp) error

// Renderer fills an X11 window with rasterized app-tree content.
//
// The renderer owns a Rasterizer that converts layout.DrawOp slices
// into xproto drawing commands. In production the rasterizer uses
// the real connection; in tests the seam is replaced.
type Renderer struct {
	conn   *xgb.Conn
	window xproto.Window
	gc     xproto.Gcontext
	width  int
	height int
	seams  RendererSeams
	closed bool

	// rasterizer is the real xgb-based rasterizer used in production.
	rasterizer *Rasterizer

	// rasterizeFunc is the seam function. When nil, NewRendererWithSeams
	// sets a no-op seam; NewRenderer sets it to call r.rasterizer.Rasterize.
	rasterizeFunc RasterizeFunc
}

// NewRenderer creates a Renderer that draws into the given X11 window
// using a real Rasterizer.
//
// The connection and window must already be initialised by the X11
// driver. The GC is used for fill operations. The renderer does not
// own the connection or window lifecycle.
//
// If gc is 0, a temporary GC is created for each render call.
func NewRenderer(conn *xgb.Conn, window xproto.Window, gc xproto.Gcontext, width, height int) *Renderer {
	rast := NewRasterizer(conn, window, width, height, nil)

	r := &Renderer{
		conn:       conn,
		window:     window,
		gc:         gc,
		width:      width,
		height:     height,
		seams:      DefaultRendererSeams(),
		rasterizer: rast,
	}

	// Wire the real rasterize seam.
	r.rasterizeFunc = func(ops []layout.DrawOp) error {
		return rast.Rasterize(ops, gc)
	}

	return r
}

// NewRendererWithSeams creates a Renderer with injectable seams for
// testing. The connection and window may be nil when testing through
// the seam layer. The rasterizeFunc seam defaults to a no-op.
func NewRendererWithSeams(seams RendererSeams, width, height int) *Renderer {
	return &Renderer{
		seams:         seams,
		width:         width,
		height:        height,
		rasterizeFunc: func(ops []layout.DrawOp) error { return nil },
	}
}

// Render processes a RenderFrame and draws the app tree into the X11
// window. It converts the frame's DrawOps to layout.DrawOps and passes
// them to the rasterizer (or the injected seam in tests).
//
// When the frame has no draw ops, the renderer falls back to the
// placeholder paint seam for backward compatibility.
func (r *Renderer) Render(frame render.RenderFrame) error {
	if r.closed {
		return ferror.Errorf("x11", "Render", "closed", nil)
	}

	if len(frame.DrawOps) == 0 {
		// Fall back to placeholder paint when no draw ops are provided.
		if r.seams.Paint != nil {
			return r.seams.Paint(r.width, r.height, PlaceholderColor)
		}
		return nil
	}

	ldo := make([]layout.DrawOp, 0, len(frame.DrawOps)*3)
	for _, op := range frame.DrawOps {
		ldo = append(ldo, convertToLayoutDrawOps(op)...)
	}

	return r.rasterizeFunc(ldo)
}

// Rasterize is a convenience method that passes layout.DrawOps directly
// to the rasterizer. This is used by apps that already build layout
// draw ops (via layout.BuildDrawOps) and want to render them without
// the RenderFrame conversion step.
func (r *Renderer) Rasterize(ops []layout.DrawOp) error {
	if r.closed {
		return ferror.Errorf("x11", "Rasterize", "closed", nil)
	}
	return r.rasterizeFunc(ops)
}

// SetFontProvider sets the font provider on the underlying rasterizer.
// Text ops are no-ops when no font provider is set.
func (r *Renderer) SetFontProvider(fp font.Provider) {
	if r.rasterizer != nil {
		r.rasterizer.SetFontProvider(fp)
	}
}

// CaptureWindow reads back the X11 window's rendered pixels via GetImage
// and returns them as an RGBA PixelBuffer. The returned buffer can be
// saved as PNG via renderer/headless.SavePNG.
//
// This is used by --snapshot mode: after rendering one frame through the
// real X11 pipeline, the window contents are captured and saved to a PNG
// file.
//
// Returns an error if the renderer is closed or the GetImage request fails.
func (r *Renderer) CaptureWindow() (*adapter.PixelBuffer, error) {
	if r.closed {
		return nil, ferror.Errorf("x11", "CaptureWindow", "closed", nil)
	}

	reply, err := xproto.GetImage(
		r.conn,
		xproto.ImageFormatZPixmap,
		xproto.Drawable(r.window),
		0, 0,
		uint16(r.width), uint16(r.height),
		0xFFFFFFFF,
	).Reply()
	if err != nil {
		return nil, ferror.Errorf("x11", "CaptureWindow", "GetImage", err)
	}

	buf := adapter.NewPixelBuffer(r.width, r.height)
	getImageDataToRGBA(buf.Pixels, reply.Data, r.width, r.height, reply.Depth)
	return buf, nil
}

// getImageDataToRGBA converts raw X11 GetImage pixel data (BGR/BGRA,
// little-endian TrueColor format) into RGBA. The output buffer must be
// exactly width * height * 4 bytes.
//
// X11 ZPixmap format on little-endian TrueColor stores each pixel as a
// 32-bit word where:
//   - byte 0 = Blue
//   - byte 1 = Green
//   - byte 2 = Red
//   - byte 3 = Alpha (depth 32) or unused/padding (depth 24)
//
// For depth 24, alpha is set to 255.
func getImageDataToRGBA(out, raw []byte, width, height int, depth byte) {
	stride := width * 4
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			srcIdx := y*stride + x*4
			dstIdx := (y*width + x) * 4

			out[dstIdx+0] = raw[srcIdx+2] // R
			out[dstIdx+1] = raw[srcIdx+1] // G
			out[dstIdx+2] = raw[srcIdx+0] // B

			if depth >= 32 {
				out[dstIdx+3] = raw[srcIdx+3] // A
			} else {
				out[dstIdx+3] = 255 // fully opaque
			}
		}
	}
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

// ---------------------------------------------------------------------------
// Conversion helpers
// ---------------------------------------------------------------------------

// convertToLayoutDrawOps converts a single render.DrawOp into one or more
// layout.DrawOps by extracting position and kind from the typed payload.
func convertToLayoutDrawOps(op render.DrawOp) []layout.DrawOp {
	switch op.Type {
	case render.DrawOpFill:
		return convertFillToLayout(op)
	case render.DrawOpText:
		return convertTextToLayout(op)
	case render.DrawOpRect:
		return convertRectToLayout(op)
	case render.DrawOpClear:
		return convertFillToLayout(op)
	default:
		return nil
	}
}

// convertFillToLayout converts a fill op to a layout rect op.
func convertFillToLayout(op render.DrawOp) []layout.DrawOp {
	var x, y, w, h int
	if p, ok := op.Payload.(render.DrawFillPayload); ok {
		x, y, w, h = p.X, p.Y, p.Width, p.Height
	}

	return []layout.DrawOp{
		{
			Kind:        layout.DrawOpRect,
			Rect:        flex.Rect{X: float64(x), Y: float64(y), Width: float64(w), Height: float64(h)},
			Style:       op.Style,
			InstanceKey: op.InstanceKey,
			Z:           op.Z,
			Payload:     op.Payload,
		},
	}
}

// convertTextToLayout converts a text op to a layout text op.
func convertTextToLayout(op render.DrawOp) []layout.DrawOp {
	var x, y, size int
	var text string

	if p, ok := op.Payload.(render.DrawTextPayload); ok {
		x, y = p.X, p.Y
		text = p.Text
		size = p.Size
	}
	if text == "" {
		return nil
	}

	return []layout.DrawOp{
		{
			Kind:        layout.DrawOpText,
			Rect:        flex.Rect{X: float64(x), Y: float64(y), Width: 100, Height: float64(size)},
			Style:       op.Style,
			InstanceKey: op.InstanceKey,
			Z:           op.Z,
			Data:        text,
			Payload:     op.Payload,
		},
	}
}

// convertRectToLayout converts a rect outline to four border ops.
func convertRectToLayout(op render.DrawOp) []layout.DrawOp {
	var x, y, w, h, sw int
	if p, ok := op.Payload.(render.DrawRectPayload); ok {
		x, y, w, h = p.X, p.Y, p.Width, p.Height
		sw = p.StrokeWidth
	}
	if sw <= 0 {
		sw = 1
	}
	bw := float64(sw)

	r := flex.Rect{X: float64(x), Y: float64(y), Width: float64(w), Height: float64(h)}
	return []layout.DrawOp{
		{Kind: layout.DrawOpBorder, Rect: flexRect(r.X, r.Y, r.Width, bw), Style: op.Style, InstanceKey: op.InstanceKey, Z: op.Z, Data: layout.BorderDesc{Top: bw}},
		{Kind: layout.DrawOpBorder, Rect: flexRect(r.X, r.Y+r.Height-bw, r.Width, bw), Style: op.Style, InstanceKey: op.InstanceKey, Z: op.Z, Data: layout.BorderDesc{Bottom: bw}},
		{Kind: layout.DrawOpBorder, Rect: flexRect(r.X, r.Y, bw, r.Height), Style: op.Style, InstanceKey: op.InstanceKey, Z: op.Z, Data: layout.BorderDesc{Left: bw}},
		{Kind: layout.DrawOpBorder, Rect: flexRect(r.X+r.Width-bw, r.Y, bw, r.Height), Style: op.Style, InstanceKey: op.InstanceKey, Z: op.Z, Data: layout.BorderDesc{Right: bw}},
	}
}

// flexRect constructs a flex.Rect value.
func flexRect(x, y, w, h float64) flex.Rect {
	return flex.Rect{X: x, Y: y, Width: w, Height: h}
}

// RasterizerFromRenderer returns the Rasterizer used by the renderer,
// or nil if the renderer was created with seams and no concrete rasterizer.
func RasterizerFromRenderer(r *Renderer) *Rasterizer {
	return r.rasterizer
}

// compile-time check: ensure styles is imported.
var _ = styles.ID("")
