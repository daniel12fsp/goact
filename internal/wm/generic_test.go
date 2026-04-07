package wm

import (
	"testing"
)

func TestGenericWaylandAdapter_Name(t *testing.T) {
	adapter := NewGenericWaylandAdapter()
	if adapter.Name() != "generic" {
		t.Errorf("Expected generic, got %s", adapter.Name())
	}
}

func TestGenericWaylandAdapter_GetWorkspaces(t *testing.T) {
	adapter := NewGenericWaylandAdapter()
	workspaces, err := adapter.GetWorkspaces()

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if len(workspaces) != 0 {
		t.Errorf("Expected empty workspaces, got %d", len(workspaces))
	}
}

func TestGenericWaylandAdapter_SwitchWorkspace(t *testing.T) {
	adapter := NewGenericWaylandAdapter()
	err := adapter.SwitchWorkspace("1")

	if err != ErrNotSupported {
		t.Errorf("Expected ErrNotSupported, got %v", err)
	}
}

func TestGenericWaylandAdapter_Subscribe(t *testing.T) {
	adapter := NewGenericWaylandAdapter()
	events := adapter.Subscribe()

	_, ok := <-events
	if ok {
		t.Error("Expected closed channel")
	}
}

func TestGenericWaylandAdapter_Close(t *testing.T) {
	adapter := NewGenericWaylandAdapter()
	err := adapter.Close()

	if err != nil {
		t.Errorf("Unexpected error on close: %v", err)
	}
}
