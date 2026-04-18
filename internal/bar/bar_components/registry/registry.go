package registry

import (
	"sync"

	module "my_bar/internal/bar/bar_components"
)

type Constructor func() module.Module

var (
	mu           sync.RWMutex
	constructors = make(map[string]Constructor)
)

func Register(name string, ctor Constructor) {
	if name == "" || ctor == nil {
		panic("bar_components registry: invalid registration")
	}
	mu.Lock()
	defer mu.Unlock()
	if _, exists := constructors[name]; exists {
		panic("bar_components registry: duplicate registration: " + name)
	}
	constructors[name] = ctor
}

func New(name string) module.Module {
	mu.RLock()
	ctor := constructors[name]
	mu.RUnlock()
	if ctor == nil {
		return nil
	}
	return ctor()
}
