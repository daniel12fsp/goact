package wm

// WindowManager abstracts a window manager for workspace control.
type WindowManager interface {
	Name() string
	GetWorkspaces() ([]Workspace, error)
	SwitchWorkspace(id string) error
	Subscribe() <-chan WMEvent
	Close() error
}
