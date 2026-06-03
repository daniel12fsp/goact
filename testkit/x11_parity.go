// Package testkit — X11-vs-headless primitive pixel parity helpers.
//
// x11_parity.go provides AssertParity, WriteParityArtifacts, and
// FillBackground for exact RGBA pixel comparison between X11-captured
// and headless-rendered output.
//
// These helpers are independent of the X11 renderer package. They
// operate on raw RGBA pixel slices and do not require a live X11
// connection. Callers are responsible for capturing X11 pixels and
// obtaining headless reference pixels before calling parity helpers.
//
// Architecture
//
//   - AssertParity compares two pixel buffers exactly and writes
//     failure artifacts (actual PNG, diff PNG) on mismatch.
//   - WriteParityArtifacts writes the X11 and diff PNGs to the
//     testdata/artifacts/ parity directory, keyed by fixture ID.
//   - FillBackground fills a pixel buffer with a solid RGB color,
//     intended for use when transparent/offscreen capture is
//     unavailable and both renderers must use a fixed background.
//
// Use these helpers in compatibility tests that must verify
// deterministic draw ops produce identical output through headless
// and X11 paths.
package testkit

import (
	"fmt"
	"os"
	"path/filepath"

	adapter "toolkit/adapter/headless"
	headless "toolkit/renderer/headless"
)

// parityArtifactDir returns the directory for X11 parity failure
// artifacts. Created under testdata/artifacts/parity/.
func parityArtifactDir() string {
	return filepath.Join("testdata", "artifacts", "parity")
}

// parityFixtureDir returns the per-fixture subdirectory within the
// parity artifact directory.
func parityFixtureDir(fixtureID string) string {
	return filepath.Join(parityArtifactDir(), fixtureID)
}

// AssertParity compares X11-captured pixels against headless reference
// pixels for exact RGBA equality. Returns nil when every pixel matches.
//
// On mismatch, the function writes failure artifacts (actual X11 PNG
// and diff PNG) to testdata/artifacts/parity/<fixtureID>/ and returns
// an error with the first mismatching pixel coordinate, RGBA values,
// and artifact paths.
//
// Both pixel slices must have length width*height*4. Mismatched
// dimensions cause an error before pixel comparison.
//
// This function has no X11 dependency. Callers are responsible for
// checking X11 availability via renderer/x11.CheckX11Env() before
// invoking X11 capture.
func AssertParity(x11Pixels, headlessPixels []byte, width, height int, fixtureID string) error {
	if len(x11Pixels) != width*height*4 {
		return fmt.Errorf("x11 parity %s: x11 pixel buffer length %d, want %d",
			fixtureID, len(x11Pixels), width*height*4)
	}
	if len(headlessPixels) != width*height*4 {
		return fmt.Errorf("x11 parity %s: headless pixel buffer length %d, want %d",
			fixtureID, len(headlessPixels), width*height*4)
	}

	// Compare pixels exactly.
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			i := (y*width + x) * 4
			if x11Pixels[i+0] != headlessPixels[i+0] ||
				x11Pixels[i+1] != headlessPixels[i+1] ||
				x11Pixels[i+2] != headlessPixels[i+2] ||
				x11Pixels[i+3] != headlessPixels[i+3] {
				// Write artifacts before returning.
				if err := WriteParityArtifacts(x11Pixels, headlessPixels, width, height, fixtureID); err != nil {
					artifactDir := parityFixtureDir(fixtureID)
					return fmt.Errorf("x11 parity %s: pixel (%d,%d) mismatch; artifacts error: %w; artifacts in %s",
						fixtureID, x, y, err, artifactDir)
				}
				artifactDir := parityFixtureDir(fixtureID)
				return fmt.Errorf("x11 parity %s: pixel (%d,%d) = X11[%d,%d,%d,%d] headless[%d,%d,%d,%d]; artifacts in %s",
					fixtureID, x, y,
					x11Pixels[i+0], x11Pixels[i+1], x11Pixels[i+2], x11Pixels[i+3],
					headlessPixels[i+0], headlessPixels[i+1], headlessPixels[i+2], headlessPixels[i+3],
					artifactDir)
			}
		}
	}
	return nil
}

// WriteParityArtifacts writes the X11 PNG and a diff PNG (green highlights
// on mismatched pixels) to testdata/artifacts/parity/<fixtureID>/.
//
// The diff uses the existing writeDiffPixelBuffer function from this
// package to highlight mismatched pixels in bright green. The directory
// is created if it does not exist.
//
// Returns an error if any file cannot be written. A failed artifact write
// does not imply the pixel comparison result.
func WriteParityArtifacts(x11Pixels, headlessPixels []byte, width, height int, fixtureID string) error {
	dir := parityFixtureDir(fixtureID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create parity artifact dir %s: %w", dir, err)
	}

	// Write X11 actual PNG.
	x11Buf := adapter.NewPixelBuffer(width, height)
	copy(x11Buf.Pixels, x11Pixels)
	x11Path := filepath.Join(dir, fixtureID+"_x11.png")
	if err := headless.SavePNG(x11Buf, x11Path); err != nil {
		return fmt.Errorf("write x11 artifact %s: %w", x11Path, err)
	}

	// Build expected buffer for diff generation.
	headlessBuf := adapter.NewPixelBuffer(width, height)
	copy(headlessBuf.Pixels, headlessPixels)

	// Write diff PNG.
	diffPb := writeDiffPixelBuffer(x11Buf, headlessBuf)
	diffPath := filepath.Join(dir, fixtureID+"_diff.png")
	if err := headless.SavePNG(diffPb, diffPath); err != nil {
		return fmt.Errorf("write diff artifact %s: %w", diffPath, err)
	}

	return nil
}

// FillBackground fills the pixel buffer with a solid RGBA color.
// Every pixel becomes (r, g, b, a). This is useful when transparent
// or offscreen-style X11 capture is unavailable and both renderers
// must render on an opaque background for pixel parity.
//
// The pixels slice must have length width*height*4. If the slice is
// empty or nil, FillBackground is a no-op.
func FillBackground(pixels []byte, width, height int, r, g, b, a byte) {
	if len(pixels) < 4 {
		return
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			i := (y*width + x) * 4
			if i+3 >= len(pixels) {
				return
			}
			pixels[i+0] = r
			pixels[i+1] = g
			pixels[i+2] = b
			pixels[i+3] = a
		}
	}
}
