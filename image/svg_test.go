package image

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"toolkit/core"
)

// testSVG returns a minimal valid SVG string.
func testSVG() string {
	return `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<rect x="0" y="0" width="4" height="4" fill="#ff0000"/>
	</svg>`
}

func TestNewSVGProvider(t *testing.T) {
	t.Parallel()
	p := NewSVGProvider()
	if p == nil {
		t.Fatal("NewSVGProvider returned nil")
	}
}

func TestSVGProviderWarmAndLoad(t *testing.T) {
	t.Parallel()
	p := NewSVGProvider()
	path := writeTestSVG(t, testSVG())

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

func TestSVGProviderWarmFromBytes(t *testing.T) {
	t.Parallel()
	p := NewSVGProvider()
	name := "test-icon"

	if err := p.WarmFromBytes(name, []byte(testSVG())); err != nil {
		t.Fatalf("WarmFromBytes: unexpected error: %v", err)
	}

	h, err := p.Load(name)
	if err != nil {
		t.Fatalf("Load after WarmFromBytes: unexpected error: %v", err)
	}
	if h.path != name {
		t.Errorf("Handle path: want %q, got %q", name, h.path)
	}
}

func TestSVGProviderWarmCurrentColor(t *testing.T) {
	t.Parallel()
	p := NewSVGProvider()
	name := "current-color-icon"
	data := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<path d="M1 1 L3 1 L3 3 L1 3 Z" fill="currentColor"/>
	</svg>`)

	if err := p.WarmFromBytes(name, data); err != nil {
		t.Fatalf("WarmFromBytes currentColor: unexpected error: %v", err)
	}
	h, err := p.Load(name)
	if err != nil {
		t.Fatalf("Load after WarmFromBytes: unexpected error: %v", err)
	}
	pip, err := p.Get(h)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	pixels := pip.Pixels()
	for i := 0; i+3 < len(pixels); i += 4 {
		if pixels[i+3] != 0 {
			return
		}
	}
	t.Fatal("expected currentColor SVG to produce visible pixels")
}

func TestSVGProviderGetReturnsPixelImageProvider(t *testing.T) {
	t.Parallel()
	p := NewSVGProvider()
	name := "pixel-test"

	if err := p.WarmFromBytes(name, []byte(testSVG())); err != nil {
		t.Fatalf("WarmFromBytes: %v", err)
	}

	h, err := p.Load(name)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	pip, err := p.Get(h)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	w, hh := pip.Size()
	if w != 4 || hh != 4 {
		t.Errorf("Size: want (4,4), got (%d,%d)", w, hh)
	}

	pixels := pip.Pixels()
	expectedLen := 4 * 4 * 4
	if len(pixels) != expectedLen {
		t.Fatalf("Pixels len: want %d, got %d", expectedLen, len(pixels))
	}

	// The whole image is filled with red (#ff0000).
	r, g, b, a := pixels[0], pixels[1], pixels[2], pixels[3]
	if r != 255 || g != 0 || b != 0 || a != 255 {
		t.Errorf("first pixel: want (255,0,0,255), got (%d,%d,%d,%d)", r, g, b, a)
	}
}

func TestSVGProviderLoadReturnsErrNotCached(t *testing.T) {
	t.Parallel()
	p := NewSVGProvider()

	_, err := p.Load("never-warmed.svg")
	if !errors.Is(err, ErrSVGNotCached) {
		t.Fatalf("Load on uncached path: want ErrSVGNotCached, got %v", err)
	}
}

func TestSVGProviderGetReturnsErrNotCached(t *testing.T) {
	t.Parallel()
	p := NewSVGProvider()

	_, err := p.Get(SVGHandle{path: "never-warmed.svg"})
	if !errors.Is(err, ErrSVGNotCached) {
		t.Fatalf("Get on uncached handle: want ErrSVGNotCached, got %v", err)
	}
}

func TestSVGProviderWarmFromFile(t *testing.T) {
	t.Parallel()
	p := NewSVGProvider()

	// Use the testdata icon.
	path := filepath.Join("testdata", "icon.svg")
	if err := p.Warm(path); err != nil {
		t.Fatalf("Warm from testdata: %v", err)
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
	if w != 24 || hh != 24 {
		t.Errorf("Size: want (24,24), got (%d,%d)", w, hh)
	}

	pixels := pip.Pixels()
	if len(pixels) != 24*24*4 {
		t.Fatalf("Pixels len: want %d, got %d", 24*24*4, len(pixels))
	}
}

func TestSVGProviderSatisfiesPixelImageProviderContract(t *testing.T) {
	t.Parallel()
	// Compile-time check: svgPixels satisfies core.PixelImageProvider.
	var _ core.PixelImageProvider = (*svgPixels)(nil)
}

func TestSVGProviderWarmDecodeFailure(t *testing.T) {
	t.Parallel()
	p := NewSVGProvider()

	err := p.Warm("/nonexistent/image.svg")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestSVGProviderWarmInvalidFormat(t *testing.T) {
	t.Parallel()
	p := NewSVGProvider()

	dir := t.TempDir()
	path := filepath.Join(dir, "invalid.svg")
	if err := os.WriteFile(path, []byte("not an svg"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	err := p.Warm(path)
	if err == nil {
		t.Fatal("expected error for invalid SVG content")
	}
}

func TestSVGProviderWarmFromBytesInvalid(t *testing.T) {
	t.Parallel()
	p := NewSVGProvider()

	err := p.WarmFromBytes("bad", []byte("not an svg"))
	if err == nil {
		t.Fatal("expected error for invalid SVG bytes")
	}
}

func TestSVGProviderGetReturnsSamePixels(t *testing.T) {
	t.Parallel()
	p := NewSVGProvider()
	name := "shared"

	if err := p.WarmFromBytes(name, []byte(testSVG())); err != nil {
		t.Fatalf("WarmFromBytes: %v", err)
	}

	h1, _ := p.Load(name)
	h2, _ := p.Load(name)

	r1, _ := p.Get(h1)
	r2, _ := p.Get(h2)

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

// helper: writeTestSVG writes SVG content to a temp file and returns the path.
func writeTestSVG(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.svg")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp SVG: %v", err)
	}
	return path
}
