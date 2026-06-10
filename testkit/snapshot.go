package testkit

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	adapter "toolkit/adapter/headless"
	"toolkit/core"
	"toolkit/render"
	headless "toolkit/renderer/headless"
)

// updateModeEnabled reports whether UPDATE_GOLDEN=1 is set,
// allowing golden baselines to be created or overwritten.
func updateModeEnabled() bool {
	return os.Getenv("UPDATE_GOLDEN") == "1"
}

// SnapshotHelpers provides convenience builders for test snapshots.
// All methods return self for chaining.

// BuildDiagnosticsSnapshot creates a DiagnosticsSnapshot from a Runtime.
func BuildDiagnosticsSnapshot(rt *core.Runtime) core.DiagnosticsSnapshot {
	cs := rt.Counters()
	return core.DiagnosticsSnapshot{
		TotalFrames:   cs.TotalFrames,
		IdleFrames:    cs.IdleFrames,
		DroppedFrames: cs.DroppedFrames,
		FrameBudget:   core.FrameBudget,
	}
}

// BuildFocusSnapshot creates a FocusSnapshot from a FocusManager.
func BuildFocusSnapshot(fm *core.FocusManager) core.FocusSnapshot {
	focused := fm.Focused()
	id := "<nil>"
	if focused != "" {
		id = kindName(focused)
	}
	return core.FocusSnapshot{Focused: id}
}

// kindName returns a short type name for any value.
func kindName(v interface{}) string {
	switch v := v.(type) {
	case render.InstanceKey:
		return string(v)
	case core.Target:
		return "*core.Target"
	default:
		return "*interface{}"
	}
}

// BuildSignalSnapshot creates a SignalSnapshot from name and value.
func BuildSignalSnapshot(name, value string) core.SignalSnapshot {
	return core.SignalSnapshot{Name: name, Value: value}
}

// BuildTextSnapshot creates a TextSnapshot from a slice of strings.
func BuildTextSnapshot(lines ...string) core.TextSnapshot {
	return core.TextSnapshot{Lines: lines}
}

// BuildDrawOpSnapshot creates a DrawOpSnapshot from a render frame.
func BuildDrawOpSnapshot(frame render.Frame) core.DrawOpSnapshot {
	ops := make([]string, len(frame.DrawOps))
	for i, op := range frame.DrawOps {
		ops[i] = renderDrawOpString(op)
	}
	return core.DrawOpSnapshot{Ops: ops}
}

// drawOpKindName returns a human-readable name for a render Kind.
func drawOpKindName(k render.Kind) string {
	switch k {
	case render.KindView:
		return "View"
	case render.KindText:
		return "Text"
	case render.KindImage:
		return "Image"
	case render.KindStack:
		return "Stack"
	default:
		return "Unknown"
	}
}

// renderDrawOpString formats a DrawOp as a deterministic string.
func renderDrawOpString(op render.DrawOp) string {
	return drawOpKindName(op.Kind)
}

// DrawOpKinds returns the kind names for all draw ops in a frame.
// Useful for compact test assertions.
func DrawOpKinds(frame render.Frame) []string {
	kinds := make([]string, len(frame.DrawOps))
	for i, op := range frame.DrawOps {
		kinds[i] = drawOpKindName(op.Kind)
	}
	return kinds
}

// BuildComponentSnapshot creates a ComponentSnapshot with the given name and kind.
func BuildComponentSnapshot(name, kind string) core.ComponentSnapshot {
	return core.ComponentSnapshot{Name: name, Kind: kind}
}

// ComponentSnapshotFromSignal builds a ComponentSnapshot wrapping a single signal.
func ComponentSnapshotFromSignal(sig core.SignalSnapshot) core.ComponentSnapshot {
	return core.ComponentSnapshot{
		Name:    sig.Name,
		Kind:    "Signal",
		Signals: []core.SignalSnapshot{sig},
	}
}

// ComponentSnapshotFromInput builds a ComponentSnapshot wrapping an input state.
func ComponentSnapshotFromInput(text string, cursor int) core.ComponentSnapshot {
	in := &core.InputSnapshot{Text: text, Cursor: cursor}
	return core.ComponentSnapshot{
		Name:  text,
		Kind:  "Input",
		Input: in,
	}
}

// BuildImageSnapshot creates a populated Image snapshot from width, height,
// and RGBA pixel data. The pixel data is deep-copied.
func BuildImageSnapshot(width, height int, pixels []byte) core.RuntimeSnapshot {
	return core.NewSnapshotBuilder(time.Time{}).
		WithImage(width, height, pixels).
		Build()
}

// AssertImagePixel asserts that a specific (x,y) coordinate in a snapshot's
// image data matches the expected RGBA values. Returns an error on mismatch
// or if the snapshot has no image data.
func AssertImagePixel(snap core.RuntimeSnapshot, x, y, r, g, b, a int) error {
	if !snap.HasImage() {
		return fmt.Errorf("snapshot has no image data")
	}
	w, h, pixels := snap.Image()
	if x < 0 || x >= w || y < 0 || y >= h {
		return fmt.Errorf("pixel (%d,%d) out of bounds for %dx%d image", x, y, w, h)
	}
	idx := (y*w + x) * 4
	gotR, gotG, gotB, gotA := int(pixels[idx+0]), int(pixels[idx+1]), int(pixels[idx+2]), int(pixels[idx+3])
	if gotR != r || gotG != g || gotB != b || gotA != a {
		return fmt.Errorf("pixel (%d,%d) = [%d,%d,%d,%d], want [%d,%d,%d,%d]",
			x, y, gotR, gotG, gotB, gotA, r, g, b, a)
	}
	return nil
}

// ---------------------------------------------------------------------------
// PNG golden snapshot helpers
// ---------------------------------------------------------------------------

// GoldenPath returns the path to a golden PNG file for the given test name.
// The file is stored under testdata/golden/ relative to the caller's package.
func GoldenPath(pkgDir, testName string) string {
	return filepath.Join(pkgDir, "testdata", "golden", testName+".png")
}

// artifactDir returns the directory for failure artifacts derived from the
// golden path. Artifacts are written under testdata/artifacts/ mirroring
// the golden path subdirectory structure.
func artifactDir(goldenPath string) string {
	// Convert e.g. "testdata/golden/flex_compat/foo.png" to "testdata/artifacts/flex_compat/"
	rel, err := filepath.Rel("testdata/golden", filepath.Dir(goldenPath))
	if err != nil {
		return "testdata/artifacts"
	}
	if rel == "." || rel == "" {
		return "testdata/artifacts"
	}
	return filepath.Join("testdata", "artifacts", rel)
}

// artifactName strips the .png extension from a golden path and returns
// the base name for use in artifact file names.
func artifactName(goldenPath string) string {
	base := filepath.Base(goldenPath)
	ext := filepath.Ext(base)
	return base[:len(base)-len(ext)]
}

// writeDiffPixelBuffer creates a diff PixelBuffer where mismatched pixels
// between actual and expected are highlighted in bright green.
func writeDiffPixelBuffer(actual, expected *adapter.PixelBuffer) *adapter.PixelBuffer {
	w := actual.Width
	h := actual.Height
	diff := adapter.NewPixelBuffer(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			if actual.Pixels[i+0] != expected.Pixels[i+0] ||
				actual.Pixels[i+1] != expected.Pixels[i+1] ||
				actual.Pixels[i+2] != expected.Pixels[i+2] ||
				actual.Pixels[i+3] != expected.Pixels[i+3] {
				// Mismatch: highlight in bright green.
				diff.Pixels[i+0] = 0
				diff.Pixels[i+1] = 255
				diff.Pixels[i+2] = 0
				diff.Pixels[i+3] = 255
			} else {
				// Match: dim gray representation.
				diff.Pixels[i+0] = expected.Pixels[i+0] / 4
				diff.Pixels[i+1] = expected.Pixels[i+1] / 4
				diff.Pixels[i+2] = expected.Pixels[i+2] / 4
				diff.Pixels[i+3] = expected.Pixels[i+3]
			}
		}
	}
	return diff
}

// writeFailureArtifacts writes actual and diff PNG files to the artifact
// directory derived from the golden path. The artifact directory is created
// if it does not exist.
func writeFailureArtifacts(actualPixels []byte, width, height int, goldenPath string) error {
	dir := artifactDir(goldenPath)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create artifact dir %s: %w", dir, err)
	}

	name := artifactName(goldenPath)
	actualPath := filepath.Join(dir, name+"_actual.png")
	diffPath := filepath.Join(dir, name+"_diff.png")

	// Write actual PNG.
	pb := adapter.NewPixelBuffer(width, height)
	copy(pb.Pixels, actualPixels)
	if err := headless.SavePNG(pb, actualPath); err != nil {
		return fmt.Errorf("write actual artifact %s: %w", actualPath, err)
	}

	// Write diff PNG by loading golden and comparing (only if sizes match).
	golden, err := headless.LoadPNG(goldenPath)
	if err == nil && golden.Width == width && golden.Height == height {
		diffPb := writeDiffPixelBuffer(pb, golden)
		if err := headless.SavePNG(diffPb, diffPath); err != nil {
			return fmt.Errorf("write diff artifact %s: %w", diffPath, err)
		}
	}

	return nil
}

// AssertPNGGolden compares a PixelBuffer against a golden PNG file.
//
// If the golden file does not exist:
//   - When UPDATE_GOLDEN=1, the golden file is created from the current buffer.
//   - Otherwise, validation fails with a missing baseline error.
//
// If the golden file exists and UPDATE_GOLDEN=1, the golden is overwritten
// with the current buffer (rebaseline).
//
// On pixel mismatch (update mode disabled), failure artifacts (actual and
// diff PNGs) are written under testdata/artifacts/ for inspection.
// Returns an error on mismatch or I/O failure.
func AssertPNGGolden(pixels []byte, width, height int, goldenPath string) error {
	// If update mode is enabled, create or overwrite the golden file and return.
	if updateModeEnabled() {
		if err := os.MkdirAll(filepath.Dir(goldenPath), 0o750); err != nil {
			return fmt.Errorf("create golden dir %s: %w", filepath.Dir(goldenPath), err)
		}
		pb := adapter.NewPixelBuffer(width, height)
		copy(pb.Pixels, pixels)
		if err := headless.SavePNG(pb, goldenPath); err != nil {
			return fmt.Errorf("save golden %s: %w", goldenPath, err)
		}
		return nil
	}

	// Normal mode: golden must already exist.
	_, err := os.Stat(goldenPath)
	if os.IsNotExist(err) {
		return fmt.Errorf("golden baseline %s does not exist; set UPDATE_GOLDEN=1 to create it", goldenPath)
	}
	if err != nil {
		return fmt.Errorf("stat golden %s: %w", goldenPath, err)
	}

	// Load golden file.
	golden, err := headless.LoadPNG(goldenPath)
	if err != nil {
		return fmt.Errorf("load golden %s: %w", goldenPath, err)
	}

	if golden.Width != width || golden.Height != height {
		if werr := writeFailureArtifacts(pixels, width, height, goldenPath); werr != nil {
			return fmt.Errorf("golden %s: size %dx%d, want %dx%d; artifacts error: %w",
				goldenPath, golden.Width, golden.Height, width, height, werr)
		}
		return fmt.Errorf("golden %s: size %dx%d, want %dx%d",
			goldenPath, golden.Width, golden.Height, width, height)
	}

	// Compare pixels.
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			i := (y*width + x) * 4
			gi := (y*golden.Width + x) * 4
			if pixels[i+0] != golden.Pixels[gi+0] ||
				pixels[i+1] != golden.Pixels[gi+1] ||
				pixels[i+2] != golden.Pixels[gi+2] ||
				pixels[i+3] != golden.Pixels[gi+3] {
				if err := writeFailureArtifacts(pixels, width, height, goldenPath); err != nil {
					return fmt.Errorf("golden %s: pixel (%d,%d) mismatch; artifacts error: %w", goldenPath, x, y, err)
				}
				return fmt.Errorf("golden %s: pixel (%d,%d) = [%d,%d,%d,%d], want [%d,%d,%d,%d]; artifacts written to %s",
					goldenPath, x, y,
					pixels[i+0], pixels[i+1], pixels[i+2], pixels[i+3],
					golden.Pixels[gi+0], golden.Pixels[gi+1], golden.Pixels[gi+2], golden.Pixels[gi+3],
					artifactDir(goldenPath))
			}
		}
	}
	return nil
}

// AssertPNGGoldenDigest compares a PixelBuffer's digest against a golden
// digest file. If the golden digest file does not exist, it is created.
// This is a lightweight alternative to full pixel comparison when only
// stability of the entire frame matters.
// AssertPNGGoldenDigest compares a PixelBuffer's digest against a golden
// digest file.
//
// If the golden digest file does not exist:
//   - When UPDATE_GOLDEN=1, the golden digest file is created.
//   - Otherwise, validation fails with a missing baseline error.
//
// If the golden digest file exists and UPDATE_GOLDEN=1, it is overwritten
// (rebaseline).
//
// This is a lightweight alternative to full pixel comparison when only
// stability of the entire frame matters.
func AssertPNGGoldenDigest(pixels []byte, width, height int, goldenPath string) error {
	pb := adapter.NewPixelBuffer(width, height)
	copy(pb.Pixels, pixels)
	digest := headless.Digest(pb)

	goldenDigestPath := goldenPath + ".digest"

	// Update mode: create or overwrite digest.
	if updateModeEnabled() {
		if err := os.MkdirAll(filepath.Dir(goldenDigestPath), 0o750); err != nil {
			return fmt.Errorf("create digest dir %s: %w", filepath.Dir(goldenDigestPath), err)
		}
		if err := os.WriteFile(goldenDigestPath, []byte(digest), 0o600); err != nil {
			return fmt.Errorf("save golden digest %s: %w", goldenDigestPath, err)
		}
		return nil
	}

	data, err := os.ReadFile(filepath.Clean(goldenDigestPath))
	if os.IsNotExist(err) {
		return fmt.Errorf("golden digest %s does not exist; set UPDATE_GOLDEN=1 to create it", goldenDigestPath)
	}
	if err != nil {
		return fmt.Errorf("read golden digest %s: %w", goldenDigestPath, err)
	}

	got := string(data)
	if got != digest {
		return fmt.Errorf("golden digest mismatch for %s: got %s, want %s",
			goldenPath, digest, got)
	}
	return nil
}
