// Package wm provides window manager integration for workspace switching and
// monitoring.
package wm

//go:generate mockgen -destination=mock_window_manager_test.go -source=interfaces.go -package=wm

// WindowManager abstracts a window manager for workspace control.
type WindowManager interface {
	Name() string
	GetWorkspaces() ([]Workspace, error)
	SwitchWorkspace(id string) error
	Subscribe() <-chan Event
	Close() error
}
