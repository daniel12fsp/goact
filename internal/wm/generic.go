package wm

import (
	"errors"
	"sync"
)

var ErrNotSupported = errors.New("workspace monitoring not supported for this window manager")

type GenericWaylandAdapter struct {
	events chan WMEvent
	mu     sync.Mutex
}

func NewGenericWaylandAdapter() *GenericWaylandAdapter {
	return &GenericWaylandAdapter{
		events: make(chan WMEvent),
	}
}

func (g *GenericWaylandAdapter) Name() string {
	return "generic"
}

func (g *GenericWaylandAdapter) GetWorkspaces() ([]Workspace, error) {
	return []Workspace{}, nil
}

func (g *GenericWaylandAdapter) SwitchWorkspace(id string) error {
	return ErrNotSupported
}

func (g *GenericWaylandAdapter) Subscribe() <-chan WMEvent {
	close(g.events)
	return g.events
}

func (g *GenericWaylandAdapter) Close() error {
	return nil
}
