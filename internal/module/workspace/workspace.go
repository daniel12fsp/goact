package workspace

import (
	"context"
	"fmt"
	"sync"

	"my_bar/internal/log"
	"my_bar/internal/module"
	"my_bar/internal/registry"
	"my_bar/internal/wm"
)

type WorkspaceModule struct {
	wmType   wm.WMType
	wm       wm.WindowManager
	host     module.ModuleHost
	mu       sync.RWMutex
	stopChan chan struct{}
}

func init() {
	registry.Register("workspace", New)
}

func New() module.Module {
	return &WorkspaceModule{
		wmType:   wm.WMTypeAuto,
		stopChan: make(chan struct{}),
	}
}

func (m *WorkspaceModule) Name() string {
	return "workspace"
}

func (m *WorkspaceModule) Capabilities() []module.Capability {
	return []module.Capability{module.CapIPC}
}

func (m *WorkspaceModule) Output(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	windowManager := m.wm
	m.mu.RUnlock()

	if windowManager == nil {
		log.Debug("workspace: no window manager available")
		return &module.RenderTree{
			Root: &module.Node{
				Type: module.NodeContainer,
				Children: []*module.Node{
					{
						Type: module.NodeText,
						Text: "No WM",
						Style: module.Style{
							Color: &module.Color{R: 255, G: 100, B: 100, A: 255},
						},
					},
				},
			},
		}, nil
	}

	log.Debug("workspace: getting workspaces")
	workspaces, err := windowManager.GetWorkspaces()
	if err != nil {
		log.Error("workspace module error", "error", err)
		return &module.RenderTree{
			Root: &module.Node{
				Type: module.NodeContainer,
				Children: []*module.Node{
					{
						Type:    module.NodeIcon,
						IconSrc: "error",
						Text:    "✗",
						Style: module.Style{
							Color: &module.Color{R: 255, G: 100, B: 100, A: 255},
						},
					},
					{
						Type: module.NodeText,
						Text: m.Name(),
						Style: module.Style{
							Color:   &module.Color{R: 255, G: 100, B: 100, A: 255},
							Padding: [4]int{0, 4, 0, 4},
						},
					},
				},
			},
		}, nil
	}

	log.Debug("workspace: got workspaces", "count", len(workspaces))

	children := make([]*module.Node, 0, len(workspaces))

	for _, ws := range workspaces {
		workspaceNode := m.createWorkspaceNode(ws)
		children = append(children, workspaceNode)
	}

	return &module.RenderTree{
		Root: &module.Node{
			Type:     module.NodeContainer,
			Children: children,
		},
	}, nil
}

func (m *WorkspaceModule) createWorkspaceNode(ws wm.Workspace) *module.Node {
	text := ws.Name
	if ws.Name == "" {
		text = ws.ID
	}

	var color *module.Color
	var bgColor *module.Color

	if ws.Visible {
		color = &module.Color{R: 0, G: 0, B: 0, A: 255}
		bgColor = &module.Color{R: 100, G: 200, B: 100, A: 255}
	} else if ws.Urgent {
		color = &module.Color{R: 255, G: 255, B: 255, A: 255}
		bgColor = &module.Color{R: 255, G: 100, B: 100, A: 255}
	} else {
		color = &module.Color{R: 200, G: 200, B: 200, A: 255}
		bgColor = &module.Color{R: 50, G: 50, B: 50, A: 255}
	}

	return &module.Node{
		Type: module.NodeContainer,
		Children: []*module.Node{
			{
				Type: module.NodeText,
				Text: text,
				Style: module.Style{
					Color:      color,
					Background: bgColor,
					Padding:    [4]int{5, 10, 5, 10},
					Margin:     [4]int{0, 2, 0, 2},
				},
				Action: &module.Action{
					Type:    module.ActionClick,
					Payload: ws.ID,
				},
			},
		},
	}
}

func (m *WorkspaceModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.mu.RLock()
	wmType := m.wmType
	m.mu.RUnlock()

	var (
		windowManager wm.WindowManager
		err           error
	)

	windowManager, err = wm.NewWindowManager(wmType)
	if err != nil {
		return fmt.Errorf("failed to create window manager: %w", err)
	}

	m.mu.Lock()
	m.host = host
	m.wm = windowManager
	m.stopChan = make(chan struct{})
	m.mu.Unlock()

	go m.watchEvents(ctx)

	return nil
}

func (m *WorkspaceModule) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.wm != nil {
		err := m.wm.Close()
		m.wm = nil
		return err
	}

	return nil
}

func (m *WorkspaceModule) watchEvents(ctx context.Context) {
	if m.wm == nil {
		return
	}

	eventChan := m.wm.Subscribe()

	for {
		select {
		case <-m.stopChan:
			return
		case <-ctx.Done():
			return
		case event := <-eventChan:
			_ = event
			if m.host != nil {
				m.host.Schedule(0, func() {})
			}
		}
	}
}

func (m *WorkspaceModule) SetBackend(wmType wm.WMType) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.wmType = wmType
}

func (m *WorkspaceModule) SwitchWorkspace(id string) error {
	m.mu.RLock()
	windowManager := m.wm
	m.mu.RUnlock()

	if windowManager == nil {
		return fmt.Errorf("no window manager available")
	}

	return windowManager.SwitchWorkspace(id)
}

func (m *WorkspaceModule) SetPosition(x int) {}

func (m *WorkspaceModule) HandleAction(action *module.Action) error {
	if action == nil {
		return nil
	}
	if action.Type != module.ActionClick {
		return nil
	}
	return m.SwitchWorkspace(action.Payload)
}
