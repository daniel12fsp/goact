package wm

// EventType identifies the type of a window manager event.
type EventType string

const (
	// EventWorkspaceChange is emitted when workspaces change.
	EventWorkspaceChange EventType = "workspace_change"
	// EventWindowFocus is emitted when window focus changes.
	EventWindowFocus EventType = "window_focus"
	// EventWindowMove is emitted when a window moves.
	EventWindowMove EventType = "window_move"
	// EventModeChange is emitted when the WM mode changes.
	EventModeChange EventType = "mode_change"
)

// Event represents a window manager event.
type Event struct {
	Type EventType
	Data interface{}
}

// Workspace represents a single workspace from the window manager.
type Workspace struct {
	ID      string
	Name    string
	Visible bool
	Focused bool
	Urgent  bool
	Output  string
}

