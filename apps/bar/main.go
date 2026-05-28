package main

import (
	"fmt"
	"os"
	"time"

	"toolkit/adapter/headless"
	"toolkit/adapter/x11"
	barapp "toolkit/apps/bar/app"
	"toolkit/core"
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

	// 5. Select target FPS.
	fps := cfg.TargetFPS
	if fps <= 0 {
		fps = 60
	}

	// 6. Create system clock and service implementations.
	clk := &sysClock{}
	cpuSvc := &sysCPUService{}
	volSvc := &sysVolumeService{}
	clkSvc := &sysClockService{clock: clk, layout: time.Kitchen}

	// 7. Create runtime and bar app.
	rt := core.NewRuntime(clk, float64(fps))
	bar := barapp.NewBar(cpuSvc, volSvc, clkSvc, rt)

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

	wc := core.WindowConfig{Width: wPx, Height: hPx, Title: "Bar"}
	if _, err := driver.Init(wc); err != nil {
		fmt.Fprintf(os.Stderr, "error: driver init: %v\n", err)
		os.Exit(1)
	}

	// 10. Run: poll services, present frames, clean up on exit.
	exitCode := run(bar, rt, driver, fps)
	_ = driver.Close()
	os.Exit(exitCode)
}

// run drives the bar lifecycle: poll services each tick, present output.
func run(bar *barapp.Bar, rt *core.Runtime, driver core.Driver, fps int) int {
	period := time.Second / time.Duration(fps)
	ticker := time.NewTicker(period)
	defer ticker.Stop()

	for range ticker.C {
		bar.Poll()

		if rt.BeginFrame() {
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
