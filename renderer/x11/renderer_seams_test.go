package x11

import (
	"errors"
	"testing"

	"toolkit/core"
	"toolkit/font"
)

// ---------------------------------------------------------------------------
// Default seam implementations
// ---------------------------------------------------------------------------

func TestDefaultRendererSeamsCreateTexture(t *testing.T) {
	s := DefaultRendererSeams()
	id, err := s.Texture.CreateTexture(core.ImageData{
		Width:  64,
		Height: 64,
		Format: core.ImageRGBA8,
		Pixels: make([]byte, 64*64*4),
	})
	if !errors.Is(err, ErrGLTextureCreate) {
		t.Errorf("CreateTexture error = %v, want %v", err, ErrGLTextureCreate)
	}
	if id != 0 {
		t.Errorf("CreateTexture id = %d, want 0", id)
	}
}

func TestDefaultRendererSeamsDeleteTexture(t *testing.T) {
	s := DefaultRendererSeams()
	// Must not panic.
	s.Texture.DeleteTexture(42)
}

func TestDefaultRendererSeamsCreateAtlas(t *testing.T) {
	s := DefaultRendererSeams()
	face, err := font.BitmapProvider().Face("bitmap", 12)
	if err != nil {
		t.Fatal(err)
	}
	id, err := s.Font.CreateAtlas(face)
	if !errors.Is(err, ErrGLFontAtlasCreate) {
		t.Errorf("CreateAtlas error = %v, want %v", err, ErrGLFontAtlasCreate)
	}
	if id != 0 {
		t.Errorf("CreateAtlas id = %d, want 0", id)
	}
}

func TestDefaultRendererSeamsDeleteAtlas(t *testing.T) {
	s := DefaultRendererSeams()
	// Must not panic.
	s.Font.DeleteAtlas(1)
}

func TestDefaultRendererSeamsUploadImage(t *testing.T) {
	s := DefaultRendererSeams()
	id, err := s.Image.UploadImage(nil)
	if !errors.Is(err, ErrGLImageUpload) {
		t.Errorf("UploadImage error = %v, want %v", err, ErrGLImageUpload)
	}
	if id != 0 {
		t.Errorf("UploadImage id = %d, want 0", id)
	}
}

func TestDefaultRendererSeamsDeleteImage(t *testing.T) {
	s := DefaultRendererSeams()
	// Must not panic.
	s.Image.DeleteImage(7)
}

// ---------------------------------------------------------------------------
// Seam injection (fake-adapter pattern)
// ---------------------------------------------------------------------------

func TestRendererSeamsAreReplaceable(t *testing.T) {
	textureCreateCalled := false
	textureDeleteCalled := false
	atlasCreateCalled := false
	atlasDeleteCalled := false
	imageUploadCalled := false
	imageDeleteCalled := false

	s := RendererSeams{
		Texture: TextureSeams{
			CreateTexture: func(data core.ImageData) (TextureID, error) {
				textureCreateCalled = true
				return 99, nil
			},
			DeleteTexture: func(id TextureID) {
				textureDeleteCalled = true
			},
		},
		Font: FontSeams{
			CreateAtlas: func(face font.Face) (FontAtlasID, error) {
				atlasCreateCalled = true
				return 42, nil
			},
			DeleteAtlas: func(id FontAtlasID) {
				atlasDeleteCalled = true
			},
		},
		Image: ImageSeams{
			UploadImage: func(prov core.PixelImageProvider) (TextureID, error) {
				imageUploadCalled = true
				return 77, nil
			},
			DeleteImage: func(id TextureID) {
				imageDeleteCalled = true
			},
		},
	}

	// Verify texture create fake.
	id, err := s.Texture.CreateTexture(core.ImageData{Width: 1, Height: 1, Format: core.ImageRGBA8, Pixels: make([]byte, 4)})
	if !textureCreateCalled {
		t.Error("CreateTexture fake was not called")
	}
	if err != nil {
		t.Errorf("CreateTexture error = %v, want nil", err)
	}
	if id != 99 {
		t.Errorf("CreateTexture id = %d, want 99", id)
	}

	// Verify texture delete fake.
	s.Texture.DeleteTexture(99)
	if !textureDeleteCalled {
		t.Error("DeleteTexture fake was not called")
	}

	// Verify atlas create fake.
	face, err := font.BitmapProvider().Face("bitmap", 12)
	if err != nil {
		t.Fatal(err)
	}
	aid, err := s.Font.CreateAtlas(face)
	if !atlasCreateCalled {
		t.Error("CreateAtlas fake was not called")
	}
	if err != nil {
		t.Errorf("CreateAtlas error = %v, want nil", err)
	}
	if aid != 42 {
		t.Errorf("CreateAtlas id = %d, want 42", aid)
	}

	// Verify atlas delete fake.
	s.Font.DeleteAtlas(42)
	if !atlasDeleteCalled {
		t.Error("DeleteAtlas fake was not called")
	}

	// Verify image upload fake.
	uid, err := s.Image.UploadImage(nil)
	if !imageUploadCalled {
		t.Error("UploadImage fake was not called")
	}
	if err != nil {
		t.Errorf("UploadImage error = %v, want nil", err)
	}
	if uid != 77 {
		t.Errorf("UploadImage id = %d, want 77", uid)
	}

	// Verify image delete fake.
	s.Image.DeleteImage(77)
	if !imageDeleteCalled {
		t.Error("DeleteImage fake was not called")
	}
}

// ---------------------------------------------------------------------------
// RendererCapabilities
// ---------------------------------------------------------------------------

func TestDefaultRendererCapabilities(t *testing.T) {
	caps := DefaultRendererCapabilities()
	if caps.GLTextures {
		t.Error("GLTextures should be false in default capabilities")
	}
	if caps.GLFontAtlases {
		t.Error("GLFontAtlases should be false in default capabilities")
	}
	if caps.GLImageUpload {
		t.Error("GLImageUpload should be false in default capabilities")
	}
	if caps.MaxTextureSize != 0 {
		t.Errorf("MaxTextureSize = %d, want 0", caps.MaxTextureSize)
	}
	if caps.MaxAtlasSize != 0 {
		t.Errorf("MaxAtlasSize = %d, want 0", caps.MaxAtlasSize)
	}
}

func TestRendererCapabilitiesPartialEnable(t *testing.T) {
	// Simulate a platform that enables textures but not font atlases.
	caps := RendererCapabilities{
		GLTextures:     true,
		GLFontAtlases:  false,
		GLImageUpload:  false,
		MaxTextureSize: 4096,
		MaxAtlasSize:   0,
	}
	if !caps.GLTextures {
		t.Error("GLTextures should be true")
	}
	if caps.GLFontAtlases {
		t.Error("GLFontAtlases should be false")
	}
	if caps.GLImageUpload {
		t.Error("GLImageUpload should be false")
	}
	if caps.MaxTextureSize != 4096 {
		t.Errorf("MaxTextureSize = %d, want 4096", caps.MaxTextureSize)
	}
}

// ---------------------------------------------------------------------------
// DiagnosticSink
// ---------------------------------------------------------------------------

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

func TestDiagnosticSinkReport(t *testing.T) {
	sink := &testSink{}

	sink.Report(SevDebug, "debug message")
	sink.Report(SevInfo, "info message")
	sink.Report(SevWarn, "warning message")
	sink.Report(SevError, "error message")

	if len(sink.reports) != 4 {
		t.Fatalf("expected 4 reports, got %d", len(sink.reports))
	}

	expected := []struct {
		sev DiagnosticSeverity
		msg string
	}{
		{SevDebug, "debug message"},
		{SevInfo, "info message"},
		{SevWarn, "warning message"},
		{SevError, "error message"},
	}

	for i, exp := range expected {
		got := sink.reports[i]
		if got.severity != exp.sev {
			t.Errorf("report[%d] severity = %v, want %v", i, got.severity, exp.sev)
		}
		if got.message != exp.msg {
			t.Errorf("report[%d] message = %q, want %q", i, got.message, exp.msg)
		}
	}
}

func TestDiagnosticSeverityString(t *testing.T) {
	tests := []struct {
		sev  DiagnosticSeverity
		want string
	}{
		{SevDebug, "DEBUG"},
		{SevInfo, "INFO"},
		{SevWarn, "WARN"},
		{SevError, "ERROR"},
		{DiagnosticSeverity(99), "UNKNOWN"},
	}
	for _, tt := range tests {
		got := tt.sev.String()
		if got != tt.want {
			t.Errorf("DiagnosticSeverity(%d).String() = %q, want %q", tt.sev, got, tt.want)
		}
	}
}

func TestDiagnosticSinkUsageInSeam(t *testing.T) {
	// Demonstrate how a DiagnosticSink could be wired through a seam.
	// This test verifies the sink receives reports when a seam function
	// is called with a sink installed.
	sink := &testSink{}

	// Create a fake texture create seam that reports diagnostics.
	seam := TextureCreateFunc(func(data core.ImageData) (TextureID, error) {
		if !data.Valid() {
			sink.Report(SevWarn, "invalid image data for texture creation")
			return 0, ErrGLTextureCreate
		}
		sink.Report(SevInfo, "texture created")
		return 1, nil
	})

	// Call with invalid data (nil pixels, zero width) -> should report warn.
	_, _ = seam(core.ImageData{})
	if len(sink.reports) != 1 {
		t.Fatalf("expected 1 diagnostic report, got %d", len(sink.reports))
	}
	if sink.reports[0].severity != SevWarn {
		t.Errorf("expected WARN severity, got %v", sink.reports[0].severity)
	}
	if sink.reports[0].message != "invalid image data for texture creation" {
		t.Errorf("message = %q, want %q", sink.reports[0].message, "invalid image data for texture creation")
	}

	// Call with valid data -> should report info.
	_, _ = seam(core.ImageData{
		Width:  1,
		Height: 1,
		Format: core.ImageRGBA8,
		Pixels: []byte{255, 0, 0, 255},
	})
	if len(sink.reports) != 2 {
		t.Fatalf("expected 2 diagnostic reports, got %d", len(sink.reports))
	}
	if sink.reports[1].severity != SevInfo {
		t.Errorf("expected INFO severity, got %v", sink.reports[1].severity)
	}
	if sink.reports[1].message != "texture created" {
		t.Errorf("message = %q, want %q", sink.reports[1].message, "texture created")
	}
}

// ---------------------------------------------------------------------------
// PaintFunc and ErrX11Paint
// ---------------------------------------------------------------------------

func TestDefaultPaintReturnsErrX11Paint(t *testing.T) {
	seams := DefaultRendererSeams()
	err := seams.Paint(100, 50, [4]uint8{0x2E, 0x3B, 0x4E, 0xFF})
	if !errors.Is(err, ErrX11Paint) {
		t.Errorf("default Paint error = %v, want %v", err, ErrX11Paint)
	}
}

func TestPaintReplacesSeam(t *testing.T) {
	called := false
	s := DefaultRendererSeams()
	s.Paint = func(width, height int, color [4]uint8) error {
		called = true
		return nil
	}
	err := s.Paint(100, 50, [4]uint8{0, 0, 0, 255})
	if err != nil {
		t.Errorf("Paint error = %v, want nil", err)
	}
	if !called {
		t.Error("Paint seam was not called")
	}
}

func TestPaintAcceptsPlaceholderColor(t *testing.T) {
	var captured [4]uint8
	s := DefaultRendererSeams()
	s.Paint = func(width, height int, color [4]uint8) error {
		captured = color
		return nil
	}

	_ = s.Paint(640, 480, PlaceholderColor)
	if captured != PlaceholderColor {
		t.Errorf("captured color = %v, want %v", captured, PlaceholderColor)
	}
}

func TestPaintPassesDimensions(t *testing.T) {
	var capW, capH int
	s := DefaultRendererSeams()
	s.Paint = func(width, height int, color [4]uint8) error {
		capW, capH = width, height
		return nil
	}

	_ = s.Paint(1024, 768, [4]uint8{255, 255, 255, 255})
	if capW != 1024 {
		t.Errorf("width = %d, want 1024", capW)
	}
	if capH != 768 {
		t.Errorf("height = %d, want 768", capH)
	}
}
