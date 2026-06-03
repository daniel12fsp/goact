package main

import (
	"fmt"
	"os"
	"time"

	headless "toolkit/adapter/headless"
	x11driver "toolkit/adapter/x11"
	barapp "toolkit/apps/bar/app"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/font"
	toolkitimage "toolkit/image"
	"toolkit/layout"
	renderhless "toolkit/renderer/headless"
	"toolkit/styles"
)

// Default launch configuration for the bar command.
// Size: 100% display width × 32px fixed height (see D013, D015).
const (
	defaultWidth  = "100%"
	defaultHeight = "32px"
)

// ---------------------------------------------------------------------------
// System service implementations — real system integrations added later.
// ---------------------------------------------------------------------------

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

// ---------------------------------------------------------------------------
// main — command wiring only
// ---------------------------------------------------------------------------

func main() {
	// 1. Parse CLI arguments.
	overrides, err := core.ParseCLIArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// 2. Default launch config with explicit size expressions.
	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr(defaultWidth, core.AxisWidth),
		Height: core.ParseSizeExpr(defaultHeight, core.AxisHeight),
	}

	// 3. Apply CLI overrides.
	cfg = cfg.ApplyCLIOverrides(overrides)

	// 4. Validate configuration before any side effects.
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// 5. Validate snapshot preconditions before any side effects.
	if err := cfg.ValidateSnapshot(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// 6. Select target FPS.
	fps := cfg.TargetFPS
	if fps <= 0 {
		fps = 60
	}

	// 7. Create system clock and service implementations.
	clk := &sysClock{}
	cpuSvc := &sysCPUService{}
	volSvc := &sysVolumeService{}
	clkSvc := &sysClockService{clock: clk, layout: time.Kitchen}

	// 8. Create runtime and bar app.
	rt := core.NewRuntime(clk, float64(fps))
	bar := barapp.NewBar(cpuSvc, volSvc, clkSvc, rt)

	// 9. Resolve size expressions before driver init.
	baseW, baseH := 1920, 1080
	wPx, hPx, err := cfg.ResolveLaunchSizes(baseW, baseH)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// 10. Select and initialise platform driver.
	// Default (empty/zero Mode) selects X11. --headless overrides.
	var driver core.Driver
	switch cfg.Mode {
	case core.ModeHeadless:
		driver = headless.NewDriver(wPx, hPx)
	default:
		driver = x11driver.NewDriver()
	}

	wc := core.WindowConfig{Width: wPx, Height: hPx, Title: "Bar"}
	if _, err := driver.Init(wc); err != nil {
		fmt.Fprintf(os.Stderr, "error: driver init: %v\n", err)
		os.Exit(1)
	}

	// 11. Snapshot mode: render one frame, capture PNG, exit.
	if cfg.Snapshot {
		runSnapshotBar(bar, driver, wPx, hPx, cfg)
		return
	}

	// 12. Run: poll services, present frames, clean up on exit.
	exitCode := run(bar, rt, driver, fps, cfg.DiagnosticsEnabled)
	if err := driver.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "error: driver close: %v\n", err)
	}
	os.Exit(exitCode)
}

// run drives the bar lifecycle: poll services each tick, present output.
// When diagnosticsEnabled is true, JSON Lines diagnostics are written to stdout.
type pixelBufferDrawer interface {
	DrawPixelBuffer(*headless.PixelBuffer) error
}

func renderBuffer(width, height int, ops []layout.DrawOp, imageProviders map[string]core.PixelImageProvider) *headless.PixelBuffer {
	rast := renderhless.NewRasterizer(styles.DefaultRegistry(), font.BitmapProvider())
	return rast.Snapshot(width, height, ops, imageProviders)
}

func drawFrame(driver core.Driver, width, height int, ops []layout.DrawOp, imageProviders map[string]core.PixelImageProvider) error {
	buf := renderBuffer(width, height, ops, imageProviders)
	if d, ok := driver.(*headless.Driver); ok {
		return d.WriteBackBuffer(buf.Pixels)
	}
	if d, ok := driver.(pixelBufferDrawer); ok {
		return d.DrawPixelBuffer(buf)
	}
	return nil
}

func driverWidth(driver core.Driver, fallback int) int {
	w, _ := driver.Size()
	if w <= 0 {
		return fallback
	}
	return w
}

func driverHeight(driver core.Driver, fallback int) int {
	_, h := driver.Size()
	if h <= 0 {
		return fallback
	}
	return h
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

func runSnapshotBar(bar *barapp.Bar, driver core.Driver, wPx, hPx int, cfg core.LaunchConfig) {
	bar.Poll()
	node := bar.Render()
	viewport := flex.Rect{Width: float64(wPx), Height: float64(hPx)}
	positionedNodes, _ := layout.LayoutNode(node, viewport)
	ops := layout.BuildDrawOps(positionedNodes)

	buf := renderBuffer(wPx, hPx, ops, barImageProviders())

	switch cfg.Mode {
	case core.ModeHeadless:
		hdrv, ok := driver.(*headless.Driver)
		if !ok {
			fmt.Fprintf(os.Stderr, "error: snapshot requires headless driver\n")
			if err := driver.Close(); err != nil {
				fmt.Fprintf(os.Stderr, "error: driver close: %v\n", err)
			}
			os.Exit(1)
		}
		if err := hdrv.WriteBackBuffer(buf.Pixels); err != nil {
			fmt.Fprintf(os.Stderr, "error: snapshot back buffer: %v\n", err)
			if err := driver.Close(); err != nil {
				fmt.Fprintf(os.Stderr, "error: driver close: %v\n", err)
			}
			os.Exit(1)
		}
		if err := driver.Present(); err != nil {
			fmt.Fprintf(os.Stderr, "error: snapshot present: %v\n", err)
			if err := driver.Close(); err != nil {
				fmt.Fprintf(os.Stderr, "error: driver close: %v\n", err)
			}
			os.Exit(1)
		}
	default:
		if x11drv, ok := driver.(*x11driver.Driver); ok {
			if err := x11drv.DrawPixelBuffer(buf); err != nil {
				fmt.Fprintf(os.Stderr, "error: snapshot draw: %v\n", err)
			}
			if err := driver.Present(); err != nil {
				fmt.Fprintf(os.Stderr, "error: snapshot present: %v\n", err)
			}
		}
	}

	if err := renderhless.SavePNG(buf, "snapshot-bar.png"); err != nil {
		fmt.Fprintf(os.Stderr, "error: snapshot: %v\n", err)
		if err := driver.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "error: driver close: %v\n", err)
		}
		os.Exit(1)
	}
	if err := driver.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "error: driver close: %v\n", err)
	}
	os.Exit(0)
}

func run(bar *barapp.Bar, rt *core.Runtime, driver core.Driver, fps int, diagnosticsEnabled bool) int {
	imageProviders := barImageProviders()
	pipeline := core.NewEventPipeline()

	var diagWriter *core.DiagnosticsWriter
	if diagnosticsEnabled {
		diagWriter = core.NewDiagnosticsWriter(os.Stdout)
	}

	period := time.Second / time.Duration(fps)
	ticker := time.NewTicker(period)
	defer ticker.Stop()

	for range ticker.C {
		bar.Poll()

		// Always poll platform events every tick for interactive
		// responsiveness. Even on clean frames the event queue
		// must be drained so close and input events are not lost.
		events, err := driver.Poll()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: driver poll: %v\n", err)
			return 1
		}
		_ = pipeline.Process(events, bar)

		if rt.BeginFrame() {
			frameStart := time.Now()

			w, h := driverWidth(driver, 1920), driverHeight(driver, 32)
			ops := bar.DrawOps(flex.Rect{Width: float64(w), Height: float64(h)})
			if err := drawFrame(driver, w, h, ops, imageProviders); err != nil {
				fmt.Fprintf(os.Stderr, "error: render frame: %v\n", err)
				return 1
			}

			if err := driver.Present(); err != nil {
				fmt.Fprintf(os.Stderr, "error: driver present: %v\n", err)
				return 1
			}
			rt.EndFrame()

			if diagWriter != nil {
				cs := rt.Counters()
				diag := core.FrameDiagnostics{
					FrameIndex:         cs.TotalFrames + cs.IdleFrames - 1,
					TotalFrameDuration: time.Since(frameStart),
					Rendered:           true,
				}
				if err := diagWriter.WriteFrame(diag); err != nil {
					fmt.Fprintf(os.Stderr, "error: write diagnostics: %v\n", err)
				}
			}
		} else if diagWriter != nil {
			cs := rt.Counters()
			diag := core.FrameDiagnostics{
				FrameIndex:    cs.TotalFrames + cs.IdleFrames - 1,
				Rendered:      false,
				SkippedReason: "clean",
			}
			if err := diagWriter.WriteFrame(diag); err != nil {
				fmt.Fprintf(os.Stderr, "error: write diagnostics: %v\n", err)
			}
		}
	}
	return 0
}
