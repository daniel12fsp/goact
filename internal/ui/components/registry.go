package components

import "sync"

type Registry struct {
	mu    sync.RWMutex
	byWin map[WindowID]Component
}

func NewRegistry() *Registry {
	return &Registry{byWin: make(map[WindowID]Component)}
}

func (r *Registry) Register(id WindowID, c Component) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byWin[id] = c
}

func (r *Registry) Lookup(id WindowID) (Component, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.byWin[id]
	return c, ok
}

func (r *Registry) Unregister(id WindowID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.byWin, id)
}

func (r *Registry) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.byWin)
}

func (r *Registry) Keys() []WindowID {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]WindowID, 0, len(r.byWin))
	for k := range r.byWin {
		out = append(out, k)
	}
	return out
}
