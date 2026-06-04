package app

import (
	"context"
	"time"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/ui"
)

// Bar is the signal-driven status bar application.
//
// It owns service goroutines that poll CPU, volume, and clock sources,
// pushing results into signals. Render reads signal values and builds
// the flex layout tree.
type Bar struct {
	cpuSvc CPUService
	volSvc VolumeService
	clkSvc ClockService

	// Signals — updated by goroutines, read by Render.
	cpuUsage  *signal.Signal[float64]
	cpuErr    *signal.Signal[bool]
	volLevel  *signal.Signal[float64]
	volMuted  *signal.Signal[bool]
	volErr    *signal.Signal[bool]
	clockTime *signal.Signal[string]

	// Segments
	cpu      *CPUSegment
	volume   *VolumeSegment
	datetime *DatetimeSegment

	// Goroutine lifecycle
	ctx    context.Context
	cancel context.CancelFunc
}

// NewBar creates a Bar with the given service implementations.
// Goroutines are NOT started until Start() is called.
func NewBar(cpuSvc CPUService, volSvc VolumeService, clkSvc ClockService) *Bar {
	b := &Bar{
		cpuSvc:    cpuSvc,
		volSvc:    volSvc,
		clkSvc:    clkSvc,
		cpuUsage:  signal.New("cpu.usage", 0.0),
		cpuErr:    signal.New("cpu.err", false),
		volLevel:  signal.New("vol.level", 0.0),
		volMuted:  signal.New("vol.muted", false),
		volErr:    signal.New("vol.err", false),
		clockTime: signal.New("clock.time", ""),
	}
	b.cpu = NewCPUSegment(b.cpuUsage, b.cpuErr)
	b.volume = NewVolumeSegment(b.volLevel, b.volMuted, b.volErr)
	b.datetime = NewDatetimeSegment(b.clockTime)
	return b
}

// Start begins background goroutines that poll services and push to signals.
func (b *Bar) Start() error {
	b.ctx, b.cancel = context.WithCancel(context.Background())

	go b.pollCPU(DefaultCPUPollInterval)
	go b.pollVolume(DefaultVolumePollInterval)
	go b.pollClock(DefaultClockTickInterval)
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

// pollCPU periodically reads CPU usage and pushes to signals.
func (b *Bar) pollCPU(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-b.ctx.Done():
			return
		case <-ticker.C:
			usage, err := b.cpuSvc.CPU()
			b.cpuUsage.Set(usage)
			b.cpuErr.Set(err != nil)
		}
	}
}

// pollVolume periodically reads volume state and pushes to signals.
func (b *Bar) pollVolume(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-b.ctx.Done():
			return
		case <-ticker.C:
			level, muted, err := b.volSvc.Volume()
			b.volLevel.Set(level)
			b.volMuted.Set(muted)
			b.volErr.Set(err != nil)
		}
	}
}

// pollClock periodically reads the clock and pushes to the time signal.
func (b *Bar) pollClock(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-b.ctx.Done():
			return
		case <-ticker.C:
			b.clockTime.Set(b.clkSvc.Now())
		}
	}
}

// CPUSegment returns the CPU segment for testing.
func (b *Bar) CPUSegment() *CPUSegment { return b.cpu }

// VolumeSegment returns the volume segment for testing.
func (b *Bar) VolumeSegment() *VolumeSegment { return b.volume }

// DatetimeSegment returns the datetime segment for testing.
func (b *Bar) DatetimeSegment() *DatetimeSegment { return b.datetime }

// CPUSignal returns the CPU usage signal for test setup.
func (b *Bar) CPUSignal() *signal.Signal[float64] { return b.cpuUsage }

// CPUErrSignal returns the CPU error signal for test setup.
func (b *Bar) CPUErrSignal() *signal.Signal[bool] { return b.cpuErr }

// VolLevelSignal returns the volume level signal for test setup.
func (b *Bar) VolLevelSignal() *signal.Signal[float64] { return b.volLevel }

// VolMutedSignal returns the volume muted signal for test setup.
func (b *Bar) VolMutedSignal() *signal.Signal[bool] { return b.volMuted }

// VolErrSignal returns the volume error signal for test setup.
func (b *Bar) VolErrSignal() *signal.Signal[bool] { return b.volErr }

// ClockTimeSignal returns the clock time signal for test setup.
func (b *Bar) ClockTimeSignal() *signal.Signal[string] { return b.clockTime }
