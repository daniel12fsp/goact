package headless

import (
	"errors"
	"toolkit/ferror"

	"toolkit/core"
)

// sentinel errors for capability and lifecycle failure modes.
var (
	// ErrUnsupported is returned when a requested optional capability is
	// not supported by the headless driver. Callers should check with
	// IsUnsupported before treating the error as a capability failure.
	ErrUnsupported = ferror.Sentinel("headless", "Capability", "unsupported")

	// ErrMissingDependency is returned when a required dependency is
	// missing and the driver cannot initialise safely.
	ErrMissingDependency = ferror.Sentinel("headless", "Capability", "missing_dependency")
)

// IsUnsupported reports whether err indicates an unsupported capability.
func IsUnsupported(err error) bool {
	return errors.Is(err, ErrUnsupported)
}

// Capabilities returns the set of capabilities this headless driver
// supports.
//
// The headless driver supports all software-rendered capabilities:
// pointer, keyboard, clipboard, touch, and high-DPI. It does NOT
// support hardware acceleration or accessibility tree queries.
// Missing required dependencies are reported before any side effects
// occur (see Init).
func (d *Driver) Capabilities() core.Capabilities {
	return core.Capabilities{
		HardwareAccelerated: false,
		HighDPI:             true,
		Touch:               true,
		Pointer:             true,
		Keyboard:            true,
		Clipboard:           true,
		Accessibility:       false,
	}
}

// unsupportedCapError wraps an ErrUnsupported with a descriptive message.
func unsupportedCapError(capName string) error {
	return ferror.Errorf("headless", "Check", capName, ErrUnsupported)
}
