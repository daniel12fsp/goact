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
	"toolkit/layout"
	renderhless "toolkit/renderer/headless"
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
		bar.Poll()

		node := bar.Render()
		viewport := flex.Rect{Width: float64(wPx), Height: float64(hPx)}
		positionedNodes, _ := layout.LayoutNode(node, viewport)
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

		// Save final snapshot PNG, overwriting any existing file.
		if err := renderhless.SavePNG(buf, "snapshot-bar.png"); err != nil {
			fmt.Fprintf(os.Stderr, "error: snapshot: %v\n", err)
			_ = driver.Close()
			os.Exit(1)
		}

		_ = driver.Close()
		os.Exit(0)
	}

	// 12. Run: poll services, present frames, clean up on exit.
	exitCode := run(bar, rt, driver, fps, cfg.DiagnosticsEnabled)
	_ = driver.Close()
	os.Exit(exitCode)
}

// run drives the bar lifecycle: poll services each tick, present output.
// When diagnosticsEnabled is true, JSON Lines diagnostics are written to stdout.
func run(bar *barapp.Bar, rt *core.Runtime, driver core.Driver, fps int, diagnosticsEnabled bool) int {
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
		if err := driver.Poll(); err != nil {
			fmt.Fprintf(os.Stderr, "error: driver poll: %v\n", err)
			return 1
		}

		if rt.BeginFrame() {
			frameStart := time.Now()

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
