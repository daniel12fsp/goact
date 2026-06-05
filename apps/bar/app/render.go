package app

import (
	"context"
	"errors"
	"sync"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/ui"
)

// Bar is the signal-driven status bar application.
//
// It owns components that manage their own goroutines and signals.
// Render reads component Render trees and builds the flex layout.
type Bar struct {
	mu       sync.Mutex
	mounted  bool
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

// Mount starts child component poll loops.
func (b *Bar) Mount(ctx context.Context) error {
	b.mu.Lock()
	if b.mounted {
		b.mu.Unlock()
		return nil
	}
	b.mounted = true
	b.mu.Unlock()

	mounted := make([]ui.MountedComponent, 0, 3)
	for _, child := range []ui.MountedComponent{b.cpu, b.volume, b.datetime} {
		if child == nil {
			continue
		}
		if err := child.Mount(ctx); err != nil {
			var rollbackErr error
			for i := len(mounted) - 1; i >= 0; i-- {
				if childErr := mounted[i].Unmount(); childErr != nil {
					rollbackErr = errors.Join(rollbackErr, childErr)
				}
			}
			b.mu.Lock()
			b.mounted = false
			b.mu.Unlock()
			return errors.Join(err, rollbackErr)
		}
		mounted = append(mounted, child)
	}
	return nil
}

// Unmount stops child component poll loops.
func (b *Bar) Unmount() error {
	b.mu.Lock()
	if !b.mounted {
		b.mu.Unlock()
		return nil
	}
	b.mounted = false
	b.mu.Unlock()

	var err error
	for _, child := range []ui.MountedComponent{b.datetime, b.volume, b.cpu} {
		if child == nil {
			continue
		}
		if childErr := child.Unmount(); childErr != nil {
			err = childErr
		}
	}
	return err
}

// Close releases resources.
func (b *Bar) Close() error { return b.Unmount() }

// Render returns the current render tree for the given viewport.
func (b *Bar) Render(vp flex.Rect) *ui.Node {
	return ui.Row(
		ui.WithStyle(barStyle),
		ui.AlignItems(ui.AlignFlexStart),
		ui.Gap(8),
		b.cpu.Render(),
		b.volume.Render(),
		b.datetime.Render(),
	)
}

// CPU returns the CPU component for testing.
func (b *Bar) CPU() *CPU { return b.cpu }

// Volume returns the volume component for testing.
func (b *Bar) Volume() *Volume { return b.volume }

// DateTime returns the datetime component for testing.
func (b *Bar) DateTime() *DateTime { return b.datetime }
