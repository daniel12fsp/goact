package services

import (
	"errors"

	barapp "toolkit/apps/bar/app/services"
)

// errNoWMBackend is returned when no WM backend is registered. SysWM is
// constructed via NewSysWM, which always registers i3, so this only arises
// from direct misuse of a zero-value SysWM.
var errNoWMBackend = errors.New("no window manager backend available")

// wmBackend implements workspace management for a single window manager.
// SysWM is WM-agnostic: it selects the active backend and delegates to it.
// Concrete backends (e.g. i3) live in sibling files.
type wmBackend interface {
	// detect reports whether this WM is reachable on the host.
	detect() bool
	// workspaces returns the current workspace list.
	workspaces() ([]barapp.WorkspaceInfo, error)
	// switchTo focuses the workspace identified by id.
	switchTo(id string) error
}

// SysWM provides workspace management by delegating to the first detected WM
// backend. It is WM-agnostic; concrete support lives in backends.
//
// The shared command runner lets command-based backends be faked in tests by
// assigning SysWM.run after construction.
type SysWM struct {
	run      commandRunner
	backends []wmBackend
}

// NewSysWM creates a WM service with the registered backends.
func NewSysWM() *SysWM {
	s := &SysWM{run: runCommand}
	s.backends = []wmBackend{newI3Backend(&s.run)}
	return s
}

// Detect reports whether any registered backend's WM is reachable.
func (s *SysWM) Detect() bool {
	for _, b := range s.backends {
		if b.detect() {
			return true
		}
	}
	return false
}

// active returns the first detected backend, falling back to the first
// registered backend so a single-backend setup still functions when the WM
// binary is temporarily absent.
func (s *SysWM) active() wmBackend {
	for _, b := range s.backends {
		if b.detect() {
			return b
		}
	}
	if len(s.backends) == 0 {
		return nil
	}
	return s.backends[0]
}

// GetWorkspaces returns the current workspace list from the active backend.
func (s *SysWM) GetWorkspaces() ([]barapp.WorkspaceInfo, error) {
	b := s.active()
	if b == nil {
		return nil, errNoWMBackend
	}
	return b.workspaces()
}

// SwitchWorkspace switches to the workspace identified by id.
func (s *SysWM) SwitchWorkspace(id string) error {
	b := s.active()
	if b == nil {
		return errNoWMBackend
	}
	return b.switchTo(id)
}
