package services

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"

	barapp "toolkit/apps/bar/app/services"
)

// i3Backend manages workspaces via i3-msg. It reads its runner through a
// pointer so a test-assigned SysWM.run is observed transparently.
type i3Backend struct {
	run *commandRunner
}

func newI3Backend(run *commandRunner) *i3Backend {
	return &i3Backend{run: run}
}

func (b *i3Backend) detect() bool {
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

func (b *i3Backend) workspaces() ([]barapp.WorkspaceInfo, error) {
	runner := *b.run
	out, err := runner("i3-msg", "-t", "get_workspaces")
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

func (b *i3Backend) switchTo(id string) error {
	runner := *b.run
	_, err := runner("i3-msg", "workspace", id)
	if err != nil {
		return fmt.Errorf("i3 switch workspace %q: %w", id, err)
	}
	return nil
}
