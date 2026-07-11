//go:build nox11

package x11

import (
	"toolkit/core"
)

// Driver is a stub implementation of core.Driver that returns
// ErrX11Unavailable for every operation. It exists so that code
// referencing the X11 driver compiles and can handle the unavailable
// case with explicit error checks.
type Driver struct {
	cfg core.WindowConfig
}

// NewDriver creates a new stub X11 driver.
// No display connection is attempted.
func NewDriver() *Driver {
	return &Driver{}
}

// Init records the window config and returns ErrX11Unavailable.
func (d *Driver) Init(config core.WindowConfig) error {
	d.cfg = config
	d.cfg.Normalize()
	return ErrX11Unavailable
}

// Poll returns ErrX11Unavailable.
func (d *Driver) Poll() ([]core.Event, error) {
	return nil, ErrX11Unavailable
}

// QueueEvent accepts automation/test events. The stub cannot dispatch them
// because Init/Poll fail without X11, so this is a no-op.
func (d *Driver) QueueEvent(_ core.Event) {}

// Present returns ErrX11Unavailable.
func (d *Driver) Present() error {
	return ErrX11Unavailable
}

// Size returns zero dimensions and ErrX11Unavailable is not applicable here
// as Size is a getter without error return.
func (d *Driver) Size() (width, height int) {
	if d.cfg.Width > 0 {
		return d.cfg.Width, d.cfg.Height
	}
	return 0, 0
}

// SetPlacement is a no-op. The stub never creates a window (Init always
// returns ErrX11Unavailable), so the requested placement is not applied.
// Defined for surface parity with the real x11 driver so framework code that
// calls SetPlacement on the concrete *Driver type compiles under nox11.
func (d *Driver) SetPlacement(_ core.WindowPlacement) {}

// Close returns ErrX11Unavailable.
func (d *Driver) Close() error {
	return ErrX11Unavailable
}

// SetCursor returns ErrX11Unavailable.
func (d *Driver) SetCursor(_ core.CursorShape) error {
	return ErrX11Unavailable
}

// Clipboard returns a stub clipboard that returns ErrX11Unavailable.
func (d *Driver) Clipboard() core.Clipboard {
	return stubClipboard{}
}

// CreateImage returns ErrX11Unavailable.
func (d *Driver) CreateImage(_ core.ImageData) (core.ImageRef, error) {
	return nil, ErrX11Unavailable
}

// Chan returns nil — stub driver has no async event source.
func (d *Driver) Chan() <-chan core.Event { return nil }

// Diagnostics returns zero-value metrics.
func (d *Driver) Diagnostics() core.Metrics {
	return core.Metrics{}
}

// DrawFrameBuffer implements core.FrameBufferDrawer.
func (d *Driver) DrawFrameBuffer(_ core.FrameBuffer) error {
	return ErrX11Unavailable
}

// stubClipboard implements core.Clipboard and returns
// ErrX11Unavailable for all operations.
type stubClipboard struct{}

func (stubClipboard) Read(_ string) (string, error) {
	return "", ErrX11Unavailable
}

func (stubClipboard) Write(_, _ string) error {
	return ErrX11Unavailable
}
