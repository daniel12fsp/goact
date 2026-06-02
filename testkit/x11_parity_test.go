package testkit

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	adapter "toolkit/adapter/headless"
	headless "toolkit/renderer/headless"
)

// ---------------------------------------------------------------------------
// AssertParity tests
// ---------------------------------------------------------------------------

// TestAssertParity_ExactMatch verifies that identical X11 and headless
// pixel buffers pass parity.
func TestAssertParity_ExactMatch(t *testing.T) {
	t.Parallel()
	width, height := 4, 4
	pixels := make([]byte, width*height*4)
	for i := range pixels {
		pixels[i] = 128
	}

	err := AssertParity(pixels, pixels, width, height, "exact-match")
	if err != nil {
		t.Fatalf("AssertParity: unexpected error: %v", err)
	}
}

// TestAssertParity_OnePixelDiff verifies that a single-pixel difference
// in one channel fails parity and writes artifacts.
func TestAssertParity_OnePixelDiff(t *testing.T) {
	t.Parallel()
	width, height := 2, 2
	x11Pixels := make([]byte, width*height*4)
	for i := range x11Pixels {
		x11Pixels[i] = 255 // all white
	}

	headlessPixels := make([]byte, width*height*4)
	copy(headlessPixels, x11Pixels)
	// Change pixel (1,0) R channel from 255 to 0.
	headlessPixels[(0*width+1)*4+0] = 0

	err := AssertParity(x11Pixels, headlessPixels, width, height, "one-pixel-diff")
	if err == nil {
		t.Fatal("expected parity error, got nil")
	}
	if !strings.Contains(err.Error(), "pixel (1,0)") {
		t.Errorf("error does not contain pixel coordinate: %v", err)
	}
	if !strings.Contains(err.Error(), "artifacts") {
		t.Errorf("error does not mention artifacts: %v", err)
	}
}

// TestAssertParity_SizeMismatch verifies that mismatched dimensions
// fail before pixel comparison.
func TestAssertParity_SizeMismatch(t *testing.T) {
	t.Parallel()
	x11Pixels := make([]byte, 4*4*4)
	headlessPixels := make([]byte, 8*8*4)

	err := AssertParity(x11Pixels, headlessPixels, 4, 4, "size-mismatch")
	if err == nil {
		t.Fatal("expected parity error for size mismatch, got nil")
	}
	if !strings.Contains(err.Error(), "pixel buffer length") {
		t.Errorf("error does not mention length: %v", err)
	}
}

// TestAssertParity_EmptyBuffer verifies that empty pixel slices fail
// appropriately.
func TestAssertParity_EmptyBuffer(t *testing.T) {
	t.Parallel()
	err := AssertParity(nil, nil, 4, 4, "empty")
	if err == nil {
		t.Fatal("expected error for empty pixel buffer")
	}
}

// TestAssertParity_TinySize verifies parity works for a 1x1 surface.
func TestAssertParity_TinySize(t *testing.T) {
	t.Parallel()
	pixels := []byte{255, 0, 0, 255}
	err := AssertParity(pixels, pixels, 1, 1, "tiny")
	if err != nil {
		t.Fatalf("AssertParity 1x1: unexpected error: %v", err)
	}
}

// TestAssertParity_AllChannelsDiff verifies that differences on every
// channel are caught.
func TestAssertParity_AllChannelsDiff(t *testing.T) {
	t.Parallel()
	x11Pixels := []byte{10, 20, 30, 40}
	headlessPixels := []byte{11, 21, 31, 41}

	err := AssertParity(x11Pixels, headlessPixels, 1, 1, "all-channels")
	if err == nil {
		t.Fatal("expected parity error for all-channel diff")
	}
}

// ---------------------------------------------------------------------------
// WriteParityArtifacts tests
// ---------------------------------------------------------------------------

// TestWriteParityArtifacts_WritesFiles verifies that the function creates
// PNG files in the expected artifact directory with correct content.
func TestWriteParityArtifacts_WritesFiles(t *testing.T) {
	t.Parallel()
	width, height := 4, 4
	x11Pixels := make([]byte, width*height*4)
	for i := range x11Pixels {
		x11Pixels[i] = 255 // all white
	}
	headlessPixels := make([]byte, width*height*4)
	for i := range headlessPixels {
		headlessPixels[i] = 128 // all gray
	}
	// Make pixel (0,0) different between x11 and headless so diff is meaningful.
	x11Pixels[0], x11Pixels[1], x11Pixels[2], x11Pixels[3] = 255, 0, 0, 255                     // red
	headlessPixels[0], headlessPixels[1], headlessPixels[2], headlessPixels[3] = 0, 255, 0, 255 // green

	err := WriteParityArtifacts(x11Pixels, headlessPixels, width, height, "artifact-test")
	if err != nil {
		t.Fatalf("WriteParityArtifacts: %v", err)
	}

	artifactDir := filepath.Join("testdata", "artifacts", "parity", "artifact-test")

	// Check X11 PNG exists and is valid.
	x11Path := filepath.Join(artifactDir, "artifact-test_x11.png")
	info, err := os.Stat(x11Path)
	if err != nil {
		t.Fatalf("expected x11 artifact to exist: %v", err)
	}
	if info.Size() == 0 {
		t.Error("x11 artifact is empty")
	}

	// Verify X11 PNG can be decoded.
	data, err := os.ReadFile(x11Path)
	if err != nil {
		t.Fatalf("read x11 artifact: %v", err)
	}
	_, err = png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode x11 artifact: %v", err)
	}

	// Check diff PNG exists and is valid.
	diffPath := filepath.Join(artifactDir, "artifact-test_diff.png")
	info, err = os.Stat(diffPath)
	if err != nil {
		t.Fatalf("expected diff artifact to exist: %v", err)
	}
	if info.Size() == 0 {
		t.Error("diff artifact is empty")
	}

	data, err = os.ReadFile(diffPath)
	if err != nil {
		t.Fatalf("read diff artifact: %v", err)
	}
	_, err = png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode diff artifact: %v", err)
	}

	// Clean up.
	os.RemoveAll(artifactDir)
}

// TestWriteParityArtifacts_MatchingPixels verifies that artifacts are
// still written when pixels match (no diff highlighted, but files exist).
func TestWriteParityArtifacts_MatchingPixels(t *testing.T) {
	t.Parallel()
	width, height := 2, 2
	pixels := []byte{100, 150, 200, 255, 50, 60, 70, 255, 10, 20, 30, 255, 0, 0, 0, 255}

	err := WriteParityArtifacts(pixels, pixels, width, height, "matching-artifact")
	if err != nil {
		t.Fatalf("WriteParityArtifacts: %v", err)
	}

	artifactDir := filepath.Join("testdata", "artifacts", "parity", "matching-artifact")

	if _, err := os.Stat(filepath.Join(artifactDir, "matching-artifact_x11.png")); err != nil {
		t.Errorf("x11 artifact missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(artifactDir, "matching-artifact_diff.png")); err != nil {
		t.Errorf("diff artifact missing: %v", err)
	}

	os.RemoveAll(artifactDir)
}

// ---------------------------------------------------------------------------
// FillBackground tests
// ---------------------------------------------------------------------------

// TestFillBackground_SolidFill verifies that every pixel is set to
// the expected RGBA values.
func TestFillBackground_SolidFill(t *testing.T) {
	t.Parallel()
	width, height := 4, 4
	pixels := make([]byte, width*height*4)

	FillBackground(pixels, width, height, 200, 100, 50, 255)

	for i := 0; i < len(pixels); i += 4 {
		if pixels[i+0] != 200 || pixels[i+1] != 100 || pixels[i+2] != 50 || pixels[i+3] != 255 {
			t.Errorf("pixel %d: got [%d,%d,%d,%d], want [200,100,50,255]",
				i/4, pixels[i+0], pixels[i+1], pixels[i+2], pixels[i+3])
			break
		}
	}
}

// TestFillBackground_ZeroAlpha verifies that setting all pixels to
// transparent black works correctly.
func TestFillBackground_ZeroAlpha(t *testing.T) {
	t.Parallel()
	width, height := 2, 2
	pixels := make([]byte, width*height*4)
	// Fill with non-zero first.
	for i := range pixels {
		pixels[i] = 255
	}

	FillBackground(pixels, width, height, 0, 0, 0, 0)

	for i := 0; i < len(pixels); i += 4 {
		if pixels[i+0] != 0 || pixels[i+1] != 0 || pixels[i+2] != 0 || pixels[i+3] != 0 {
			t.Errorf("pixel %d not zeroed: got [%d,%d,%d,%d]", i/4,
				pixels[i+0], pixels[i+1], pixels[i+2], pixels[i+3])
			break
		}
	}
}

// TestFillBackground_EmptySlice verifies that FillBackground handles
// an empty pixel slice without panicking.
func TestFillBackground_EmptySlice(t *testing.T) {
	t.Parallel()
	FillBackground(nil, 4, 4, 255, 0, 0, 255)      // should not panic
	FillBackground([]byte{}, 4, 4, 255, 0, 0, 255) // should not panic
}

// TestFillBackground_PartialSlice verifies that FillBackground handles
// a partial pixel slice (shorter than expected) without panicking.
func TestFillBackground_PartialSlice(t *testing.T) {
	t.Parallel()
	pixels := make([]byte, 8)                        // only enough for half a 2x2 pixel
	FillBackground(pixels, 2, 2, 255, 255, 255, 255) // should not panic
}

// ---------------------------------------------------------------------------
// Integration: parity golden round-trip
// ---------------------------------------------------------------------------

// TestAssertParity_RoundTrip verifies that headless pixels can be
// encoded to PNG, decoded back, and compared via parity.
func TestAssertParity_RoundTrip(t *testing.T) {
	t.Parallel()
	width, height := 8, 8

	// Generate deterministic pixel pattern.
	pixels := make([]byte, width*height*4)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			i := (y*width + x) * 4
			pixels[i+0] = byte(x * 32)
			pixels[i+1] = byte(y * 32)
			pixels[i+2] = 128
			pixels[i+3] = 255
		}
	}

	// Encode to PNG and decode back (simulates X11 capture round-trip).
	buf := adapter.NewPixelBuffer(width, height)
	copy(buf.Pixels, pixels)
	encoded, err := headless.EncodePNG(buf)
	if err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}
	decoded, err := headless.DecodePNG(encoded)
	if err != nil {
		t.Fatalf("DecodePNG: %v", err)
	}

	// Compare original (headless) vs decoded (simulated X11).
	err = AssertParity(decoded.Pixels, pixels, width, height, "round-trip")
	if err != nil {
		t.Fatalf("AssertParity after round-trip: %v", err)
	}
}

// ---------------------------------------------------------------------------
// FillBackground + parity integration
// ---------------------------------------------------------------------------

// TestFillBackground_ParityConsistency verifies that two identical
// background fills pass parity.
func TestFillBackground_ParityConsistency(t *testing.T) {
	t.Parallel()
	width, height := 4, 4
	x11Pixels := make([]byte, width*height*4)
	headlessPixels := make([]byte, width*height*4)

	FillBackground(x11Pixels, width, height, 128, 128, 128, 255)
	FillBackground(headlessPixels, width, height, 128, 128, 128, 255)

	err := AssertParity(x11Pixels, headlessPixels, width, height, "bg-fill")
	if err != nil {
		t.Fatalf("AssertParity after same FillBackground: %v", err)
	}
}
