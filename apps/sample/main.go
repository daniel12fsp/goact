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
	"toolkit/layout"
	renderhless "toolkit/renderer/headless"
)

// Default launch configuration for the sample command.
// Size: 640px × 480px (see D013).
const (
	defaultWidth  = "640px"
	defaultHeight = "480px"
)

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
		node := screen.Render()
		viewport := flex.Rect{Width: float64(wPx), Height: float64(hPx)}
		positionedNodes, _ := layout.LayoutNode(&node, viewport)
		ops := layout.BuildDrawOps(positionedNodes)

		var buf *headless.PixelBuffer

		switch cfg.Mode {
		case core.ModeHeadless:
			// Headless snapshot path: render into PixelBuffer via headless rasterizer.
			rast := renderhless.NewRasterizer(nil, nil)
			buf = rast.Snapshot(wPx, hPx, ops, nil)

			hdrv, ok := driver.(*headless.Driver)
			if !ok {
				fmt.Fprintf(os.Stderr, "error: snapshot requires headless driver\n")
				_ = driver.Close()
				os.Exit(1)
			}
			if err := hdrv.WriteBackBuffer(buf.Pixels); err != nil {
				fmt.Fprintf(os.Stderr, "error: snapshot back buffer: %v\n", err)
				_ = driver.Close()
				os.Exit(1)
			}
			if err := driver.Present(); err != nil {
				fmt.Fprintf(os.Stderr, "error: snapshot present: %v\n", err)
				_ = driver.Close()
				os.Exit(1)
			}

		default:
			// X11 snapshot path: render draw ops into the X11 window and
			// capture back via GetImage.
			x11drv, ok := driver.(*x11driver.Driver)
			if !ok {
				fmt.Fprintf(os.Stderr, "error: snapshot requires X11 driver\n")
				_ = driver.Close()
				os.Exit(1)
			}
			var err error
			buf, err = x11drv.RenderAndCapture(ops)
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: snapshot render/capture: %v\n", err)
				_ = driver.Close()
				os.Exit(1)
			}
		}

		if err := renderhless.SavePNG(buf, "snapshot-sample.png"); err != nil {
			fmt.Fprintf(os.Stderr, "error: snapshot: %v\n", err)
			_ = driver.Close()
			os.Exit(1)
		}

		_ = driver.Close()
		os.Exit(0)
	}

	// 12. Run: render the screen, present frames, clean up on exit.
	exitCode := run(screen, rt, driver, fps, cfg.DiagnosticsEnabled)
	_ = driver.Close()
	os.Exit(exitCode)
}

// run drives the sample app lifecycle: mark dirty, present each frame.
// When diagnosticsEnabled is true, JSON Lines diagnostics are written to stdout.
func run(screen *sampleapp.SampleScreen, rt *core.Runtime, driver core.Driver, fps int, diagnosticsEnabled bool) int {
	// Mark dirty at the start so the first frame renders.
	rt.MarkDirty()

	var diagWriter *core.DiagnosticsWriter
	if diagnosticsEnabled {
		diagWriter = core.NewDiagnosticsWriter(os.Stdout)
	}

	period := time.Second / time.Duration(fps)
	ticker := time.NewTicker(period)
	defer ticker.Stop()

	for range ticker.C {
		// Always poll platform events every tick for interactive
		// responsiveness. Even on clean frames the event queue
		// must be drained so close and input events are not lost.
		if err := driver.Poll(); err != nil {
			fmt.Fprintf(os.Stderr, "error: driver poll: %v\n", err)
			return 1
		}

		if rt.BeginFrame() {
			frameStart := time.Now()
			_ = screen.Render()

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
				_ = diagWriter.WriteFrame(diag)
			}
		} else if diagWriter != nil {
			cs := rt.Counters()
			diag := core.FrameDiagnostics{
				FrameIndex:    cs.TotalFrames + cs.IdleFrames - 1,
				Rendered:      false,
				SkippedReason: "clean",
			}
			_ = diagWriter.WriteFrame(diag)
		}
	}
	return 0
}
