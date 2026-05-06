package bar

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"toolkit/render"
)

// ============================================================
// helpers
// ============================================================

// encodePNGBytes encodes an image.Image to PNG bytes.
func encodePNGBytes(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// decodePNGHelper creates an in-memory PNG and decodes it via decodeImage.
func decodePNGHelper(t *testing.T, w, h, targetSize int) image.Image {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, image.White)
		}
	}
	pngData, err := encodePNGBytes(img)
	if err != nil {
		t.Fatalf("failed to encode PNG: %v", err)
	}
	result, err := decodeImage(pngData, ".png", targetSize)
	if err != nil {
		t.Fatalf("decodeImage failed: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil image")
	}
	return result
}

// writeTempFile creates a temp file with given content and returns its path.
func writeTempFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	return path
}

// ============================================================
// Existing tests (kept)
// ============================================================

func TestImageProviderNew(t *testing.T) {
	provider := NewImageProvider()
	if provider == nil {
		t.Fatal("NewImageProvider() returned nil")
	}
	if provider.images == nil {
		t.Error("expected images map to be initialized")
	}
}

func TestImageProviderHas(t *testing.T) {
	provider := NewImageProvider()

	if !provider.Has("cpu.svg") {
		t.Error("expected cpu.svg to exist")
	}
	if !provider.Has("battery-charging.svg") {
		t.Error("expected battery-charging.svg to exist")
	}
	if !provider.Has("volume-high.svg") {
		t.Error("expected volume-high.svg to exist")
	}
}

func TestImageProviderHasNotFound(t *testing.T) {
	provider := NewImageProvider()

	if provider.Has("nonexistent-icon.svg") {
		t.Error("expected nonexistent icon to return false")
	}
}

func TestImageProviderListAvailable(t *testing.T) {
	provider := NewImageProvider()

	icons := provider.ListAvailable()
	if len(icons) == 0 {
		t.Error("expected at least one icon")
	}

	found := false
	for _, icon := range icons {
		if icon == "cpu.svg" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected 'cpu.svg' in available icons")
	}
}

func TestImageProviderGetImage(t *testing.T) {
	provider := NewImageProvider()

	img, err := provider.GetImage("cpu.svg", 16)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if img == nil || img.Image() == nil {
		t.Error("expected non-nil image for cpu.svg")
	}
}

func TestImageProviderGetImageCaching(t *testing.T) {
	provider := NewImageProvider()

	img1, err := provider.GetImage("cpu.svg", 16)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	img2, err := provider.GetImage("cpu.svg", 16)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if img1 != img2 {
		t.Error("expected cached image to be returned")
	}
}

// ============================================================
// GetImage: size <= 0 path (line 55-57)
// ============================================================

func TestGetImage_ZeroSize(t *testing.T) {
	provider := NewImageProvider()

	img, err := provider.GetImage("cpu.svg", 0)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if img == nil || img.Image() == nil {
		t.Error("expected non-nil image for zero size")
	}
	b := img.Image().Bounds()
	if b.Dx() != 14 || b.Dy() != 14 {
		t.Errorf("expected 14x14 image for zero size, got %dx%d", b.Dx(), b.Dy())
	}
}

func TestGetImage_NegativeSize(t *testing.T) {
	provider := NewImageProvider()

	img, err := provider.GetImage("cpu.svg", -5)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if img == nil || img.Image() == nil {
		t.Error("expected non-nil image for negative size")
	}
	b := img.Image().Bounds()
	if b.Dx() != 14 || b.Dy() != 14 {
		t.Errorf("expected 14x14 default, got %dx%d", b.Dx(), b.Dy())
	}
}

// ============================================================
// GetImage: readAsset error path (line 69-71)
// ============================================================

func TestGetImage_ReadAssetError(t *testing.T) {
	provider := NewImageProvider()

	_, err := provider.GetImage("/nonexistent/path/file.svg", 16)
	if err == nil {
		t.Fatal("expected error for non-existent file")
	}
}

// ============================================================
// GetImage: decodeImage error path (line 74-76) — unsupported format
// ============================================================

func TestGetImage_DecodeError_UnsupportedFormat(t *testing.T) {
	provider := NewImageProvider()
	badFile := writeTempFile(t, "test.txt", []byte("not an image"))

	_, err := provider.GetImage(badFile, 16)
	if err == nil {
		t.Fatal("expected error for unsupported format")
	}
}

// ============================================================
// GetImage: drawable nil path (line 78-80) — via mock
// ============================================================

func TestGetImage_DrawableNil(t *testing.T) {
	origNewStaticImage := newStaticImage
	defer func() { newStaticImage = origNewStaticImage }()

	newStaticImage = func(img image.Image) render.DrawableImage {
		return nil
	}

	provider := NewImageProvider()
	_, err := provider.GetImage("cpu.svg", 16)
	if err == nil {
		t.Fatal("expected error when drawable is nil")
	}
}

// ============================================================
// readAsset: empty source (line 94-96)
// ============================================================

func TestReadAsset_EmptySource(t *testing.T) {
	provider := NewImageProvider()

	_, err := provider.readAsset("")
	if err == nil {
		t.Fatal("expected error for empty source")
	}

	_, err = provider.readAsset("   ")
	if err == nil {
		t.Fatal("expected error for whitespace-only source")
	}
}

// ============================================================
// readAsset: os.ReadFile error (line 107)
// ============================================================

func TestReadAsset_NotFound(t *testing.T) {
	provider := NewImageProvider()

	_, err := provider.readAsset("/tmp/nonexistent_icon_test.svg")
	if err == nil {
		t.Fatal("expected error for non-existent file")
	}
}

// ============================================================
// decodeImage: unsupported format (line 124-125)
// ============================================================

func TestDecodeImage_UnsupportedFormat(t *testing.T) {
	_, err := decodeImage([]byte("data"), ".txt", 16)
	if err == nil {
		t.Fatal("expected error for unsupported format")
	}
}

// ============================================================
// decodeImage: broken SVG (line 114-116, renderSVG parse error 151-153)
// ============================================================

func TestDecodeImage_BrokenSVG(t *testing.T) {
	_, err := decodeImage([]byte("<svg><"), ".svg", 16)
	if err == nil {
		t.Fatal("expected error for broken SVG")
	}
}

// ============================================================
// decodeImage: broken PNG (line 118-120)
// ============================================================

func TestDecodeImage_BrokenPNG(t *testing.T) {
	_, err := decodeImage([]byte("not valid png data"), ".png", 16)
	if err == nil {
		t.Fatal("expected error for broken PNG")
	}
}

// ============================================================
// decodeImage: valid PNG → covers resizeNearest
// ============================================================

func TestDecodeImage_ValidPNG(t *testing.T) {
	result := decodePNGHelper(t, 8, 8, 16)
	b := result.Bounds()
	if b.Dx() != 16 || b.Dy() != 16 {
		t.Errorf("expected 16x16 resized, got %dx%d", b.Dx(), b.Dy())
	}
}

func TestDecodeImage_PNG_NativeSize(t *testing.T) {
	result := decodePNGHelper(t, 32, 32, 32)
	b := result.Bounds()
	if b.Dx() != 32 || b.Dy() != 32 {
		t.Errorf("expected 32x32, got %dx%d", b.Dx(), b.Dy())
	}
}

func TestDecodeImage_PNG_Upscale(t *testing.T) {
	result := decodePNGHelper(t, 4, 4, 64)
	b := result.Bounds()
	if b.Dx() != 64 || b.Dy() != 64 {
		t.Errorf("expected 64x64 upscaled, got %dx%d", b.Dx(), b.Dy())
	}
}

// ============================================================
// decodeImage: PNG integrated test via GetImage (covers full flow)
// ============================================================

func TestGetImage_PNG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, image.White)
		}
	}
	pngData, err := encodePNGBytes(img)
	if err != nil {
		t.Fatalf("failed to encode PNG: %v", err)
	}
	pngPath := writeTempFile(t, "test.png", pngData)

	provider := NewImageProvider()
	result, err := provider.GetImage(pngPath, 16)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result == nil || result.Image() == nil {
		t.Fatal("expected non-nil image")
	}
	if result.Image().Bounds().Dx() != 16 || result.Image().Bounds().Dy() != 16 {
		t.Errorf("expected 16x16, got %dx%d", result.Image().Bounds().Dx(), result.Image().Bounds().Dy())
	}
}

// ============================================================
// GetImage: caching with different sizes
// ============================================================

func TestGetImage_DifferentSizes(t *testing.T) {
	provider := NewImageProvider()

	img1, err := provider.GetImage("cpu.svg", 16)
	if err != nil {
		t.Fatalf("expected no error for size 16, got %v", err)
	}

	img2, err := provider.GetImage("cpu.svg", 24)
	if err != nil {
		t.Fatalf("expected no error for size 24, got %v", err)
	}

	if img1 == img2 {
		t.Error("expected different images for different sizes")
	}

	img3, err := provider.GetImage("cpu.svg", 16)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if img1 != img3 {
		t.Error("expected cached image for same size")
	}
}

// ============================================================
// GetImage: cache hit within RLock (line 61-64)
// ============================================================

func TestGetImage_CacheHit_RLock(t *testing.T) {
	provider := NewImageProvider()

	_, err := provider.GetImage("cpu.svg", 32)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	img, err := provider.GetImage("cpu.svg", 32)
	if err != nil {
		t.Fatalf("expected no error on cache hit, got %v", err)
	}
	if img == nil || img.Image() == nil {
		t.Error("expected non-nil cached image")
	}
}

// ============================================================
// Has: file on disk (non-embedded)
// ============================================================

func TestHas_FileOnDisk(t *testing.T) {
	svgPath := writeTempFile(t, "test_disk.svg", []byte(`<svg></svg>`))

	provider := NewImageProvider()
	if !provider.Has(svgPath) {
		t.Error("expected Has to return true for file on disk")
	}
}

func TestHas_NotFoundOnDisk(t *testing.T) {
	provider := NewImageProvider()
	if provider.Has("/nonexistent/file_xyz.svg") {
		t.Error("expected Has to return false for non-existent file")
	}
}

// ============================================================
// ListAvailable: fs.ReadDir error (line 44-46) — via mock
// ============================================================

func TestListAvailable_ReadDirError(t *testing.T) {
	origReadDir := readDir
	defer func() { readDir = origReadDir }()

	readDir = func(fsys fs.FS, name string) ([]fs.DirEntry, error) {
		return nil, errors.New("simulated read error")
	}

	provider := NewImageProvider()
	icons := provider.ListAvailable()
	if icons != nil {
		t.Errorf("expected nil slice on readDir error, got %v", icons)
	}
}

// ============================================================
// resizeNearest: edge cases
// ============================================================

func TestResizeNearest_ZeroDimensions(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	result := resizeNearest(img, 0, 0)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	b := result.Bounds()
	if b.Dx() != 10 || b.Dy() != 10 {
		t.Errorf("expected 10x10 (source size), got %dx%d", b.Dx(), b.Dy())
	}
}

func TestResizeNearest_NegativeDimensions(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	result := resizeNearest(img, -5, -5)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	b := result.Bounds()
	if b.Dx() != 10 || b.Dy() != 10 {
		t.Errorf("expected 10x10 (source size for negative target), got %dx%d", b.Dx(), b.Dy())
	}
}

func TestResizeNearest_ZeroSourceDimensions(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 0, 10))
	result := resizeNearest(img, 5, 5)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	b := result.Bounds()
	if b.Dx() != 5 || b.Dy() != 5 {
		t.Errorf("expected 5x5, got %dx%d", b.Dx(), b.Dy())
	}
}

func TestResizeNearest_ZeroHeight(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 0))
	result := resizeNearest(img, 5, 5)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	b := result.Bounds()
	if b.Dx() != 5 || b.Dy() != 5 {
		t.Errorf("expected 5x5, got %dx%d", b.Dx(), b.Dy())
	}
}

func TestResizeNearest_Downscale(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			img.Set(x, y, image.White)
		}
	}

	result := resizeNearest(img, 10, 10)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	b := result.Bounds()
	if b.Dx() != 10 || b.Dy() != 10 {
		t.Errorf("expected 10x10 downscaled, got %dx%d", b.Dx(), b.Dy())
	}
}

func TestResizeNearest_Upscale(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, image.Black)
		}
	}

	result := resizeNearest(img, 40, 40)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	b := result.Bounds()
	if b.Dx() != 40 || b.Dy() != 40 {
		t.Errorf("expected 40x40 upscaled, got %dx%d", b.Dx(), b.Dy())
	}
}

// ============================================================
// renderSVG: parse error (line 151-153)
// ============================================================

func TestRenderSVG_ParseError(t *testing.T) {
	result := renderSVG([]byte("<svg><"), 16)
	if result != nil {
		t.Error("expected nil for invalid SVG data")
	}
}

// ============================================================
// GetImage: multiple sources caching
// ============================================================

func TestGetImage_MultipleSourcesCaching(t *testing.T) {
	provider := NewImageProvider()

	img1, err := provider.GetImage("cpu.svg", 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	img2, err := provider.GetImage("ram.svg", 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if img1 == img2 {
		t.Error("different sources should produce different cached images")
	}

	img1b, err := provider.GetImage("cpu.svg", 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	img2b, err := provider.GetImage("ram.svg", 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if img1 != img1b {
		t.Error("cpu.svg should be cached")
	}
	if img2 != img2b {
		t.Error("ram.svg should be cached")
	}
}

// ============================================================
// Integration: get PNG via disk, verify caching
// ============================================================

func TestGetImage_PNG_Cached(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, image.White)
		}
	}
	pngData, err := encodePNGBytes(img)
	if err != nil {
		t.Fatalf("failed to encode PNG: %v", err)
	}
	pngPath := writeTempFile(t, "test_cached.png", pngData)

	provider := NewImageProvider()

	result1, err := provider.GetImage(pngPath, 32)
	if err != nil {
		t.Fatalf("first GetImage failed: %v", err)
	}

	result2, err := provider.GetImage(pngPath, 32)
	if err != nil {
		t.Fatalf("second GetImage failed: %v", err)
	}

	if result1 != result2 {
		t.Error("expected cached PNG image, got different instances")
	}
}

// ============================================================
// decodeImage: case-insensitive extension via GetImage
// ============================================================

func TestGetImage_CaseInsensitiveExt_PNG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	pngData, err := encodePNGBytes(img)
	if err != nil {
		t.Fatalf("failed to encode PNG: %v", err)
	}
	pngPath := writeTempFile(t, "test.PNG", pngData)

	provider := NewImageProvider()
	result, err := provider.GetImage(pngPath, 8)
	if err != nil {
		t.Fatalf("expected no error for .PNG (case-insensitive), got %v", err)
	}
	if result == nil || result.Image() == nil {
		t.Fatal("expected non-nil image")
	}
	b := result.Image().Bounds()
	if b.Dx() != 8 || b.Dy() != 8 {
		t.Errorf("expected 8x8, got %dx%d", b.Dx(), b.Dy())
	}
}

func TestGetImage_CaseInsensitiveExt_SVG(t *testing.T) {
	svgData := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect width="24" height="24"/></svg>`)
	svgPath := writeTempFile(t, "test.SVG", svgData)

	provider := NewImageProvider()
	result, err := provider.GetImage(svgPath, 24)
	if err != nil {
		t.Fatalf("expected no error for .SVG (case-insensitive), got %v", err)
	}
	if result == nil || result.Image() == nil {
		t.Fatal("expected non-nil image for uppercase SVG extension")
	}
}

// ============================================================
// readAsset: file on disk (falls through embed FS miss)
// ============================================================

func TestReadAsset_FileOnDisk(t *testing.T) {
	content := []byte(`<svg></svg>`)
	filePath := writeTempFile(t, "test_read_asset.svg", content)

	provider := NewImageProvider()
	data, err := provider.readAsset(filePath)
	if err != nil {
		t.Fatalf("expected no error reading file on disk, got %v", err)
	}
	if !bytes.Equal(data, content) {
		t.Error("file content mismatch")
	}
}

// ============================================================
// Has: whitespace/empty
// ============================================================

func TestHas_EmptySource(t *testing.T) {
	provider := NewImageProvider()
	if provider.Has("") {
		t.Error("expected false for empty source")
	}
	if provider.Has("   ") {
		t.Error("expected false for whitespace source")
	}
}

// ============================================================
// renderSVG: valid SVG returns non-nil
// ============================================================

func TestRenderSVG_ValidSVG(t *testing.T) {
	svgData := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect width="24" height="24"/></svg>`)
	result := renderSVG(svgData, 32)
	if result == nil {
		t.Fatal("expected non-nil image for valid SVG")
	}
	b := result.Bounds()
	if b.Dx() != 32 || b.Dy() != 32 {
		t.Errorf("expected 32x32, got %dx%d", b.Dx(), b.Dy())
	}
}

// ============================================================
// GetImage: full roundtrip with a real on-disk SVG
// ============================================================

func TestGetImage_DiskSVG(t *testing.T) {
	svgContent := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="10"/></svg>`)
	svgPath := writeTempFile(t, "test_disk_get.svg", svgContent)

	provider := NewImageProvider()
	img, err := provider.GetImage(svgPath, 24)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if img == nil || img.Image() == nil {
		t.Fatal("expected non-nil image")
	}
	b := img.Image().Bounds()
	if b.Dx() != 24 || b.Dy() != 24 {
		t.Errorf("expected 24x24, got %dx%d", b.Dx(), b.Dy())
	}
}

// ============================================================
// resizeNearest: identity case (same size)
// ============================================================

func TestResizeNearest_Identity(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, image.White)
		}
	}

	result := resizeNearest(img, 8, 8)
	if result == nil {
		t.Fatal("expected non-nil")
	}
	r, g, b, _ := result.At(0, 0).RGBA()
	if r == 0 && g == 0 && b == 0 {
		t.Error("expected white pixel at (0,0)")
	}
}

// ============================================================
// Concurrent access to GetImage
// ============================================================

func TestGetImage_Concurrency(t *testing.T) {
	provider := NewImageProvider()

	done := make(chan bool, 4)
	for i := 0; i < 4; i++ {
		go func() {
			for j := 0; j < 10; j++ {
				_, _ = provider.GetImage("cpu.svg", 16+j%5)
				_, _ = provider.GetImage("ram.svg", 20+j%3)
			}
			done <- true
		}()
	}

	for i := 0; i < 4; i++ {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("timeout waiting for concurrent GetImage calls")
		}
	}
}

// ============================================================
// NewImageProvider: verify fresh instances have separate caches
// ============================================================

func TestNewImageProvider_SeparateCaches(t *testing.T) {
	p1 := NewImageProvider()
	p2 := NewImageProvider()

	img1, err := p1.GetImage("cpu.svg", 16)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	img2, err := p2.GetImage("cpu.svg", 16)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if img1 == img2 {
		t.Error("different providers should have separate cache instances")
	}
}
