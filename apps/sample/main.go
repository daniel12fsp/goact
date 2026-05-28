package main

import (
	"fmt"
	"os"
	"time"

	"toolkit/adapter/headless"
	"toolkit/adapter/x11"
	sampleapp "toolkit/apps/sample/app"
	"toolkit/core"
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

	// 5. Select target FPS.
	fps := cfg.TargetFPS
	if fps <= 0 {
		fps = 60
	}

	// 6. Create system clock and runtime.
	clk := &sysClock{}
	rt := core.NewRuntime(clk, float64(fps))

	// 7. Create sample screen (no external services required).
	screen := sampleapp.NewSampleScreen()

	// 8. Resolve size expressions before driver init.
	baseW, baseH := 1920, 1080
	wPx, hPx, err := cfg.ResolveLaunchSizes(baseW, baseH)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// 9. Select and initialise platform driver.
	var driver core.Driver
	switch cfg.Mode {
	case core.ModeHeadless:
		driver = headless.NewDriver(wPx, hPx)
	default:
		driver = x11.NewDriver()
	}

	wc := core.WindowConfig{Width: wPx, Height: hPx, Title: "Sample"}
	if _, err := driver.Init(wc); err != nil {
		fmt.Fprintf(os.Stderr, "error: driver init: %v\n", err)
		os.Exit(1)
	}

	// 10. Run: render the screen, present frames, clean up on exit.
	exitCode := run(screen, rt, driver, fps)
	_ = driver.Close()
	os.Exit(exitCode)
}

// run drives the sample app lifecycle: mark dirty, present each frame.
func run(screen *sampleapp.SampleScreen, rt *core.Runtime, driver core.Driver, fps int) int {
	// Mark dirty at the start so the first frame renders.
	rt.MarkDirty()

	period := time.Second / time.Duration(fps)
	ticker := time.NewTicker(period)
	defer ticker.Stop()

	for range ticker.C {
		if rt.BeginFrame() {
			_ = screen.Render()

			if err := driver.Poll(); err != nil {
				fmt.Fprintf(os.Stderr, "error: driver poll: %v\n", err)
				return 1
			}
			if err := driver.Present(); err != nil {
				fmt.Fprintf(os.Stderr, "error: driver present: %v\n", err)
				return 1
			}
			rt.EndFrame()
		}
	}
	return 0
}
