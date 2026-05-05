// Package display provides display backend creation with auto-detection.
package display

import (
	"errors"

	"toolkit/displayer/registry"
)

// BackendFactory creates a DisplayBackend.
type BackendFactory func() (DisplayBackend, error)

// RegisterBackend registers a backend factory for the given target name.
func RegisterBackend(name string, factory BackendFactory) {
	registry.RegisterBackend(name, factory)
}

// NewDisplayBackend creates a display backend for the given target (e.g., "x11", "png", "auto").
func NewDisplayBackend(target string) (DisplayBackend, error) {
	if target == DisplayAuto {
		detected, err := DetectDisplay()
		if err != nil {
			return nil, errors.New("auto detect failed: no display detected")
		}
		return NewDisplayBackend(detected)
	}

	return registry.NewDisplayBackend[DisplayBackend](target)
}
