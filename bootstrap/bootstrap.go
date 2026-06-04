// Package bootstrap provides the shared command entry-point wiring
// that selects a platform driver and resolves launch dimensions.
package bootstrap

import (
	"fmt"

	headless "toolkit/adapter/headless"
	x11driver "toolkit/adapter/x11"
	"toolkit/core"
)

// Bootstrap parses CLI arguments, resolves default sizes, selects and
// initialises the platform driver. Returns the driver, resolved pixel
// dimensions, the validated launch config, and any error.
func Bootstrap(overrides core.CLIOverrides, defaultW, defaultH string) (core.Driver, int, int, core.LaunchConfig, error) {
	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr(defaultW, core.AxisWidth),
		Height: core.ParseSizeExpr(defaultH, core.AxisHeight),
	}
	cfg = cfg.ApplyCLIOverrides(overrides)

	if err := cfg.Validate(); err != nil {
		return nil, 0, 0, cfg, fmt.Errorf("bootstrap: %w", err)
	}
	if err := cfg.ValidateSnapshot(); err != nil {
		return nil, 0, 0, cfg, fmt.Errorf("bootstrap: %w", err)
	}

	baseW, baseH := 1920, 1080
	wPx, hPx, err := cfg.ResolveLaunchSizes(baseW, baseH)
	if err != nil {
		return nil, 0, 0, cfg, fmt.Errorf("bootstrap: %w", err)
	}

	var driver core.Driver
	switch cfg.Mode {
	case core.ModeHeadless:
		driver = headless.NewDriver(wPx, hPx)
	default:
		driver = x11driver.NewDriver()
	}

	wc := core.WindowConfig{Width: wPx, Height: hPx}
	if _, err := driver.Init(wc); err != nil {
		return nil, 0, 0, cfg, fmt.Errorf("bootstrap: driver init: %w", err)
	}

	return driver, wPx, hPx, cfg, nil
}
