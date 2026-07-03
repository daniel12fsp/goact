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
// Zero-valued fields in the descriptor are inherited from the parent
// chain (walked recursively up to 32 levels to prevent cycles).
func (r *Registry) Resolve(id ID) (ResolvedStyle, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.resolveLocked(id, 32)
}

// resolveLocked walks the parent chain filling zero-valued fields.
// depth limits recursion to prevent infinite loops on cycles.
func (r *Registry) resolveLocked(id ID, depth int) (ResolvedStyle, bool) {
	if depth <= 0 {
		return ResolvedStyle{}, false
	}
	d, ok := r.styles[id]
	if !ok {
		return ResolvedStyle{}, false
	}
	// Start with a copy of the base descriptor.
	resolved := d

	// If parent is set, resolve it and merge zero-valued fields.
	if d.Parent != "" {
		parentRS, parentOK := r.resolveLocked(d.Parent, depth-1)
		if parentOK {
			parent := parentRS.Descriptor
			if resolved.Background == (Color{}) {
				resolved.Background = parent.Background
			}
			if resolved.Foreground == (Color{}) {
				resolved.Foreground = parent.Foreground
			}
			if resolved.Opacity == 0 {
				resolved.Opacity = parent.Opacity
			}
			if resolved.Width == 0 {
				resolved.Width = parent.Width
			}
			if resolved.Height == 0 {
				resolved.Height = parent.Height
			}
			if resolved.Padding == [4]float64{} {
				resolved.Padding = parent.Padding
			}
			if resolved.Margin == [4]float64{} {
				resolved.Margin = parent.Margin
			}
			if resolved.Border.IsZero() {
				resolved.Border = parent.Border
			}
			if resolved.Radius == 0 {
				resolved.Radius = parent.Radius
			}
			if resolved.Gradient.IsZero() {
				resolved.Gradient = parent.Gradient
			}
			if resolved.Shadow.IsZero() {
				resolved.Shadow = parent.Shadow
			}
			inheritTextFields(&resolved, parent)
		}
	}

	return ResolvedStyle{Descriptor: resolved}, true
}

func inheritTextFields(resolved *Descriptor, parent Descriptor) {
	if resolved.FontFamily == "" {
		resolved.FontFamily = parent.FontFamily
	}
	if resolved.FontSize == 0 {
		resolved.FontSize = parent.FontSize
	}
	if resolved.FontWeight == 0 {
		resolved.FontWeight = parent.FontWeight
	}
	if resolved.FontStyle == 0 {
		resolved.FontStyle = parent.FontStyle
	}
	if resolved.TextWrap == 0 {
		resolved.TextWrap = parent.TextWrap
	}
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
