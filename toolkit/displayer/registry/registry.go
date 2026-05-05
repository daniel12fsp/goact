// Package registry provides a backend registry for display backends.
package registry

import (
	"fmt"
	"sync"
)

type factoryFn func() (any, error)

var (
	factories   = map[string]factoryFn{}
	factoriesMu sync.RWMutex
)

// RegisterBackend registers a backend factory for the given target name.
func RegisterBackend[T any](name string, factory func() (T, error)) {
	factoriesMu.Lock()
	defer factoriesMu.Unlock()
	factories[name] = func() (any, error) { return factory() }
}

// NewDisplayBackend creates a backend instance using the registered factory.
func NewDisplayBackend[T any](target string) (T, error) {
	var zero T

	factoriesMu.RLock()
	factory, ok := factories[target]
	factoriesMu.RUnlock()
	if !ok {
		return zero, fmt.Errorf("unknown display backend: %s (no factory registered)", target)
	}

	v, err := factory()
	if err != nil {
		return zero, err
	}

	backend, ok := v.(T)
	if !ok {
		return zero, fmt.Errorf("registered display backend %q has incompatible type", target)
	}

	return backend, nil
}
