// Package bar re-exports application types from the app subpackage.
// This file provides the Bar type and constructor.
package bar

import (
	"toolkit/apps/bar/app"
	"toolkit/component"
	"toolkit/core"

	hbar "toolkit/headless/bar"
)

// Bar is the main bar application.
type Bar = app.Bar

// NewBar creates a Bar backed by the given services and runtime.
func NewBar(cpuSvc hbar.CPUService, volSvc hbar.VolumeService, clkSvc hbar.ClockService, rt *core.Runtime) *Bar {
	return app.NewBar(cpuSvc, volSvc, clkSvc, rt)
}

// Ensure Bar implements core.Target.
var _ core.Target = (*Bar)(nil)

// ComponentBase is re-exported for compatibility.
type ComponentBase = component.ComponentBase
