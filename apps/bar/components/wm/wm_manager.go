package wm

type WMEventType string

const (
	EventWorkspaceChange WMEventType = "workspace_change"
	EventWindowFocus     WMEventType = "window_focus"
	EventWindowMove      WMEventType = "window_move"
	EventModeChange      WMEventType = "mode_change"
)

type WMEvent struct {
	Type WMEventType
	Data interface{}
}

type Workspace struct {
	ID      string
	Name    string
	Visible bool
	Focused bool
	Urgent  bool
	Output  string
}

type WindowManager interface {
	Name() string
	GetWorkspaces() ([]Workspace, error)
	SwitchWorkspace(id string) error
	Subscribe() <-chan WMEvent
	Close() error
}
