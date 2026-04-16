package wm

import (
	"testing"
)

func TestGenericAdapter_Name(t *testing.T) {
	adapter := NewGenericAdapter()
	if adapter.Name() != "generic" {
		t.Errorf("Expected generic, got %s", adapter.Name())
	}
}

func TestGenericAdapter_GetWorkspaces(t *testing.T) {
	adapter := NewGenericAdapter()
	workspaces, err := adapter.GetWorkspaces()

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if len(workspaces) != 0 {
		t.Errorf("Expected empty workspaces, got %d", len(workspaces))
	}
}

func TestGenericAdapter_SwitchWorkspace(t *testing.T) {
	adapter := NewGenericAdapter()
	err := adapter.SwitchWorkspace("1")

	if err != ErrNotSupported {
		t.Errorf("Expected ErrNotSupported, got %v", err)
	}
}

func TestGenericAdapter_Subscribe(t *testing.T) {
	adapter := NewGenericAdapter()
	events := adapter.Subscribe()

	_, ok := <-events
	if ok {
		t.Error("Expected closed channel")
	}
}

func TestGenericAdapter_Close(t *testing.T) {
	adapter := NewGenericAdapter()
	err := adapter.Close()

	if err != nil {
		t.Errorf("Unexpected error on close: %v", err)
	}
}
