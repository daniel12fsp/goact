package wm

import (
	"errors"
)

// ErrNotSupported is returned when a window manager doesn't support an operation.
var ErrNotSupported = errors.New("workspace monitoring not supported for this window manager")

// NewGenericAdapter creates a new GenericAdapter with an empty event channel.
func NewGenericAdapter() *GenericAdapter {
	return &GenericAdapter{
		events: make(chan Event),
	}
}

// GenericAdapter is a no-op window manager adapter.
type GenericAdapter struct {
	events chan Event
}

// Name returns the window manager name.
func (g *GenericAdapter) Name() string {
	return "generic"
}

// GetWorkspaces returns an empty workspace list.
func (g *GenericAdapter) GetWorkspaces() ([]Workspace, error) {
	return []Workspace{}, nil
}

// SwitchWorkspace always returns ErrNotSupported.
func (g *GenericAdapter) SwitchWorkspace(id string) error {
	return ErrNotSupported
}

// Subscribe closes and returns the event channel.
func (g *GenericAdapter) Subscribe() <-chan Event {
	close(g.events)
	return g.events
}

// Close is a no-op.
func (g *GenericAdapter) Close() error {
	return nil
}
