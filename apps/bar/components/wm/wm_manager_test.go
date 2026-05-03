package wm

import (
	"io"
	"testing"
)

func TestWMEventStruct(t *testing.T) {
	event := WMEvent{
		Type: EventWorkspaceChange,
		Data: Workspace{ID: "1", Name: "main"},
	}

	if event.Type != EventWorkspaceChange {
		t.Errorf("expected workspace change type")
	}
}

func TestWorkspaceStruct(t *testing.T) {
	ws := Workspace{
		ID:      "1",
		Name:    "main",
		Visible: true,
		Focused: true,
		Urgent:  false,
	}

	if ws.ID != "1" {
		t.Errorf("expected id '1', got %s", ws.ID)
	}
	if ws.Name != "main" {
		t.Errorf("expected name 'main', got %s", ws.Name)
	}
	if !ws.Visible {
		t.Error("expected visible")
	}
	if ws.Urgent {
		t.Error("expected not urgent")
	}
	if !ws.Focused {
		t.Error("expected focused")
	}
}

func TestWindowManagerInterface(t *testing.T) {
	var _ WindowManager = (*GenericAdapter)(nil)
}

func TestWMEventTypes(t *testing.T) {
	tests := []struct {
		name string
		typ  WMEventType
	}{
		{"workspace_change", EventWorkspaceChange},
		{"window_focus", EventWindowFocus},
		{"window_move", EventWindowMove},
		{"mode_change", EventModeChange},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.typ == "" {
				t.Error("expected non-empty event type")
			}
		})
	}
}

func TestIsConnectionError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"broken pipe", &testError{"broken pipe"}, true},
		{"connection reset", &testError{"connection reset by peer"}, true},
		{"use of closed", &testError{"use of closed network connection"}, true},
		{"connection refused", &testError{"connection refused"}, true},
		{"eof", io.EOF, true},
		{"other error", &testError{"some error"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isConnectionError(tt.err)
			if got != tt.want {
				t.Errorf("isConnectionError() = %v, want %v", got, tt.want)
			}
		})
	}
}

type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}

func TestWorkspaceOutputField(t *testing.T) {
	ws := Workspace{
		ID:      "1",
		Name:    "main",
		Visible: true,
		Urgent:  false,
		Output:  "DP-4",
	}

	if ws.Output != "DP-4" {
		t.Errorf("expected Output 'DP-4', got '%s'", ws.Output)
	}
}

func TestWorkspaceOutputFieldEmpty(t *testing.T) {
	ws := Workspace{
		ID:      "1",
		Name:    "main",
		Visible: true,
	}

	if ws.Output != "" {
		t.Errorf("expected empty Output, got '%s'", ws.Output)
	}
}
