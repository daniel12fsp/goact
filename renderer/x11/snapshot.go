//go:build !nox11

// Package x11 — real X11 snapshot capture.
//
// snapshot.go provides functions to read back rendered pixels from an
// X11 window (via GetImage) and save them as PNG files. This enables
// the --snapshot mode in X11, where one frame is rendered through the
// real X11 pipeline and captured to ./snapshot-<app>.png.
//
// The capture uses injectable GetImage seams so tests can verify the
// pixel conversion and PNG encoding without a real X display.
package x11

import (
	"image"
	"image/png"
	"os"
	"os/exec"
	"toolkit/ferror"

	xgb "github.com/BurntSushi/xgb"
	"github.com/BurntSushi/xgb/xproto"

	adapter "toolkit/adapter/headless"
	renderhless "toolkit/renderer/headless"
)

// GetImageFunc is an injectable seam for reading back pixels from an
// X11 drawable. The function receives the region (x,y,width,height),
// returns the raw GetImageReply bytes, depth, or an error.
//
// In production, this wraps xproto.GetImage. In tests, this is replaced
// with a fake that returns deterministic pixel data.
type GetImageFunc func(x, y, width, height int) (data []byte, depth byte, err error)

// CaptureWindowPixels reads back the rendered pixels from an X11 window
// using the given GetImageFunc and returns them as an RGBA PixelBuffer
// (4 bytes per pixel: R, G, B, A).
//
// The raw X11 pixel data (BGR/BGRA on little-endian TrueColor) is
// converted to RGBA for PNG encoding. For depth 24, the alpha byte is
// set to 255.
func CaptureWindowPixels(getImage GetImageFunc, width, height int) (*adapter.PixelBuffer, error) {
	data, depth, err := getImage(0, 0, width, height)
	if err != nil {
		return nil, ferror.Errorf("x11", "CaptureWindow", "GetImage", err)
	}

	expected := width * height * 4
	if len(data) < expected {
		return nil, ferror.ErrorfWith("x11", "CaptureWindow", nil, "insufficient_data expected=%d got=%d", expected, len(data))
	}

	buf := adapter.NewPixelBuffer(width, height)
	convertX11PixelsToRGBA(buf.Pixels, data, width, height, depth)
	return buf, nil
}

// convertX11PixelsToRGBA converts raw X11 GetImage pixel data (BGR/BGRA,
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
func convertX11PixelsToRGBA(out, raw []byte, width, height int, depth byte) {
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

// NewGetImageFromConn creates a GetImageFunc bound to an XGB connection
// and X11 window. This is the production implementation.
func NewGetImageFromConn(conn *xgb.Conn, window xproto.Window) GetImageFunc {
	return func(x, y, width, height int) ([]byte, byte, error) {
		reply, err := xproto.GetImage(
			conn,
			xproto.ImageFormatZPixmap,
			xproto.Drawable(window),
			int16(x), int16(y),
			uint16(width), uint16(height),
			0xFFFFFFFF, // plane mask: all planes
		).Reply()
		if err != nil {
			return nil, 0, ferror.Errorf("x11", "readPixels", "GetImage", err)
		}
		return reply.Data, reply.Depth, nil
	}
}

// SaveWindowPNG captures the contents of an X11 window and saves them
// as a PNG file at the given path. Existing files are overwritten.
//
// width and height are the window dimensions in pixels. The function
// uses GetImage to read back the rendered pixels.
//
// This is a convenience wrapper around CaptureWindowPixels and
// renderer/headless.SavePNG.
func SaveWindowPNG(conn *xgb.Conn, window xproto.Window, width, height int, path string) error {
	getImage := NewGetImageFromConn(conn, window)
	buf, err := CaptureWindowPixels(getImage, width, height)
	if err != nil {
		return err
	}
	return renderhless.SavePNG(buf, path)
}

// EncodeWindowPNG captures the contents of an X11 window and returns
// the PNG-encoded bytes. This is useful when the caller wants the
// PNG data in memory rather than writing to a file.
func EncodeWindowPNG(conn *xgb.Conn, window xproto.Window, width, height int) ([]byte, error) {
	getImage := NewGetImageFromConn(conn, window)
	buf, err := CaptureWindowPixels(getImage, width, height)
	if err != nil {
		return nil, err
	}
	return renderhless.EncodePNG(buf)
}

// EncodePixelsToPNG encodes raw RGBA pixel data as a PNG byte slice.
// width and height are the pixel dimensions. pixels must be exactly
// width * height * 4 bytes (R, G, B, A order).
//
// This is a standalone utility for encoding RGBA pixels to PNG when
// the caller already has pixel data and wants to avoid the X11
// dependency path.
func EncodePixelsToPNG(width, height int, pixels []byte) ([]byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	copy(img.Pix, pixels)

	var b pngBuffer
	if err := png.Encode(&b, img); err != nil {
		return nil, err
	}
	return b.bytes(), nil
}

// SavePixelsToPNG writes raw RGBA pixel data to a PNG file at the
// given path. width and height are the pixel dimensions. pixels must
// be exactly width * height * 4 bytes (R, G, B, A order).
//
// Existing files are overwritten.
func SavePixelsToPNG(width, height int, pixels []byte, path string) error {
	data, err := EncodePixelsToPNG(width, height, pixels)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// pngBuffer is a bytes.Buffer-like writer for PNG encoding.
type pngBuffer struct {
	data []byte
}

func (b *pngBuffer) Write(p []byte) (int, error) {
	b.data = append(b.data, p...)
	return len(p), nil
}

func (b *pngBuffer) bytes() []byte { return b.data }

// CheckX11Env verifies that an X11 display or Xvfb is available at runtime.
// Returns nil when either DISPLAY is set or Xvfb is on PATH.
// Returns ErrNoDisplay when neither is available.
func CheckX11Env() error {
	if os.Getenv("DISPLAY") != "" {
		return nil
	}
	if _, err := exec.LookPath("Xvfb"); err == nil {
		return nil
	}
	return ErrNoDisplay
}

// ErrNoDisplay is returned by CheckX11Env when no X11 display or Xvfb
// binary is available.
var ErrNoDisplay = ferror.Sentinel("x11", "NewRenderer", "no_display_and_no_xvfb")
