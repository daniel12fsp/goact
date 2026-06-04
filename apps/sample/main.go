package main

import (
	"fmt"
	"os"

	sampleapp "toolkit/apps/sample/app"
	boot "toolkit/bootstrap"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/font"
	fontsystem "toolkit/font/system"
	"toolkit/layout"
	renderhless "toolkit/renderer/headless"
	"toolkit/styles"
)

const (
	defaultWidth  = "640px"
	defaultHeight = "480px"
)

func resolveFontProvider() font.Provider {
	sp := fontsystem.NewProvider()
	if len(sp.Available()) > 0 {
		return sp
	}
	return font.BitmapProvider()
}

func main() {
	overrides, err := core.ParseCLIArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	driver, _, _, launchCfg, err := boot.Bootstrap(overrides, defaultWidth, defaultHeight)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fps := launchCfg.TargetFPS
	if fps <= 0 {
		fps = 60
	}

	screen := sampleapp.NewSampleScreen()
	rast := renderhless.NewRasterizer(styles.DefaultRegistry(), resolveFontProvider())

	renderFrame := func(w, h int, ops []layout.DrawOp) error {
		buf := rast.Snapshot(w, h, ops, nil)
		if d, ok := driver.(core.FrameBufferDrawer); ok {
			return d.DrawFrameBuffer(core.FrameBuffer{Width: w, Height: h, Pixels: buf.Pixels})
		}
		return fmt.Errorf("driver does not support frame buffer drawing")
	}

	// Snapshot mode: render one frame, save PNG, exit.
	if launchCfg.Snapshot {
		exitCode := snapshotSample(screen, driver, rast)
		os.Exit(exitCode)
	}

	exitCode := core.Run(driver, screen, renderFrame, core.RunConfig{
		FPS:         fps,
		Diagnostics: launchCfg.DiagnosticsEnabled,
	})
	os.Exit(exitCode)
}

// snapshotSample renders a single frame and saves to snapshot-sample.png.
func snapshotSample(app core.AppDefinition, driver core.Driver, rast *renderhless.Rasterizer) int {
	w, h := driver.Size()
	if w <= 0 {
		w = 640
	}
	if h <= 0 {
		h = 480
	}
	vp := flex.Rect{Width: float64(w), Height: float64(h)}

	tree := app.Render(vp)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(positioned)

	buf := rast.Snapshot(w, h, ops, nil)

	if d, ok := driver.(core.FrameBufferDrawer); ok {
		if err := d.DrawFrameBuffer(core.FrameBuffer{Width: w, Height: h, Pixels: buf.Pixels}); err != nil {
			fmt.Fprintf(os.Stderr, "error: snapshot draw: %v\n", err)
		}
	}
	if err := driver.Present(); err != nil {
		fmt.Fprintf(os.Stderr, "error: snapshot present: %v\n", err)
	}
	if err := renderhless.SavePNG(buf, "snapshot-sample.png"); err != nil {
		fmt.Fprintf(os.Stderr, "error: snapshot: %v\n", err)
		if cerr := driver.Close(); cerr != nil {
			fmt.Fprintf(os.Stderr, "error: driver close: %v\n", cerr)
		}
		return 1
	}
	if err := driver.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "error: driver close: %v\n", err)
	}
	return 0
}
