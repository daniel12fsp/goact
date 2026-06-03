package resource

import (
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"toolkit/core"
	imgprovider "toolkit/image"
)

func TestHandleString(t *testing.T) {
	t.Parallel()
	h := Handle{Path: "fonts/regular.ttf"}
	if got := h.String(); got != "fonts/regular.ttf" {
		t.Fatalf("Handle.String() = %q, want %q", got, "fonts/regular.ttf")
	}
}

func TestHandleZeroValue(t *testing.T) {
	t.Parallel()
	var h Handle
	if h.Path != "" {
		t.Fatalf("expected zero Handle to have empty Path, got %q", h.Path)
	}
}

func TestErrorNotFound(t *testing.T) {
	t.Parallel()
	err := Error{
		Handle:  Handle{Path: "missing.png"},
		Kind:    ErrorKindNotFound,
		Message: "file not found",
	}
	if !errors.Is(err, err) {
		t.Fatal("Error should be an error")
	}
	if err.Kind != ErrorKindNotFound {
		t.Fatalf("expected ErrorKindNotFound, got %v", err.Kind)
	}
	got := err.Error()
	if got != "resource missing.png: file not found" {
		t.Fatalf("Error() = %q", got)
	}
}

func TestErrorWithCause(t *testing.T) {
	t.Parallel()
	cause := errors.New("permission denied")
	err := Error{
		Handle:  Handle{Path: "config.yaml"},
		Kind:    ErrorKindIO,
		Message: "read failed",
		Cause:   cause,
	}
	if !errors.Is(err, cause) {
		t.Fatal("errors.Is should unwrap to cause")
	}
	got := err.Error()
	if got != "resource config.yaml: read failed: permission denied" {
		t.Fatalf("Error() = %q, want suffix 'permission denied'", got)
	}
}

func TestErrorKindZeroValue(t *testing.T) {
	t.Parallel()
	var e Error
	if e.Kind != ErrorKindUnknown {
		t.Fatalf("expected zero ErrorKind to be ErrorKindUnknown (0), got %v", e.Kind)
	}
}

func TestLoaderInterface(t *testing.T) {
	t.Parallel()
	// Ensure Loader is structurally sound at compile time.
	var _ Loader[[]byte] = &mockLoader{}
}

type mockLoader struct{}

func (m *mockLoader) Load(handle Handle) ([]byte, error) {
	if handle.Path == "" {
		return nil, Error{
			Handle:  handle,
			Kind:    ErrorKindInvalid,
			Message: "empty path",
		}
	}
	return []byte("data"), nil
}

func TestMockLoaderSuccess(t *testing.T) {
	t.Parallel()
	l := &mockLoader{}
	data, err := l.Load(Handle{Path: "test.bin"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != "data" {
		t.Fatalf("expected 'data', got %q", string(data))
	}
}

func TestMockLoaderFailure(t *testing.T) {
	t.Parallel()
	l := &mockLoader{}
	_, err := l.Load(Handle{})
	if err == nil {
		t.Fatal("expected error for empty path")
	}
	var rErr Error
	if !errors.As(err, &rErr) {
		t.Fatalf("expected resource.Error, got %T", err)
	}
	if rErr.Kind != ErrorKindInvalid {
		t.Fatalf("expected ErrorKindInvalid, got %v", rErr.Kind)
	}
}

// ──────────────────────────────────────────────
// Image Provider Loader adapter tests
// ──────────────────────────────────────────────

// imageProviderLoader wraps an image.Provider as a resource.Loader[core.PixelImageProvider].
type imageProviderLoader struct {
	provider *imgprovider.Provider
}

func (l *imageProviderLoader) Load(handle Handle) (core.PixelImageProvider, error) {
	h, err := l.provider.Load(handle.Path)
	if err != nil {
		// Not cached — warm on demand.
		if warmErr := l.provider.Warm(handle.Path); warmErr != nil {
			return nil, Error{
				Handle:  handle,
				Kind:    ErrorKindNotFound,
				Message: warmErr.Error(),
				Cause:   warmErr,
			}
		}
		h, err = l.provider.Load(handle.Path)
		if err != nil {
			return nil, Error{
				Handle:  handle,
				Kind:    ErrorKindIO,
				Message: err.Error(),
				Cause:   err,
			}
		}
	}

	pip, err := l.provider.Get(h)
	if err != nil {
		return nil, Error{
			Handle:  handle,
			Kind:    ErrorKindInvalid,
			Message: err.Error(),
			Cause:   err,
		}
	}
	return pip, nil
}

func TestImageProviderLoaderPreWarmed(t *testing.T) {
	t.Parallel()
	img := imgprovider.NewProvider()
	path := encodeTestPNG(t, 4, 4)

	if err := img.Warm(path); err != nil {
		t.Fatalf("Warm: %v", err)
	}

	loader := &imageProviderLoader{provider: img}
	pip, err := loader.Load(Handle{Path: path})
	if err != nil {
		t.Fatalf("Load: unexpected error: %v", err)
	}

	w, h := pip.Size()
	if w != 4 || h != 4 {
		t.Errorf("Size: want (4,4), got (%d,%d)", w, h)
	}

	pixels := pip.Pixels()
	if len(pixels) != 4*4*4 {
		t.Fatalf("pixel buffer: want %d bytes, got %d", 4*4*4, len(pixels))
	}
}

func TestImageProviderLoaderMissingFile(t *testing.T) {
	t.Parallel()
	img := imgprovider.NewProvider()
	loader := &imageProviderLoader{provider: img}

	_, err := loader.Load(Handle{Path: "/nonexistent/missing.png"})
	if err == nil {
		t.Fatal("expected error for missing file")
	}

	var rErr Error
	if !errors.As(err, &rErr) {
		t.Fatalf("expected resource.Error, got %T", err)
	}
	if rErr.Kind != ErrorKindNotFound {
		t.Errorf("error kind: want %v, got %v", ErrorKindNotFound, rErr.Kind)
	}
}

// encodeTestPNG creates a small solid-red PNG file and returns its path.
func encodeTestPNG(t *testing.T, width, height int) string {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	// Fill with solid red.
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
		}
	}

	dir := t.TempDir()
	path := filepath.Clean(filepath.Join(dir, "test.png"))
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	defer f.Close()

	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode PNG: %v", err)
	}
	return path
}
