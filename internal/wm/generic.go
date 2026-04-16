package wm

import (
	"errors"
	"sync"
)

var ErrNotSupported = errors.New("workspace monitoring not supported for this window manager")

func NewGenericAdapter() *GenericAdapter {
	return &GenericAdapter{
		events: make(chan WMEvent),
	}
}

type GenericAdapter struct {
	events chan WMEvent
	mu     sync.Mutex
}

func (g *GenericAdapter) Name() string {
	return "generic"
}

func (g *GenericAdapter) GetWorkspaces() ([]Workspace, error) {
	return []Workspace{}, nil
}

func (g *GenericAdapter) SwitchWorkspace(id string) error {
	return ErrNotSupported
}

func (g *GenericAdapter) Subscribe() <-chan WMEvent {
	close(g.events)
	return g.events
}

func (g *GenericAdapter) Close() error {
	return nil
}
