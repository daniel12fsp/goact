package styles

import "sync"

// Registry provides deterministic style ID registration and resolution.
// It is safe for concurrent use.
type Registry struct {
	mu     sync.Mutex
	styles map[ID]Descriptor
}

// NewRegistry creates an empty style registry.
func NewRegistry() *Registry {
	return &Registry{
		styles: make(map[ID]Descriptor),
	}
}

// Register registers a style descriptor under the given ID and returns the ID.
// If the ID already exists it is overwritten.
func (r *Registry) Register(id ID, opts ...Option) ID {
	return r.RegisterDescriptor(id, New(opts...))
}

// RegisterDescriptor registers an already-built descriptor under the given ID.
// If the ID already exists it is overwritten.
func (r *Registry) RegisterDescriptor(id ID, d Descriptor) ID {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.styles[id] = d
	return id
}

// Resolve returns the resolved style for the given ID.
// The bool is false when the ID is not registered.
func (r *Registry) Resolve(id ID) (ResolvedStyle, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	d, ok := r.styles[id]
	if !ok {
		return ResolvedStyle{}, false
	}
	return ResolvedStyle{Descriptor: d}, true
}

// MustResolve resolves the ID, panicking if not found.
func (r *Registry) MustResolve(id ID) ResolvedStyle {
	rs, ok := r.Resolve(id)
	if !ok {
		panic("styles: unknown style ID: " + string(id))
	}
	return rs
}

var defaultRegistry = NewRegistry()

// DefaultRegistry returns the process-wide registry used by DSL-created nodes.
func DefaultRegistry() *Registry { return defaultRegistry }
