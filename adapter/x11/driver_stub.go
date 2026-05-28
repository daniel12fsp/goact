package x11

import (
	"errors"
	"toolkit/core"
)

// ErrX11Unavailable is returned by all stub methods to indicate that the
// X11 platform driver is not available in this build.
var ErrX11Unavailable = errors.New("x11: platform driver not available")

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
func (d *Driver) Init(config core.WindowConfig) (core.Target, error) {
	d.cfg = config
	d.cfg.Normalize()
	return nil, ErrX11Unavailable
}

// Poll returns ErrX11Unavailable.
func (d *Driver) Poll() error {
	return ErrX11Unavailable
}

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

// Diagnostics returns zero-value metrics.
func (d *Driver) Diagnostics() core.Metrics {
	return core.Metrics{}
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
