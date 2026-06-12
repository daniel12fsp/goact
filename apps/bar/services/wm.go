package services

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"

	barapp "toolkit/apps/bar/app/services"
)

// SysWM provides i3 workspace management via i3-msg.
type SysWM struct {
	run commandRunner
}

// NewSysWM creates a WM service using i3-msg.
func NewSysWM() *SysWM {
	return &SysWM{run: runCommand}
}

// Detect returns true when i3-msg is found on PATH.
func (s *SysWM) Detect() bool {
	_, err := exec.LookPath("i3-msg")
	return err == nil
}

type i3Workspace struct {
	ID      int    `json:"id"`
	Num     int    `json:"num"`
	Name    string `json:"name"`
	Visible bool   `json:"visible"`
	Focused bool   `json:"focused"`
	Urgent  bool   `json:"urgent"`
	Output  string `json:"output"`
}

// GetWorkspaces returns the current i3 workspace list.
func (s *SysWM) GetWorkspaces() ([]barapp.WorkspaceInfo, error) {
	out, err := s.run("i3-msg", "-t", "get_workspaces")
	if err != nil {
		return nil, fmt.Errorf("i3 get_workspaces: %w", err)
	}
	var raw []i3Workspace
	if err := json.Unmarshal(out, &raw); err != nil {
		return nil, fmt.Errorf("i3 get_workspaces parse: %w", err)
	}
	result := make([]barapp.WorkspaceInfo, len(raw))
	for i, w := range raw {
		id := w.Name
		if id == "" {
			id = strconv.Itoa(w.Num)
		}
		result[i] = barapp.WorkspaceInfo{
			ID:      id,
			Name:    w.Name,
			Focused: w.Focused,
			Urgent:  w.Urgent,
			Output:  w.Output,
		}
	}
	return result, nil
}

// SwitchWorkspace switches to the workspace identified by id.
func (s *SysWM) SwitchWorkspace(id string) error {
	_, err := s.run("i3-msg", "workspace", id)
	if err != nil {
		return fmt.Errorf("i3 switch workspace %q: %w", id, err)
	}
	return nil
}
