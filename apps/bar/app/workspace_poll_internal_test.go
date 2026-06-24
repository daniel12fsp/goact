package app

import (
	"errors"
	"testing"

	"toolkit/apps/bar/app/services"
)

type workspacePollService struct {
	detected   bool
	workspaces []services.WorkspaceInfo
	err        error
}

func (s *workspacePollService) Detect() bool { return s.detected }

func (s *workspacePollService) GetWorkspaces() ([]services.WorkspaceInfo, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.workspaces, nil
}

func (s *workspacePollService) SwitchWorkspace(id string) error { return nil }

func TestPollWorkspaceSkipsDirtyWhenUnchanged(t *testing.T) {
	svc := &workspacePollService{
		detected: true,
		workspaces: []services.WorkspaceInfo{{
			ID:      "1",
			Name:    "1",
			Focused: true,
			Output:  "eDP-1",
		}},
	}
	bar := &App{Workspace: NewWorkspace(svc), wmSvc: svc}

	bar.pollWorkspace()
	if got := bar.Workspace.Dirty.Get(); got != 1 {
		t.Fatalf("initial dirty = %d, want 1", got)
	}

	bar.pollWorkspace()
	if got := bar.Workspace.Dirty.Get(); got != 1 {
		t.Fatalf("unchanged dirty = %d, want 1", got)
	}
}

func TestPollWorkspaceMarksDirtyWhenChanged(t *testing.T) {
	svc := &workspacePollService{
		detected: true,
		workspaces: []services.WorkspaceInfo{{
			ID:     "1",
			Name:   "1",
			Output: "eDP-1",
		}},
	}
	bar := &App{Workspace: NewWorkspace(svc), wmSvc: svc}

	bar.pollWorkspace()
	svc.workspaces = []services.WorkspaceInfo{{
		ID:      "1",
		Name:    "1",
		Focused: true,
		Output:  "eDP-1",
	}}
	bar.pollWorkspace()
	if got := bar.Workspace.Dirty.Get(); got != 2 {
		t.Fatalf("changed dirty = %d, want 2", got)
	}
}

func TestPollWorkspaceErrorDoesNotReplaceCachedWorkspaces(t *testing.T) {
	svc := &workspacePollService{
		detected:   true,
		workspaces: []services.WorkspaceInfo{{ID: "1", Name: "1"}},
	}
	bar := &App{Workspace: NewWorkspace(svc), wmSvc: svc}

	bar.pollWorkspace()
	svc.err = errors.New("boom")
	svc.workspaces = []services.WorkspaceInfo{{ID: "2", Name: "2"}}
	bar.pollWorkspace()

	if got := bar.Workspace.Dirty.Get(); got != 1 {
		t.Fatalf("dirty after error = %d, want 1", got)
	}
	if len(bar.Workspace.workspaces) != 1 || bar.Workspace.workspaces[0].ID != "1" {
		t.Fatalf("cached workspaces = %+v, want original workspace", bar.Workspace.workspaces)
	}
	if !bar.Workspace.Err.Get() {
		t.Fatal("Err = false, want true")
	}
}
