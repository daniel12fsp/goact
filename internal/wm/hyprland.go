package wm

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
)

var (
	ErrNoHyprlandConnection = errors.New("not connected to hyprland")
	ErrNoHyprlandSignature  = errors.New("no hyprland instance signature found")
)

type HyprlandAdapter struct {
	instanceSignature string
	events            chan WMEvent
	done              chan struct{}
	mu                sync.Mutex
}

func NewHyprlandAdapter() (*HyprlandAdapter, error) {
	sig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	if sig == "" {
		return nil, ErrNoHyprlandSignature
	}

	adapter := &HyprlandAdapter{
		instanceSignature: sig,
		events:            make(chan WMEvent, 10),
		done:              make(chan struct{}),
	}

	return adapter, nil
}

func (h *HyprlandAdapter) Name() string {
	return "hyprland"
}

func (h *HyprlandAdapter) GetWorkspaces() ([]Workspace, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	output, err := exec.Command("hyprctl", "-j", "monitors").Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get hyprland monitors: %w", err)
	}

	var monitors []struct {
		ID              int    `json:"id"`
		Name            string `json:"name"`
		ActiveWorkspace int    `json:"activeWorkspace"`
		Workspaces      []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"workspaces"`
	}

	if err := json.Unmarshal(output, &monitors); err != nil {
		return nil, fmt.Errorf("failed to parse hyprland monitors: %w", err)
	}

	wsOutput, err := exec.Command("hyprctl", "-j", "workspaces").Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get hyprland workspaces: %w", err)
	}

	var workspaces []struct {
		ID      int    `json:"id"`
		Name    string `json:"name"`
		Monitor string `json:"monitor"`
	}

	if err := json.Unmarshal(wsOutput, &workspaces); err != nil {
		return nil, fmt.Errorf("failed to parse hyprland workspaces: %w", err)
	}

	var activeWorkspace int
	for _, mon := range monitors {
		if mon.ActiveWorkspace > 0 {
			activeWorkspace = mon.ActiveWorkspace
		}
	}

	result := make([]Workspace, len(workspaces))
	for idx, ws := range workspaces {
		result[idx] = Workspace{
			ID:      fmt.Sprintf("%d", ws.ID),
			Name:    ws.Name,
			Visible: ws.ID == activeWorkspace,
			Urgent:  false,
		}
	}

	return result, nil
}

func (h *HyprlandAdapter) SwitchWorkspace(id string) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	cmd := exec.Command("hyprctl", "dispatch", "workspace", id)
	return cmd.Run()
}

func (h *HyprlandAdapter) Subscribe() <-chan WMEvent {
	go h.subscribeLoop()
	return h.events
}

func (h *HyprlandAdapter) subscribeLoop() {
	socketPath := fmt.Sprintf("/tmp/hypr/%s/.socket2.sock", h.instanceSignature)

	conn, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: socketPath, Net: "unix"})
	if err != nil {
		close(h.events)
		return
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)

	for {
		select {
		case <-h.done:
			close(h.events)
			return
		default:
			line, err := reader.ReadString('\n')
			if err != nil {
				close(h.events)
				return
			}

			if strings.HasPrefix(line, "workspace>>") || strings.HasPrefix(line, "focusedmon>>") {
				parts := strings.Split(line, ">>")
				if len(parts) >= 2 {
					workspaceName := strings.TrimSpace(parts[1])

					select {
					case h.events <- WMEvent{
						Type: EventWorkspaceChange,
						Data: Workspace{Name: workspaceName},
					}:
					default:
					}
				}
			}
		}
	}
}

func (h *HyprlandAdapter) Close() error {
	close(h.done)
	return nil
}
