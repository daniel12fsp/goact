package image

import (
	"errors"
	stdlibimage "image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"toolkit/core"
)

// encodeTestPNG creates a temporary PNG file of the given size filled with
// the given color. Returns the file path. Caller must clean up the file.
func encodeTestPNG(t *testing.T, width, height int, c color.RGBA) string {
	t.Helper()
	img := stdlibimage.NewRGBA(stdlibimage.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, c)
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

func TestNewProvider(t *testing.T) {
	t.Parallel()
	p := NewProvider()
	if p == nil {
		t.Fatal("NewProvider returned nil")
	}
}

func TestProviderWarmAndLoad(t *testing.T) {
	t.Parallel()
	p := NewProvider()
	path := encodeTestPNG(t, 4, 4, color.RGBA{R: 255, G: 0, B: 0, A: 255})

	if err := p.Warm(path); err != nil {
		t.Fatalf("Warm: unexpected error: %v", err)
	}

	h, err := p.Load(path)
	if err != nil {
		t.Fatalf("Load after Warm: unexpected error: %v", err)
	}
	if h.path != path {
		t.Errorf("Handle path: want %q, got %q", path, h.path)
	}
	if h.String() != path {
		t.Errorf("Handle.String(): want %q, got %q", path, h.String())
	}
}

func TestProviderLoadReturnsErrNotCached(t *testing.T) {
	t.Parallel()
	p := NewProvider()

	_, err := p.Load("never-warmed.png")
	if !errors.Is(err, ErrNotCached) {
		t.Fatalf("Load on uncached path: want ErrNotCached, got %v", err)
	}
}

func TestProviderGetReturnsErrNotCached(t *testing.T) {
	t.Parallel()
	p := NewProvider()

	_, err := p.Get(Handle{path: "never-warmed.png"})
	if !errors.Is(err, ErrNotCached) {
		t.Fatalf("Get on uncached handle: want ErrNotCached, got %v", err)
	}
}

func TestProviderGetReturnsPixelImageProvider(t *testing.T) {
	t.Parallel()
	p := NewProvider()
	path := encodeTestPNG(t, 2, 2, color.RGBA{R: 128, G: 64, B: 32, A: 255})

	if err := p.Warm(path); err != nil {
		t.Fatalf("Warm: %v", err)
	}

	h, err := p.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	pip, err := p.Get(h)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	w, hh := pip.Size()
	if w != 2 || hh != 2 {
		t.Errorf("Size: want (2,2), got (%d,%d)", w, hh)
	}

	pixels := pip.Pixels()
	expectedLen := 2 * 2 * 4
	if len(pixels) != expectedLen {
		t.Fatalf("Pixels len: want %d, got %d", expectedLen, len(pixels))
	}

	// Check first pixel (top-left).
	r, g, b, a := pixels[0], pixels[1], pixels[2], pixels[3]
	if r != 128 || g != 64 || b != 32 || a != 255 {
		t.Errorf("first pixel: want (128,64,32,255), got (%d,%d,%d,%d)", r, g, b, a)
	}
}

func TestProviderSatisfiesPixelImageProviderContract(t *testing.T) {
	t.Parallel()
	// Verify that the imagePixels type satisfies the core.PixelImageProvider interface.
	var _ core.PixelImageProvider = (*imagePixels)(nil)
}

func TestProviderWarmDecodeFailure(t *testing.T) {
	t.Parallel()
	p := NewProvider()

	err := p.Warm("/nonexistent/image.png")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestProviderWarmInvalidFormat(t *testing.T) {
	t.Parallel()
	p := NewProvider()

	dir := t.TempDir()
	path := filepath.Clean(filepath.Join(dir, "not_an_image.bin"))
	if err := os.WriteFile(path, []byte("not an image"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	err := p.Warm(path)
	if err == nil {
		t.Fatal("expected error for invalid image format")
	}
}

func TestProviderWarmMultipleImages(t *testing.T) {
	t.Parallel()
	p := NewProvider()

	redPath := encodeTestPNG(t, 2, 2, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	bluePath := encodeTestPNG(t, 3, 3, color.RGBA{R: 0, G: 0, B: 255, A: 255})

	if err := p.Warm(redPath); err != nil {
		t.Fatalf("Warm red: %v", err)
	}
	if err := p.Warm(bluePath); err != nil {
		t.Fatalf("Warm blue: %v", err)
	}

	// Both should be loadable independently.
	h1, err := p.Load(redPath)
	if err != nil {
		t.Fatalf("Load red: %v", err)
	}
	h2, err := p.Load(bluePath)
	if err != nil {
		t.Fatalf("Load blue: %v", err)
	}

	pip1, _ := p.Get(h1)
	pip2, _ := p.Get(h2)

	w1, h1Size := pip1.Size()
	w2, h2Size := pip2.Size()

	if w1 != 2 || h1Size != 2 {
		t.Errorf("red size: want (2,2), got (%d,%d)", w1, h1Size)
	}
	if w2 != 3 || h2Size != 3 {
		t.Errorf("blue size: want (3,3), got (%d,%d)", w2, h2Size)
	}

	// Red pixel check.
	p1 := pip1.Pixels()
	if p1[0] != 255 || p1[1] != 0 || p1[2] != 0 || p1[3] != 255 {
		t.Errorf("red pixel: want (255,0,0,255), got (%d,%d,%d,%d)", p1[0], p1[1], p1[2], p1[3])
	}

	// Blue pixel check.
	p2 := pip2.Pixels()
	if p2[0] != 0 || p2[1] != 0 || p2[2] != 255 || p2[3] != 255 {
		t.Errorf("blue pixel: want (0,0,255,255), got (%d,%d,%d,%d)", p2[0], p2[1], p2[2], p2[3])
	}
}

func TestProviderLoadUnwarmedReturnsErrNotCached(t *testing.T) {
	t.Parallel()
	p := NewProvider()
	path := encodeTestPNG(t, 1, 1, color.RGBA{R: 0, G: 0, B: 0, A: 255})

	// Load before Warm -> ErrNotCached
	_, err := p.Load(path)
	if !errors.Is(err, ErrNotCached) {
		t.Fatalf("Load before Warm: want ErrNotCached, got %v", err)
	}
}

func TestProviderGetReturnsSamePixels(t *testing.T) {
	t.Parallel()
	p := NewProvider()
	path := encodeTestPNG(t, 4, 4, color.RGBA{R: 255, G: 128, B: 64, A: 128})

	if err := p.Warm(path); err != nil {
		t.Fatalf("Warm: %v", err)
	}

	h1, _ := p.Load(path)
	h2, _ := p.Load(path)

	r1, _ := p.Get(h1)
	r2, _ := p.Get(h2)

	// Same pointer — cached image is shared.
	// (Or at least the pixel data must be identical.)
	pix1 := r1.Pixels()
	pix2 := r2.Pixels()
	if len(pix1) != len(pix2) {
		t.Fatal("pixel lengths differ")
	}
	for i := range pix1 {
		if pix1[i] != pix2[i] {
			t.Fatalf("pixel data mismatch at offset %d: %d vs %d", i, pix1[i], pix2[i])
		}
	}
}
