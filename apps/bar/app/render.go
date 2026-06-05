package app

import (
	"context"

	"toolkit/core"
	"toolkit/flex"
	toolkitimage "toolkit/image"
	"toolkit/render"
	"toolkit/ui"
)

// Bar is the signal-driven status bar application.
//
// It owns segment components that manage their own goroutines and signals.
// Render reads segment Render trees and builds the flex layout.
type Bar struct {
	cpu      *CPUSegment
	volume   *VolumeSegment
	datetime *DatetimeSegment

	ctx    context.Context
	cancel context.CancelFunc
}

// NewBar creates a Bar with the given service implementations.
// Image loading uses the provided PixelProvider. Goroutines are NOT started
// until Start() is called.
func NewBar(cpuSvc CPUService, volSvc VolumeService, clkSvc ClockService, imgProvider toolkitimage.PixelProvider) *Bar {
	return &Bar{
		cpu:      NewCPUSegment(cpuSvc, imgProvider, DefaultCPUPollInterval),
		volume:   NewVolumeSegment(volSvc, imgProvider, DefaultVolumePollInterval),
		datetime: NewDatetimeSegment(clkSvc, DefaultClockTickInterval),
	}
}

// Start begins background goroutines in each segment.
func (b *Bar) Start() error {
	b.ctx, b.cancel = context.WithCancel(context.Background())

	b.cpu.Start(b.ctx)
	b.volume.Start(b.ctx)
	b.datetime.Start(b.ctx)
	return nil
}

// Close stops background goroutines.
func (b *Bar) Close() error {
	if b.cancel != nil {
		b.cancel()
	}
	return nil
}

// DefaultSize returns "100%" x "32px".
func (b *Bar) DefaultSize() (string, string) { return "100%", "32px" }

// NodeIdentity returns the instance key for event routing.
func (b *Bar) NodeIdentity() string { return "bar" }

// HandleEvent handles platform events (no-op for bar).
func (b *Bar) HandleEvent(evt core.Event) {}

// Render returns the current render tree for the given viewport.
func (b *Bar) Render(vp flex.Rect) *render.RenderTree {
	tree := ui.Convert(b.buildTree())
	addVolumeActions(&tree.Root)
	return &tree
}

func (b *Bar) buildTree() *ui.Node {
	return ui.Row(
		ui.JustifyContent(ui.JustifySpaceBetween),
		ui.Row(
			b.cpu.Render(),
			b.volume.Render(),
			b.datetime.Render(),
		),
	)
}

// addVolumeActions sets action IDs on the volume segment container node
// after ui.Convert has produced the render tree.
func addVolumeActions(root *render.RenderNode) {
	if len(root.Children) == 0 {
		return
	}
	innerRow := &root.Children[0]
	if len(innerRow.Children) < 2 {
		return
	}
	volView := &innerRow.Children[1]
	volView.Actions = map[string]render.ActionID{
		"click":       "volume:toggle",
		"scroll-up":   "volume:scroll+5",
		"scroll-down": "volume:scroll-5",
	}
}

// CPUSegment returns the CPU segment for testing.
func (b *Bar) CPUSegment() *CPUSegment { return b.cpu }

// VolumeSegment returns the volume segment for testing.
func (b *Bar) VolumeSegment() *VolumeSegment { return b.volume }

// DatetimeSegment returns the datetime segment for testing.
func (b *Bar) DatetimeSegment() *DatetimeSegment { return b.datetime }
