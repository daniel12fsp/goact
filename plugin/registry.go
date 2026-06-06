// Package plugin defines typed plugin metadata and a dependency-resolving registry.
package plugin

import "toolkit/ferror"

// ID uniquely identifies a plugin.
type ID string

// Info describes a plugin's metadata and dependency requirements.
type Info struct {
	ID           ID
	Name         string
	Version      string
	Dependencies []ID
}

// Registry manages plugin metadata and dependency ordering.
type Registry struct {
	plugins map[ID]Info
	order   []Info // cached topological order
	dirty   bool
}

// NewRegistry creates an empty registry.
func NewRegistry() *Registry {
	return &Registry{
		plugins: make(map[ID]Info),
		dirty:   true,
	}
}

// Register adds a plugin info. Replaces any existing entry with the same ID.
func (r *Registry) Register(info Info) {
	r.plugins[info.ID] = info
	r.dirty = true
}

// Resolve returns plugins in dependency-safe order (dependencies before dependents).
// Returns an error if a dependency is missing or a cycle is detected.
func (r *Registry) Resolve() ([]Info, error) {
	if !r.dirty && r.order != nil {
		return r.order, nil
	}

	visited := make(map[ID]uint8) // 0=unvisited, 1=visiting, 2=done
	order := make([]Info, 0, len(r.plugins))

	var visit func(id ID) error
	visit = func(id ID) error {
		switch visited[id] {
		case 1:
			return ferror.ErrorfWith("plugin", "Register", nil, "circular id=%q", id)
		case 2:
			return nil
		}
		visited[id] = 1

		info, ok := r.plugins[id]
		if !ok {
			return ferror.ErrorfWith("plugin", "Register", nil, "missing_dep id=%q", id)
		}

		for _, depID := range info.Dependencies {
			if err := visit(depID); err != nil {
				return err
			}
		}

		visited[id] = 2
		order = append(order, info)
		return nil
	}

	for id := range r.plugins {
		if err := visit(id); err != nil {
			return nil, err
		}
	}

	r.order = order
	r.dirty = false
	return order, nil
}

// PluginCount returns the number of registered plugins.
func (r *Registry) PluginCount() int { return len(r.plugins) }
