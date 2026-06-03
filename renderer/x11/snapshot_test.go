//go:build !nox11

package x11

import (
	"bytes"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"toolkit/renderer/headless"
)

// ---------------------------------------------------------------------------
// Fake GetImageFunc helpers
// ---------------------------------------------------------------------------

// fakeGetImage returns a GetImageFunc that produces deterministic BGR
// pixel data for the given dimensions. Each pixel is a solid colour
// defined by the BGR byte triplet.
//
// For depth 24: 4 bytes per pixel (B,G,R,padding).
// For depth 32: 4 bytes per pixel (B,G,R,A).
func fakeGetImage(width, height int, depth byte, r, g, b, a byte) GetImageFunc {
	return func(x, y, w, h int) ([]byte, byte, error) {
		if w != width || h != height {
			w, h = width, height
		}
		data := make([]byte, w*h*4)
		for py := 0; py < h; py++ {
			for px := 0; px < w; px++ {
				idx := (py*w + px) * 4
				data[idx+0] = b // B
				data[idx+1] = g // G
				data[idx+2] = r // R
				if depth >= 32 {
					data[idx+3] = a
				} else {
					data[idx+3] = 0 // padding, unused
				}
			}
		}
		return data, depth, nil
	}
}

// fakeGetImageFail returns a GetImageFunc that always returns an error.
func fakeGetImageFail() GetImageFunc {
	return func(x, y, width, height int) ([]byte, byte, error) {
		return nil, 0, errors.New("fake: GetImage failed")
	}
}

// fakeGetImageShort returns a GetImageFunc that returns fewer bytes than
// expected (simulates a truncated reply).
func fakeGetImageShort(width, height int) GetImageFunc {
	return func(x, y, w, h int) ([]byte, byte, error) {
		return make([]byte, 4), 24, nil // way too short
	}
}

// ---------------------------------------------------------------------------
// CaptureWindowPixels tests
// ---------------------------------------------------------------------------

// TestCaptureWindowPixels_Depth24 verifies that depth 24 BGR pixel data
// is correctly converted to RGBA (R=byte2, G=byte1, B=byte0, A=255).
func TestCaptureWindowPixels_Depth24(t *testing.T) {
	getImage := fakeGetImage(4, 4, 24, 255, 128, 64, 0)

	buf, err := CaptureWindowPixels(getImage, 4, 4)
	if err != nil {
		t.Fatalf("CaptureWindowPixels error: %v", err)
	}
	if buf.Width != 4 || buf.Height != 4 {
		t.Fatalf("buf dims = %dx%d, want 4x4", buf.Width, buf.Height)
	}

	// Check first pixel: BGR(64,128,255) -> RGBA(255,128,64,255)
	want := []byte{255, 128, 64, 255}
	for i := 0; i < 4; i++ {
		if buf.Pixels[i] != want[i] {
			t.Errorf("pixel[0] byte %d = %d, want %d", i, buf.Pixels[i], want[i])
		}
	}

	// Check that all pixels are the same for this uniform fill.
	for i := 4; i < len(buf.Pixels); i += 4 {
		if buf.Pixels[i+0] != 255 || buf.Pixels[i+1] != 128 || buf.Pixels[i+2] != 64 || buf.Pixels[i+3] != 255 {
			t.Errorf("pixel[%d] = %d,%d,%d,%d, want 255,128,64,255",
				i/4, buf.Pixels[i+0], buf.Pixels[i+1], buf.Pixels[i+2], buf.Pixels[i+3])
			break
		}
	}
}

// TestCaptureWindowPixels_Depth32 verifies that depth 32 BGRA pixel data
// is correctly converted to RGBA (alpha preserved).
func TestCaptureWindowPixels_Depth32(t *testing.T) {
	getImage := fakeGetImage(2, 2, 32, 50, 100, 200, 128)

	buf, err := CaptureWindowPixels(getImage, 2, 2)
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	// BGR(200,100,50) -> RGB(50,100,200), alpha=128
	want := []byte{50, 100, 200, 128}
	for i := 0; i < 4; i++ {
		if buf.Pixels[i] != want[i] {
			t.Errorf("pixel[0] byte %d = %d, want %d", i, buf.Pixels[i], want[i])
		}
	}
}

// TestCaptureWindowPixels_ErrorPropagation verifies that errors from
// GetImage are propagated.
func TestCaptureWindowPixels_ErrorPropagation(t *testing.T) {
	getImage := fakeGetImageFail()
	_, err := CaptureWindowPixels(getImage, 10, 10)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "GetImage") {
		t.Errorf("error = %v, want GetImage-related error", err)
	}
}

// TestCaptureWindowPixels_ShortData verifies that truncated GetImage
// replies return an error.
func TestCaptureWindowPixels_ShortData(t *testing.T) {
	getImage := fakeGetImageShort(100, 100)
	_, err := CaptureWindowPixels(getImage, 100, 100)
	if err == nil {
		t.Fatal("expected error for short data, got nil")
	}
}

// TestCaptureWindowPixels_SmallSize verifies that a 1x1 window produces
// a 1x1 buffer (the minimum PixelBuffer size).
func TestCaptureWindowPixels_SmallSize(t *testing.T) {
	getImage := fakeGetImage(1, 1, 24, 255, 0, 0, 0)
	buf, err := CaptureWindowPixels(getImage, 1, 1)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if buf.Width != 1 || buf.Height != 1 {
		t.Errorf("size: got %dx%d, want 1x1", buf.Width, buf.Height)
	}
	if len(buf.Pixels) != 4 {
		t.Errorf("got %d pixels, want 4", len(buf.Pixels))
	}
}

// ---------------------------------------------------------------------------
// EncodePixelsToPNG tests
// ---------------------------------------------------------------------------

// TestEncodePixelsToPNG_DecodeRoundTrip verifies that RGBA pixels
// encoded to PNG decode back to identical pixel data.
func TestEncodePixelsToPNG_DecodeRoundTrip(t *testing.T) {
	width, height := 8, 8
	pixels := make([]byte, width*height*4)
	// Fill with a simple pattern: red, green, blue, white, black, yellow, cyan, magenta
	colors := [][4]byte{
		{255, 0, 0, 255},     // red
		{0, 255, 0, 255},     // green
		{0, 0, 255, 255},     // blue
		{255, 255, 255, 255}, // white
		{0, 0, 0, 255},       // black
		{255, 255, 0, 255},   // yellow
		{0, 255, 255, 255},   // cyan
		{128, 128, 128, 255}, // gray
	}
	for i, c := range colors {
		copy(pixels[i*4:], c[:])
	}

	data, err := EncodePixelsToPNG(width, height, pixels)
	if err != nil {
		t.Fatalf("EncodePixelsToPNG: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("PNG data is empty")
	}

	// Decode and verify.
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("png decode: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != width || bounds.Dy() != height {
		t.Fatalf("decode dims = %dx%d, want %dx%d", bounds.Dx(), bounds.Dy(), width, height)
	}

	// Verify each pixel.
	for i, c := range colors {
		r, g, b, a := img.At(i%width, i/width).RGBA()
		if r != uint32(c[0])*0x101 || g != uint32(c[1])*0x101 || b != uint32(c[2])*0x101 || a != uint32(c[3])*0x101 {
			t.Errorf("pixel %d: got RGBA(%d,%d,%d,%d), want (%d,%d,%d,%d)",
				i, r/0x101, g/0x101, b/0x101, a/0x101,
				c[0], c[1], c[2], c[3])
		}
	}
}

// TestEncodePixelsToPNG_Empty produces an empty 1x1 PNG.
func TestEncodePixelsToPNG_1x1(t *testing.T) {
	data, err := EncodePixelsToPNG(1, 1, []byte{0, 0, 0, 255})
	if err != nil {
		t.Fatalf("EncodePixelsToPNG: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("PNG data is empty")
	}
}

// ---------------------------------------------------------------------------
// SavePixelsToPNG tests
// ---------------------------------------------------------------------------

// TestSavePixelsToPNG_WritesFile verifies that SavePixelsToPNG produces
// a valid PNG file on disk that round-trips through the existing PNG
// package.
func TestSavePixelsToPNG_WritesFile(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.png")

	pixels := make([]byte, 4*4*4)
	for i := range pixels {
		pixels[i] = 128
	}

	err := SavePixelsToPNG(4, 4, pixels, path)
	if err != nil {
		t.Fatalf("SavePixelsToPNG: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("saved PNG is empty")
	}

	// Read back and verify via the existing headless PNG loader.
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer f.Close()

	decoded, err := png.Decode(f)
	if err != nil {
		t.Fatalf("png decode: %v", err)
	}
	if decoded.Bounds().Dx() != 4 || decoded.Bounds().Dy() != 4 {
		t.Errorf("decoded size = %dx%d, want 4x4", decoded.Bounds().Dx(), decoded.Bounds().Dy())
	}
}

// ---------------------------------------------------------------------------
// ConvertX11PixelsToRGBA unit tests
// ---------------------------------------------------------------------------

// TestConvertX11PixelsToRGBA_GreenPixel verifies pixel conversion from
// BGR to RGBA. The X11 BGR pixel (0,255,0,0) should become RGBA(0,255,0,255).
func TestConvertX11PixelsToRGBA_GreenPixel(t *testing.T) {
	raw := make([]byte, 1*1*4)
	raw[0] = 0   // B
	raw[1] = 255 // G
	raw[2] = 0   // R
	raw[3] = 0   // padding

	out := make([]byte, 1*1*4)
	convertX11PixelsToRGBA(out, raw, 1, 1, 24)

	if out[0] != 0 || out[1] != 255 || out[2] != 0 || out[3] != 255 {
		t.Errorf("converted pixel = %d,%d,%d,%d, want 0,255,0,255",
			out[0], out[1], out[2], out[3])
	}
}

// TestConvertX11PixelsToRGBA_NonSquare verifies conversion on a 3x5
// non-square rectangle (different stride handling).
func TestConvertX11PixelsToRGBA_NonSquare(t *testing.T) {
	w, h := 3, 5
	bgr := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := (y*w + x) * 4
			bgr[idx+0] = byte(x * 50) // B
			bgr[idx+1] = byte(y * 30) // G
			bgr[idx+2] = 200          // R
		}
	}

	rgba := make([]byte, w*h*4)
	convertX11PixelsToRGBA(rgba, bgr, w, h, 24)

	// Verify bottom-right pixel.
	expectedR := byte(200)
	expectedG := byte((h - 1) * 30)
	expectedB := byte((w - 1) * 50)
	idx := (h-1)*w + w - 1
	rgbaIdx := idx * 4
	if rgba[rgbaIdx+0] != expectedR || rgba[rgbaIdx+1] != expectedG || rgba[rgbaIdx+2] != expectedB || rgba[rgbaIdx+3] != 255 {
		t.Errorf("(%d,%d) pixel = %d,%d,%d,%d, want %d,%d,%d,255",
			w-1, h-1, rgba[rgbaIdx+0], rgba[rgbaIdx+1], rgba[rgbaIdx+2], rgba[rgbaIdx+3],
			expectedR, expectedG, expectedB)
	}
}

// ---------------------------------------------------------------------------
// Integration: CaptureWindowPixels + headless PNG round-trip
// ---------------------------------------------------------------------------

// TestCaptureWindowPixels_SaveRoundTrip verifies that captured pixels
// can be saved to PNG and loaded back via the existing headless package.
func TestCaptureWindowPixels_SaveRoundTrip(t *testing.T) {
	getImage := fakeGetImage(16, 16, 24, 30, 60, 90, 0)

	buf, err := CaptureWindowPixels(getImage, 16, 16)
	if err != nil {
		t.Fatalf("CaptureWindowPixels: %v", err)
	}

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "capture.png")
	if err := headless.SavePNG(buf, path); err != nil {
		t.Fatalf("SavePNG: %v", err)
	}

	loaded, err := headless.LoadPNG(path)
	if err != nil {
		t.Fatalf("LoadPNG: %v", err)
	}

	if loaded.Width != 16 || loaded.Height != 16 {
		t.Errorf("loaded dims = %dx%d, want 16x16", loaded.Width, loaded.Height)
	}

	// Verify loaded pixels match: should be RGBA(30,60,90,255).
	want := []byte{30, 60, 90, 255}
	for i := 0; i < 4; i++ {
		if loaded.Pixels[i] != want[i] {
			t.Errorf("loaded pixel[0] byte %d = %d, want %d", i, loaded.Pixels[i], want[i])
			break
		}
	}
}

// go-doc lint: ensure the package compiles with the expected exports.
var _ = SaveWindowPNG
var _ = EncodeWindowPNG
var _ = NewGetImageFromConn

// ---------------------------------------------------------------------------
// CheckX11Env tests
// ---------------------------------------------------------------------------

// TestCheckX11Env_DisplaySet verifies that CheckX11Env succeeds when
// DISPLAY is set. The test sets DISPLAY temporarily to ensure the
// check passes regardless of the actual test environment.
func TestCheckX11Env_DisplaySet(t *testing.T) {
	t.Setenv("DISPLAY", ":99")
	err := CheckX11Env()
	if err != nil {
		t.Fatalf("CheckX11Env with DISPLAY set: %v", err)
	}
}

// TestCheckX11Env_NoDisplayOrXvfb verifies that CheckX11Env fails when
// neither DISPLAY is set nor Xvfb is on PATH. The test unsets DISPLAY
// and checks that the returned error is ErrNoDisplay.
func TestCheckX11Env_NoDisplayOrXvfb(t *testing.T) {
	t.Setenv("DISPLAY", "")
	err := CheckX11Env()
	if err == nil {
		t.Skip("Xvfb is on PATH in this environment; cannot test no-display case")
	}
	if !errors.Is(err, ErrNoDisplay) {
		t.Errorf("error = %v, want ErrNoDisplay", err)
	}
}
