package image

import (
	"bytes"
	"errors"
	stdlibimage "image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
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

func TestSVGProviderWarmCompactPathDecimalsMatchesExpandedPath(t *testing.T) {
	t.Parallel()

	const compactMicPath = `M13.665 6.915v1.31a5.257 5.257 0 0 1-1.514 3.694 5.174 5.174 0 0 1-1.641 1.126 5.04 5.04 0 0 1-1.456.384v1.899h2.312a.554.554 0 0 1 0 1.108H5.634a.554.554 0 0 1 0-1.108h2.312v-1.899a5.045 5.045 0 0 1-1.456-.384 5.174 5.174 0 0 1-1.641-1.126 5.257 5.257 0 0 1-1.514-3.695v-1.31a.554.554 0 1 1 1.109 0v1.31a4.131 4.131 0 0 0 1.195 2.917 3.989 3.989 0 0 0 5.722 0 4.133 4.133 0 0 0 1.195-2.917v-1.31a.554.554 0 1 1 1.109 0zM5.77 9.37a2.875 2.875 0 0 1-.233-1.146V3.738A2.905 2.905 0 0 1 5.77 2.58a3 3 0 0 1 1.59-1.59 2.902 2.902 0 0 1 1.158-.233 2.865 2.865 0 0 1 1.152.233 2.977 2.977 0 0 1 1.793 2.748l-.012 4.487a2.958 2.958 0 0 1-.856 2.09 3.025 3.025 0 0 1-.937.634 2.865 2.865 0 0 1-1.152.233 2.905 2.905 0 0 1-1.158-.233A2.957 2.957 0 0 1 5.77 9.37z`
	const expandedMicPath = `M 13.665 6.915 v 1.31 a 5.257 5.257 0 0 1 -1.514 3.694 a 5.174 5.174 0 0 1 -1.641 1.126 a 5.04 5.04 0 0 1 -1.456 0.384 v 1.899 h 2.312 a 0.554 0.554 0 0 1 0 1.108 H 5.634 a 0.554 0.554 0 0 1 0 -1.108 h 2.312 v -1.899 a 5.045 5.045 0 0 1 -1.456 -0.384 a 5.174 5.174 0 0 1 -1.641 -1.126 a 5.257 5.257 0 0 1 -1.514 -3.695 v -1.31 a 0.554 0.554 0 1 1 1.109 0 v 1.31 a 4.131 4.131 0 0 0 1.195 2.917 a 3.989 3.989 0 0 0 5.722 0 a 4.133 4.133 0 0 0 1.195 -2.917 v -1.31 a 0.554 0.554 0 1 1 1.109 0 z M 5.77 9.37 a 2.875 2.875 0 0 1 -0.233 -1.146 V 3.738 A 2.905 2.905 0 0 1 5.77 2.58 a 3 3 0 0 1 1.59 -1.59 a 2.902 2.902 0 0 1 1.158 -0.233 a 2.865 2.865 0 0 1 1.152 0.233 a 2.977 2.977 0 0 1 1.793 2.748 l -0.012 4.487 a 2.958 2.958 0 0 1 -0.856 2.09 a 3.025 3.025 0 0 1 -0.937 0.634 a 2.865 2.865 0 0 1 -1.152 0.233 a 2.905 2.905 0 0 1 -1.158 -0.233 A 2.957 2.957 0 0 1 5.77 9.37 z`

	compact := svgPixelsForTest(t, svgPathDocument(compactMicPath))
	expanded := svgPixelsForTest(t, svgPathDocument(expandedMicPath))
	if !bytes.Equal(compact, expanded) {
		t.Fatal("compact SVG path raster differs from equivalent expanded path")
	}
	if alphaAt(compact, 16, 8, 0) == 0 {
		t.Fatal("expected microphone head to reach top-center pixel")
	}
	if alphaAt(compact, 16, 13, 15) != 0 {
		t.Fatal("unexpected bottom-right artifact pixel from compact path parsing")
	}
}

func TestNormalizeSVGPathDataHandlesCompactDecimals(t *testing.T) {
	t.Parallel()

	got := string(normalizeSVGPathData([]byte(`M13.665 6.915a.554.554 0 1 1 1.109 0l-.012 4.487z`)))
	want := `M 13.665 6.915 a 0.554 0.554 0 1 1 1.109 0 l -0.012 4.487 z `
	if got != want {
		t.Fatalf("normalizeSVGPathData() = %q, want %q", got, want)
	}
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

func svgPathDocument(path string) []byte {
	return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path fill="currentColor" d="` + path + `"/></svg>`)
}

func svgPixelsForTest(t *testing.T, data []byte) []byte {
	t.Helper()
	p := NewSVGProvider()
	const name = "svg-pixels-test"
	if err := p.WarmFromBytes(name, data); err != nil {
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
	pixels := pip.Pixels()
	return append([]byte(nil), pixels...)
}

func alphaAt(pixels []byte, width, x, y int) byte {
	idx := (y*width + x) * 4
	if idx+3 >= len(pixels) {
		return 0
	}
	return pixels[idx+3]
}

func TestNormalizeSVGColorValuesRoundsFloats(t *testing.T) {
	t.Parallel()

	// Simulate a GNOME-style SVG with float percentages in stop-color.
	input := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs>
			<linearGradient id="g">
				<stop offset="0" style="stop-color:rgb(92.941177%,20%,23.137255%)"/>
			</linearGradient>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#g)"/>
	</svg>`)

	result := normalizeSVGColorValues(input)
	resultStr := string(result)

	// Floats should be rounded to integers.
	if !strings.Contains(resultStr, "rgb(93%") {
		t.Errorf("expected rounded 92.941177%% -> 93%%, got: %s", resultStr)
	}
	if !strings.Contains(resultStr, "23%") || strings.Contains(resultStr, "23.137255") {
		t.Errorf("expected rounded 23.137255%% -> 23%%, got: %s", resultStr)
	}
	// Integer values should stay unchanged.
	if !strings.Contains(resultStr, "20%") {
		t.Errorf("expected 20%% unchanged, got: %s", resultStr)
	}
}

func TestNormalizeSVGColorValuesPreservesNonColorNumbers(t *testing.T) {
	t.Parallel()

	// Path data with float values should NOT be touched.
	input := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<path d="M13.665 6.915v1.31"/>
	</svg>`)

	result := normalizeSVGColorValues(input)
	resultStr := string(result)

	if !strings.Contains(resultStr, "13.665") {
		t.Errorf("path float should be preserved, got: %s", resultStr)
	}
	if !strings.Contains(resultStr, "6.915") {
		t.Errorf("path float should be preserved, got: %s", resultStr)
	}
}

func TestSVGProviderWarmFloatColors(t *testing.T) {
	t.Parallel()
	p := NewSVGProvider()

	data := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs>
			<linearGradient id="g">
				<stop offset="0" style="stop-color:rgb(50.5%,50.5%,50.5%)"/>
			</linearGradient>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#g)"/>
	</svg>`)

	// Should not error with float color values.
	err := p.WarmFromBytes("float-colors", data)
	if err != nil {
		t.Fatalf("WarmFromBytes with float colors: %v", err)
	}
}

func TestSVGProviderWarmBitmapDisguisedAsSVG(t *testing.T) {
	t.Parallel()
	p := NewSVGProvider()

	// Generate a valid minimal 1x1 red PNG programmatically to avoid
	// hand-computing CRC checksums.
	img := stdlibimage.NewRGBA(stdlibimage.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode PNG: %v", err)
	}
	pngData := buf.Bytes()

	err := p.WarmFromBytes("fake.svg", pngData)
	if err != nil {
		t.Fatalf("WarmFromBytes with PNG disguised as SVG: %v", err)
	}

	h, err := p.Load("fake.svg")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	pip, err := p.Get(h)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	w, hh := pip.Size()
	if w != 1 || hh != 1 {
		t.Errorf("Size: want (1,1), got (%d,%d)", w, hh)
	}
}

func TestIsBitmapMagic(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data []byte
		want bool
	}{
		{"png", []byte{0x89, 'P', 'N', 'G'}, true},
		{"jpeg", []byte{0xFF, 0xD8, 0xFF}, true},
		{"svg", []byte("<svg"), false},
		{"empty", nil, false},
		{"short", []byte{0x89}, false},
		{"text", []byte("hello"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isBitmapMagic(tt.data)
			if got != tt.want {
				t.Errorf("isBitmapMagic(%v) = %v, want %v", tt.data, got, tt.want)
			}
		})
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
