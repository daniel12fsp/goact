package main

import (
	"fmt"
	"os"
	"time"

	headless "toolkit/adapter/headless"
	x11driver "toolkit/adapter/x11"
	sampleapp "toolkit/apps/sample/app"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/font"
	fontsystem "toolkit/font/system"
	"toolkit/layout"
	renderhless "toolkit/renderer/headless"
	"toolkit/styles"
)

// Default launch configuration for the sample command.
// Size: 640px × 480px (see D013).
const (
	defaultWidth  = "640px"
	defaultHeight = "480px"
)

// ---------------------------------------------------------------------------
// Font provider — system fonts with bitmap fallback.
// ---------------------------------------------------------------------------

// resolveFontProvider creates a font provider preferring system fonts,
// falling back to the deterministic bitmap provider for testing.
func resolveFontProvider() font.Provider {
	sp := fontsystem.NewProvider()
	if len(sp.Available()) > 0 {
		return sp
	}
	return font.BitmapProvider()
}

// ---------------------------------------------------------------------------
// System clock — real time source for the sample app.
// ---------------------------------------------------------------------------

type sysClock struct{}

func (sysClock) Now() time.Time                  { return time.Now() }
func (sysClock) Since(t time.Time) time.Duration { return time.Since(t) }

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

	// 7. Create system clock and runtime.
	clk := &sysClock{}
	rt := core.NewRuntime(clk, float64(fps))

	// 8. Create sample screen (no external services required).
	screen := sampleapp.NewSampleScreen()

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

	wc := core.WindowConfig{Width: wPx, Height: hPx, Title: "Sample"}
	if _, err := driver.Init(wc); err != nil {
		fmt.Fprintf(os.Stderr, "error: driver init: %v\n", err)
		os.Exit(1)
	}

	// 11. Snapshot mode: render one frame, capture PNG, exit.
	if cfg.Snapshot {
		runSnapshotSample(screen, driver, wPx, hPx, cfg)
		return
	}

	// 12. Run: render the screen, present frames, clean up on exit.
	exitCode := run(screen, rt, driver, fps, cfg.DiagnosticsEnabled)
	if err := driver.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "error: driver close: %v\n", err)
	}
	os.Exit(exitCode)
}

func runSnapshotSample(screen *sampleapp.SampleScreen, driver core.Driver, wPx, hPx int, cfg core.LaunchConfig) {
	ep := core.NewEventPipeline()
	rc := core.NewRenderContext(ep)
	node := screen.Render(rc)
	viewport := flex.Rect{Width: float64(wPx), Height: float64(hPx)}
	positionedNodes, _ := layout.LayoutNode(&node, viewport)
	ops := layout.BuildDrawOps(positionedNodes)

	rast := renderhless.NewRasterizer(styles.DefaultRegistry(), resolveFontProvider())
	buf := rast.Snapshot(wPx, hPx, ops, nil)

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

	if err := renderhless.SavePNG(buf, "snapshot-sample.png"); err != nil {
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

// run drives the sample app lifecycle: mark dirty, present each frame.
// When diagnosticsEnabled is true, JSON Lines diagnostics are written to stdout.
type pixelBufferDrawer interface {
	DrawPixelBuffer(*headless.PixelBuffer) error
}

func drawFrame(rast *renderhless.Rasterizer, driver core.Driver, width, height int, ops []layout.DrawOp) error {
	buf := rast.Snapshot(width, height, ops, nil)
	if d, ok := driver.(*headless.Driver); ok {
		return d.WriteBackBuffer(buf.Pixels)
	}
	if d, ok := driver.(pixelBufferDrawer); ok {
		return d.DrawPixelBuffer(buf)
	}
	return nil
}

func run(screen *sampleapp.SampleScreen, rt *core.Runtime, driver core.Driver, fps int, diagnosticsEnabled bool) int {
	// Create the global event pipeline.
	pipeline := core.NewEventPipeline()
	pipeline.SetDirtyCallback(func() { rt.MarkDirty() })
	pipeline.SetInputActivityCallback(func() { rt.ResetCursorBlink() })
	pipeline.SetClipboard(driver.Clipboard())
	pipeline.SetDriver(driver)

	// Render context for per-frame status injection.
	rc := core.NewRenderContext(pipeline)

	// Persistent rasterizer for blink state across frames.
	rast := renderhless.NewRasterizer(styles.DefaultRegistry(), resolveFontProvider())

	// Mark dirty at the start so the first frame renders.
	rt.MarkDirty()

	var diagWriter *core.DiagnosticsWriter
	if diagnosticsEnabled {
		diagWriter = core.NewDiagnosticsWriter(os.Stdout)
	}

	period := time.Second / time.Duration(fps)
	ticker := time.NewTicker(period)
	defer ticker.Stop()

	lastW, lastH := driver.Size()

	for range ticker.C {
		// Poll and process platform events through the global pipeline.
		events, err := driver.Poll()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: driver poll: %v\n", err)
			return 1
		}
		if pipeline.Process(events, screen) {
			rt.MarkDirty()
		}
		curW, curH := driver.Size()
		if curW != lastW || curH != lastH {
			lastW, lastH = curW, curH
			rt.MarkDirty()
		}

		// Schedule blink redraw: mark dirty when focused input exists
		// and the blink interval has elapsed.
		if !rt.IsDirty() && pipeline.HasFocusedInput() && rt.CursorBlinkDue() {
			rt.MarkDirty()
		}

		if rt.BeginFrame() {
			frameStart := time.Now()
			w, h := driver.Size()
			if w <= 0 {
				w = 640
			}
			if h <= 0 {
				h = 480
			}
			viewport := flex.Rect{Width: float64(w), Height: float64(h)}
			node := screen.Render(rc)
			pipeline.PropagateFocus(&node)
			ops, regions := screen.RenderToOps(&node, viewport)

			// Feed hit regions to the pipeline for next click routing.
			hitResults := make([]core.HitResult, len(regions))
			for i, r := range regions {
				hitResults[i] = core.HitResult{Target: screen.TargetForRegion(r), Region: r}
			}
			pipeline.UpdateTree(hitResults)

			// Sync cursor blink state from runtime to rasterizer.
			rast.SetCursorBlinkVisible(rt.CursorBlinkVisible())

			if err := drawFrame(rast, driver, w, h, ops); err != nil {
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
