package automation

import (
	"context"
	"path/filepath"
	"toolkit/ferror"

	adapter "toolkit/adapter/headless"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/font"
	toolkitimage "toolkit/image"
	"toolkit/layout"
	renderhless "toolkit/renderer/headless"
	"toolkit/styles"
	"toolkit/testkit"
	"toolkit/ui"
)

// SnapshotOpts configures a snapshot capture.
type SnapshotOpts struct {
	// Golden is the path to the golden PNG baseline for comparison.
	// When empty, only the pixel buffer is returned without comparison.
	Golden string
}

// Snapshot renders the app through the harness's viewport and rasterizes
// to a pixel buffer. When opts.Golden is set, it also compares against
// the golden baseline and writes failure artifacts on mismatch.
//
// Returns an error if rendering, rasterization, or golden comparison fails.
func Snapshot(h *testkit.Harness, app core.AppDefinition, opts SnapshotOpts) error {
	buf, err := Capture(h, app)
	if err != nil {
		return err
	}

	if opts.Golden != "" {
		if err := testkit.AssertPNGGolden(buf.Pixels, buf.Width, buf.Height, opts.Golden); err != nil {
			return ferror.Errorf("automation", "assertGolden", "mismatch", err)
		}
	}
	return nil
}

// Capture renders the app through the harness's viewport and returns
// a raw pixel buffer without golden comparison.
func Capture(h *testkit.Harness, app core.AppDefinition) (*adapter.PixelBuffer, error) {
	w := h.Width()
	hPx := h.Height()
	if w <= 0 {
		w = 640
	}
	if hPx <= 0 {
		hPx = 480
	}

	vp := flex.Rect{Width: float64(w), Height: float64(hPx)}

	fontProvider := font.BitmapProvider()
	measurer := layout.NewFontMeasurer(fontProvider)

	node := app.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), toolkitimage.NewLoader(toolkitimage.DefaultProvider()), measurer)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(positioned)

	rast := renderhless.NewRasterizer(styles.DefaultRegistry(), fontProvider)
	buf := rast.Snapshot(w, hPx, ops)

	return buf, nil
}

// SnapshotWithGolden is a convenience that calls Snapshot with a golden
// path derived from the test package directory and name.
func SnapshotWithGolden(h *testkit.Harness, app core.AppDefinition, pkgDir, testName string) error {
	goldenPath := filepath.Join(pkgDir, "testdata", "golden", testName+".png")
	return Snapshot(h, app, SnapshotOpts{
		Golden: goldenPath,
	})
}
