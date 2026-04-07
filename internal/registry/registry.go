package registry

import (
	"sync"

	"my_bar/internal/module"
)

var (
	registryMu sync.RWMutex
	registry   = make(map[string]func() module.Module)
)

func Register(name string, factory func() module.Module) {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry[name] = factory
}

func Get(name string) (module.Module, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	factory, exists := registry[name]
	if !exists {
		return nil, false
	}
	return factory(), true
}

func List() []string {
	registryMu.RLock()
	defer registryMu.RUnlock()
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	return names
}
