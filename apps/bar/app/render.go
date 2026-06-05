package app

import (
	"toolkit/core"
	"toolkit/flex"
	"toolkit/ui"
)

// Bar is the signal-driven status bar application.
//
// It owns components that manage their own goroutines and signals.
// Render reads component Render trees and builds the flex layout.
type Bar struct {
	cpu      *CPU
	volume   *Volume
	datetime *DateTime
}

// NewBar creates a Bar with the given service implementations.
func NewBar(cpuSvc CPUService, volSvc VolumeService, clkSvc ClockService) *Bar {
	return &Bar{
		cpu:      NewCPU(cpuSvc, DefaultCPUPollInterval),
		volume:   NewVolume(volSvc, DefaultVolumePollInterval),
		datetime: NewDateTime(clkSvc, DefaultClockTickInterval),
	}
}

// DefaultSize returns "100%" x "32px".
func (b *Bar) DefaultSize() (string, string) { return "100%", "32px" }

// NodeIdentity returns the instance key for event routing.
func (b *Bar) NodeIdentity() string { return "bar" }

// HandleEvent handles platform events (no-op for bar).
func (b *Bar) HandleEvent(evt core.Event) {}

// Close releases resources.
func (b *Bar) Close() error { return nil }

// Render returns the current render tree for the given viewport.
func (b *Bar) Render(vp flex.Rect) *ui.Node {
	return ui.Row(
		ui.JustifyContent(ui.JustifySpaceBetween),
		ui.Row(
			b.cpu.Render(),
			b.volume.Render(),
			b.datetime.Render(),
		),
	)
}

// CPU returns the CPU component for testing.
func (b *Bar) CPU() *CPU { return b.cpu }

// Volume returns the volume component for testing.
func (b *Bar) Volume() *Volume { return b.volume }

// DateTime returns the datetime component for testing.
func (b *Bar) DateTime() *DateTime { return b.datetime }
