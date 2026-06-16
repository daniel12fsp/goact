package input

import "sync"

var (
	registry   = map[string]*Binding{}
	registryMu sync.RWMutex
)

// GetOrCreateBinding returns an existing binding for the given instance key,
// or creates a new self-owned binding with the provided props.
func GetOrCreateBinding(key string, props Props) *Binding {
	registryMu.RLock()
	b, ok := registry[key]
	registryMu.RUnlock()
	if ok {
		return b
	}
	registryMu.Lock()
	defer registryMu.Unlock()
	// Double-check after acquiring write lock.
	if b, ok = registry[key]; ok {
		return b
	}
	b = NewBindingOwned(props)
	registry[key] = b
	return b
}
