package x11

import (
	"errors"
	"testing"

	"toolkit/core"
)

// ---------------------------------------------------------------------------
// Default seam implementations
// ---------------------------------------------------------------------------

func TestDefaultImageSeamsDecode(t *testing.T) {
	s := DefaultImageSeams()
	h, err := s.DecodeImage("/nonexistent/image.png")
	if !errors.Is(err, ErrImageDecode) {
		t.Errorf("DecodeImage error = %v, want %v", err, ErrImageDecode)
	}
	if h.String() != "" {
		t.Errorf("DecodeImage handle = %q, want empty string", h.String())
	}
}

func TestDefaultImageSeamsResize(t *testing.T) {
	s := DefaultImageSeams()
	data, err := s.ResizeImage(ImageHandle{}, 100, 100)
	if !errors.Is(err, ErrImageResize) {
		t.Errorf("ResizeImage error = %v, want %v", err, ErrImageResize)
	}
	if data.Width != 0 || data.Height != 0 {
		t.Errorf("ResizeImage data = (%d, %d), want (0, 0)", data.Width, data.Height)
	}
}

func TestDefaultImageSeamsPixelAccess(t *testing.T) {
	s := DefaultImageSeams()
	prov, err := s.PixelAccess(ImageHandle{})
	if !errors.Is(err, ErrPixelAccess) {
		t.Errorf("PixelAccess error = %v, want %v", err, ErrPixelAccess)
	}
	if prov != nil {
		t.Error("PixelAccess provider should be nil")
	}
}

func TestDefaultImageSeamsRelease(t *testing.T) {
	s := DefaultImageSeams()
	// Must not panic.
	s.Release(ImageHandle{path: "test.png"})
}

// ---------------------------------------------------------------------------
// Seam injection (fake-adapter pattern)
// ---------------------------------------------------------------------------

func TestImageSeamsAreReplaceable(t *testing.T) {
	decodeCalled := false
	resizeCalled := false
	pixelAccessCalled := false
	releaseCalled := false

	s := ImageSeams{
		DecodeImage: func(path string) (ImageHandle, error) {
			decodeCalled = true
			return ImageHandle{path: path}, nil
		},
		ResizeImage: func(h ImageHandle, width, height int) (core.ImageData, error) {
			resizeCalled = true
			pixels := make([]byte, width*height*4)
			return core.ImageData{
				Width:  width,
				Height: height,
				Format: core.ImageRGBA8,
				Pixels: pixels,
			}, nil
		},
		PixelAccess: func(h ImageHandle) (core.PixelImageProvider, error) {
			pixelAccessCalled = true
			return &fakePixelProvider{width: 32, height: 32}, nil
		},
		Release: func(h ImageHandle) {
			releaseCalled = true
		},
	}

	// Verify DecodeImage fake.
	h, err := s.DecodeImage("/test/image.png")
	if !decodeCalled {
		t.Error("DecodeImage fake was not called")
	}
	if err != nil {
		t.Errorf("DecodeImage error = %v, want nil", err)
	}
	if h.String() != "/test/image.png" {
		t.Errorf("DecodeImage handle = %q, want %q", h.String(), "/test/image.png")
	}

	// Verify ResizeImage fake.
	data, err := s.ResizeImage(h, 64, 48)
	if !resizeCalled {
		t.Error("ResizeImage fake was not called")
	}
	if err != nil {
		t.Errorf("ResizeImage error = %v, want nil", err)
	}
	if data.Width != 64 || data.Height != 48 {
		t.Errorf("ResizeImage dimensions = (%d, %d), want (64, 48)", data.Width, data.Height)
	}
	if len(data.Pixels) != 64*48*4 {
		t.Errorf("ResizeImage pixel count = %d, want %d", len(data.Pixels), 64*48*4)
	}
	if data.Format != core.ImageRGBA8 {
		t.Errorf("ResizeImage format = %d, want %d", data.Format, core.ImageRGBA8)
	}

	// Verify PixelAccess fake.
	prov, err := s.PixelAccess(h)
	if !pixelAccessCalled {
		t.Error("PixelAccess fake was not called")
	}
	if err != nil {
		t.Errorf("PixelAccess error = %v, want nil", err)
	}
	if prov == nil {
		t.Fatal("PixelAccess provider should not be nil")
	}
	w, h2 := prov.Size()
	if w != 32 || h2 != 32 {
		t.Errorf("PixelAccess size = (%d, %d), want (32, 32)", w, h2)
	}
	if len(prov.Pixels()) != 32*32*4 {
		t.Errorf("PixelAccess pixel count = %d, want %d", len(prov.Pixels()), 32*32*4)
	}

	// Verify Release fake.
	s.Release(h)
	if !releaseCalled {
		t.Error("Release fake was not called")
	}
}

// testSink implements DiagnosticSink for deterministic testing.
type testSink struct {
	reports []struct {
		severity DiagnosticSeverity
		message  string
	}
}

func (s *testSink) Report(severity DiagnosticSeverity, message string) {
	s.reports = append(s.reports, struct {
		severity DiagnosticSeverity
		message  string
	}{severity, message})
}

// fakePixelProvider implements core.PixelImageProvider for deterministic testing.
type fakePixelProvider struct {
	width  int
	height int
}

func (f *fakePixelProvider) Size() (int, int) { return f.width, f.height }

func (f *fakePixelProvider) Pixels() []byte {
	// Return a solid white RGBA image.
	n := f.width * f.height * 4
	pixels := make([]byte, n)
	for i := 0; i < n; i += 4 {
		pixels[i+0] = 255 // R
		pixels[i+1] = 255 // G
		pixels[i+2] = 255 // B
		pixels[i+3] = 255 // A
	}
	return pixels
}

// ---------------------------------------------------------------------------
// ImageAdapterCapabilities
// ---------------------------------------------------------------------------

func TestDefaultImageAdapterCapabilities(t *testing.T) {
	caps := DefaultImageAdapterCapabilities()
	if caps.Decode {
		t.Error("Decode should be false in default capabilities")
	}
	if caps.Resize {
		t.Error("Resize should be false in default capabilities")
	}
	if caps.PixelAccess {
		t.Error("PixelAccess should be false in default capabilities")
	}
	if caps.MaxDecodeWidth != 0 {
		t.Errorf("MaxDecodeWidth = %d, want 0", caps.MaxDecodeWidth)
	}
	if caps.MaxDecodeHeight != 0 {
		t.Errorf("MaxDecodeHeight = %d, want 0", caps.MaxDecodeHeight)
	}
	if caps.SupportedFormats != nil {
		t.Errorf("SupportedFormats = %v, want nil", caps.SupportedFormats)
	}
}

func TestImageAdapterCapabilitiesPartialEnable(t *testing.T) {
	// Simulate a platform that supports decoding but not resize.
	caps := ImageAdapterCapabilities{
		Decode:           true,
		Resize:           false,
		PixelAccess:      true,
		MaxDecodeWidth:   8192,
		MaxDecodeHeight:  8192,
		SupportedFormats: []string{"png", "jpeg"},
	}
	if !caps.Decode {
		t.Error("Decode should be true")
	}
	if caps.Resize {
		t.Error("Resize should be false")
	}
	if !caps.PixelAccess {
		t.Error("PixelAccess should be true")
	}
	if caps.MaxDecodeWidth != 8192 {
		t.Errorf("MaxDecodeWidth = %d, want 8192", caps.MaxDecodeWidth)
	}
	if len(caps.SupportedFormats) != 2 {
		t.Errorf("SupportedFormats count = %d, want 2", len(caps.SupportedFormats))
	}
}

// ---------------------------------------------------------------------------
// ImageHandle
// ---------------------------------------------------------------------------

func TestImageHandleString(t *testing.T) {
	h := ImageHandle{path: "/icons/foo.png"}
	if h.String() != "/icons/foo.png" {
		t.Errorf("ImageHandle.String() = %q, want %q", h.String(), "/icons/foo.png")
	}
}

func TestImageHandleEmptyPath(t *testing.T) {
	h := ImageHandle{}
	if h.String() != "" {
		t.Errorf("empty ImageHandle.String() = %q, want %q", h.String(), "")
	}
}

// ---------------------------------------------------------------------------
// Diagnostic sink integration with image seams
// ---------------------------------------------------------------------------

func TestImageSeamsWithDiagnostics(t *testing.T) {
	// Demonstrate how a DiagnosticSink can be wired through image seams
	// to capture warnings about unavailable operations.
	sink := &testSink{}

	// Create a DecodeImage seam that reports diagnostics.
	decodeFn := ImageDecodeFunc(func(path string) (ImageHandle, error) {
		if path == "" {
			sink.Report(SevError, "empty image path")
			return ImageHandle{}, ErrImageDecode
		}
		sink.Report(SevDebug, "decoding image: "+path)
		return ImageHandle{path: path}, nil
	})

	// Call with empty path → error diagnostic.
	_, err := decodeFn("")
	if err == nil {
		t.Error("expected error for empty path")
	}
	if len(sink.reports) < 1 {
		t.Fatal("expected at least one diagnostic report")
	}
	if sink.reports[0].severity != SevError {
		t.Errorf("expected ERROR severity, got %v", sink.reports[0].severity)
	}
	if sink.reports[0].message != "empty image path" {
		t.Errorf("message = %q, want %q", sink.reports[0].message, "empty image path")
	}

	// Call with valid path → debug diagnostic.
	h, err := decodeFn("/icons/valid.png")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if h.String() != "/icons/valid.png" {
		t.Errorf("handle = %q, want %q", h.String(), "/icons/valid.png")
	}
	if len(sink.reports) < 2 {
		t.Fatal("expected at least 2 diagnostic reports")
	}
	if sink.reports[1].severity != SevDebug {
		t.Errorf("expected DEBUG severity, got %v", sink.reports[1].severity)
	}
	if sink.reports[1].message != "decoding image: /icons/valid.png" {
		t.Errorf("message = %q, want %q", sink.reports[1].message, "decoding image: /icons/valid.png")
	}
}

// ---------------------------------------------------------------------------
// Edge cases
// ---------------------------------------------------------------------------

func TestDefaultImageSeamsDecodeAllPaths(t *testing.T) {
	s := DefaultImageSeams()
	// Verify sentinel error is consistently returned.
	paths := []string{"", "/", "relative/path.png", "http://example.com/img.png"}
	for _, p := range paths {
		_, err := s.DecodeImage(p)
		if !errors.Is(err, ErrImageDecode) {
			t.Errorf("DecodeImage(%q) error = %v, want wrapped ErrImageDecode", p, err)
		}
	}
}

func TestDefaultImageSeamsResizeAllDimensions(t *testing.T) {
	s := DefaultImageSeams()
	tests := []struct {
		w, h int
	}{
		{0, 0},
		{-1, -1},
		{100, 200},
		{1, 1},
	}
	for _, tt := range tests {
		_, err := s.ResizeImage(ImageHandle{path: "test.png"}, tt.w, tt.h)
		if !errors.Is(err, ErrImageResize) {
			t.Errorf("ResizeImage(%d, %d) error = %v, want wrapped ErrImageResize", tt.w, tt.h, err)
		}
	}
}
