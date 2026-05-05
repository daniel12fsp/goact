// Package display provides display backend creation with auto-detection.
package display

import (
	"errors"
	"fmt"
	"sync"
)

// BackendFactory creates a DisplayBackend.
type BackendFactory func() (DisplayBackend, error)

var (
	backendFactories   = map[string]BackendFactory{}
	backendFactoriesMu sync.RWMutex
)

// RegisterBackend registers a backend factory for the given target name.
func RegisterBackend(name string, factory BackendFactory) {
	backendFactoriesMu.Lock()
	defer backendFactoriesMu.Unlock()
	backendFactories[name] = factory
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

	backendFactoriesMu.RLock()
	factory, ok := backendFactories[target]
	backendFactoriesMu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("unknown display backend: %s (no factory registered)", target)
	}
	return factory()
}
