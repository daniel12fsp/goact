package automation

import (
	"fmt"
	"path/filepath"

	adapter "toolkit/adapter/headless"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/font"
	"toolkit/layout"
	renderhless "toolkit/renderer/headless"
	"toolkit/styles"
	"toolkit/testkit"
)

// SnapshotOpts configures a snapshot capture.
type SnapshotOpts struct {
	// Golden is the path to the golden PNG baseline for comparison.
	// When empty, only the pixel buffer is returned without comparison.
	Golden string

	// ImageProviders supplies pixel image sources for rasterisation.
	// When nil, image nodes render as placeholders.
	ImageProviders map[string]core.PixelImageProvider
}

// Snapshot renders the app through the harness's viewport and rasterizes
// to a pixel buffer. When opts.Golden is set, it also compares against
// the golden baseline and writes failure artifacts on mismatch.
//
// Returns an error if rendering, rasterization, or golden comparison fails.
func Snapshot(h *testkit.Harness, app core.AppDefinition, opts SnapshotOpts) error {
	buf, err := Capture(h, app, opts.ImageProviders)
	if err != nil {
		return err
	}

	if opts.Golden != "" {
		if err := testkit.AssertPNGGolden(buf.Pixels, buf.Width, buf.Height, opts.Golden); err != nil {
			return fmt.Errorf("automation: golden mismatch: %w", err)
		}
	}
	return nil
}

// Capture renders the app through the harness's viewport and returns
// a raw pixel buffer without golden comparison.
func Capture(h *testkit.Harness, app core.AppDefinition, imageProviders map[string]core.PixelImageProvider) (*adapter.PixelBuffer, error) {
	w := h.Width()
	hPx := h.Height()
	if w <= 0 {
		w = 640
	}
	if hPx <= 0 {
		hPx = 480
	}

	vp := flex.Rect{Width: float64(w), Height: float64(hPx)}

	tree := app.Render(vp)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(positioned)

	rast := renderhless.NewRasterizer(styles.DefaultRegistry(), font.BitmapProvider())
	buf := rast.Snapshot(w, hPx, ops, imageProviders)

	return buf, nil
}

// SnapshotWithGolden is a convenience that calls Snapshot with a golden
// path derived from the test package directory and name.
func SnapshotWithGolden(h *testkit.Harness, app core.AppDefinition, pkgDir, testName string, imageProviders map[string]core.PixelImageProvider) error {
	goldenPath := filepath.Join(pkgDir, "testdata", "golden", testName+".png")
	return Snapshot(h, app, SnapshotOpts{
		Golden:         goldenPath,
		ImageProviders: imageProviders,
	})
}
