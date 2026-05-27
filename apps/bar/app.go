package bar

import (
	"toolkit/component"
	"toolkit/core"

	hbar "toolkit/headless/bar"
)

// Bar is the main bar application that composes CPU, Volume, and Datetime
// segments into a flex tree. The outer row uses JustifySpaceBetween for
// full-width distribution; the inner row contains CPU -> Volume -> Datetime.
type Bar struct {
	component.ComponentBase
	cpu      *CPUSegment
	volume   *VolumeSegment
	datetime *DatetimeSegment
	runtime  *core.Runtime
}

// NewBar creates a Bar backed by the given services and runtime.
func NewBar(cpuSvc hbar.CPUService, volSvc hbar.VolumeService, clkSvc hbar.ClockService, rt *core.Runtime) *Bar {
	b := &Bar{
		ComponentBase: component.NewComponentBase(),
		cpu:           NewCPUSegment(cpuSvc),
		volume:        NewVolumeSegment(volSvc),
		datetime:      NewDatetimeSegment(clkSvc),
		runtime:       rt,
	}
	return b
}

// Poll fetches fresh data from all three segment services and marks the
// runtime dirty so a redraw is scheduled.
func (b *Bar) Poll() {
	b.cpu.Poll()
	b.volume.Poll()
	b.datetime.Poll()
	b.runtime.MarkDirty()
}

// OnEvent delegates events to all segment children.
func (b *Bar) OnEvent(evt core.Event) {
	// Segments don't have OnEvent methods; the runtime drives poll cycles.
	// Event delegation is a no-op since segments are passive poll targets.
}

// HandleEvent implements core.Target for event dispatch.
func (b *Bar) HandleEvent(evt core.Event) {
	b.OnEvent(evt)
}

// Runtime returns the attached runtime for testing.
func (b *Bar) Runtime() *core.Runtime { return b.runtime }

// CPUSegment returns the CPU segment (for testing).
func (b *Bar) CPUSegment() *CPUSegment { return b.cpu }

// VolumeSegment returns the Volume segment (for testing).
func (b *Bar) VolumeSegment() *VolumeSegment { return b.volume }

// DatetimeSegment returns the Datetime segment (for testing).
func (b *Bar) DatetimeSegment() *DatetimeSegment { return b.datetime }
