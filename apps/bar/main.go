package main

import (
	"fmt"
	"os"
	"time"

	barapp "toolkit/apps/bar/app"
	boot "toolkit/bootstrap"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/font"
	toolkitimage "toolkit/image"
	"toolkit/layout"
	renderhless "toolkit/renderer/headless"
	"toolkit/styles"
)

const (
	defaultWidth  = "100%"
	defaultHeight = "32px"
)

type sysClock struct{}

func (sysClock) Now() time.Time                  { return time.Now() }
func (sysClock) Since(t time.Time) time.Duration { return time.Since(t) }

type sysCPUService struct{}

func (sysCPUService) CPU() (float64, error) { return 0, nil }

type sysVolumeService struct{}

func (sysVolumeService) Volume() (float64, bool, error) { return 0, false, nil }

type sysClockService struct {
	clock  core.Clock
	layout string
}

func (s *sysClockService) Now() string { return s.clock.Now().Format(s.layout) }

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

	clk := &sysClock{}
	cpuSvc := &sysCPUService{}
	volSvc := &sysVolumeService{}
	clkSvc := &sysClockService{clock: clk, layout: time.Kitchen}

	bar := barapp.NewBar(cpuSvc, volSvc, clkSvc)

	rast := renderhless.NewRasterizer(styles.DefaultRegistry(), font.BitmapProvider())
	imageProviders := barImageProviders()

	renderFrame := func(w, h int, ops []layout.DrawOp) error {
		buf := rast.Snapshot(w, h, ops, imageProviders)
		if d, ok := driver.(core.FrameBufferDrawer); ok {
			return d.DrawFrameBuffer(core.FrameBuffer{Width: w, Height: h, Pixels: buf.Pixels})
		}
		return fmt.Errorf("driver does not support frame buffer drawing")
	}

	// Snapshot mode: render one frame, save PNG, exit.
	if launchCfg.Snapshot {
		exitCode := snapshotBar(bar, driver, rast, imageProviders)
		os.Exit(exitCode)
	}

	exitCode := core.Run(driver, bar, renderFrame, core.RunConfig{
		FPS:         fps,
		Diagnostics: launchCfg.DiagnosticsEnabled,
	})
	os.Exit(exitCode)
}

// snapshotBar renders a single frame and saves to snapshot-bar.png.
func snapshotBar(app core.AppDefinition, driver core.Driver, rast *renderhless.Rasterizer, providers map[string]core.PixelImageProvider) int {
	w, h := driver.Size()
	if w <= 0 {
		w = 800
	}
	if h <= 0 {
		h = 32
	}
	vp := flex.Rect{Width: float64(w), Height: float64(h)}

	tree := app.Render(vp)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(positioned)

	buf := rast.Snapshot(w, h, ops, providers)

	// Push to driver so the output is visible.
	if d, ok := driver.(core.FrameBufferDrawer); ok {
		if err := d.DrawFrameBuffer(core.FrameBuffer{Width: w, Height: h, Pixels: buf.Pixels}); err != nil {
			fmt.Fprintf(os.Stderr, "error: snapshot draw: %v\n", err)
		}
	}
	if err := driver.Present(); err != nil {
		fmt.Fprintf(os.Stderr, "error: snapshot present: %v\n", err)
	}
	if err := renderhless.SavePNG(buf, "snapshot-bar.png"); err != nil {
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

func barImageProviders() map[string]core.PixelImageProvider {
	paths := []string{barapp.IconCPUSource, barapp.IconVolumeMutedSource, barapp.IconVolumeLowSource, barapp.IconVolumeMediumSource, barapp.IconVolumeHighSource}
	provider := toolkitimage.NewSVGProvider()
	out := make(map[string]core.PixelImageProvider, len(paths))
	for _, src := range paths {
		path := "apps/bar/" + src
		if err := provider.Warm(path); err != nil {
			continue
		}
		h, err := provider.Load(path)
		if err != nil {
			continue
		}
		px, err := provider.Get(h)
		if err == nil {
			out[src] = px
		}
	}
	return out
}
