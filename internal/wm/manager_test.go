package wm

import (
	"testing"
)

func TestWorkspace(t *testing.T) {
	ws := Workspace{
		ID:      "1",
		Name:    "Workspace 1",
		Visible: true,
		Urgent:  false,
	}

	if ws.ID != "1" {
		t.Errorf("Expected ID '1', got %s", ws.ID)
	}

	if ws.Name != "Workspace 1" {
		t.Errorf("Expected Name 'Workspace 1', got %s", ws.Name)
	}

	if !ws.Visible {
		t.Error("Expected Visible to be true")
	}

	if ws.Urgent {
		t.Error("Expected Urgent to be false")
	}
}

func TestWMEvent(t *testing.T) {
	event := WMEvent{
		Type: EventWorkspaceChange,
		Data: Workspace{Name: "test"},
	}

	if event.Type != EventWorkspaceChange {
		t.Errorf("Expected EventWorkspaceChange, got %s", event.Type)
	}

	if event.Data == nil {
		t.Error("Expected Data to be non-nil")
	}
}

func TestWMEventType_Constants(t *testing.T) {
	tests := []struct {
		name      string
		eventType WMEventType
		expected  string
	}{
		{"workspace_change", EventWorkspaceChange, "workspace_change"},
		{"window_focus", EventWindowFocus, "window_focus"},
		{"window_move", EventWindowMove, "window_move"},
		{"mode_change", EventModeChange, "mode_change"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.eventType) != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, tt.eventType)
			}
		})
	}
}
