package workspace

import (
	"context"
	"fmt"
	"strings"
	"sync"

	module "my_bar/internal/bar_components"
	"my_bar/internal/config"
	"my_bar/internal/flex"
	"my_bar/internal/log"
	"my_bar/internal/registry"
	"my_bar/internal/ui/components"
	"my_bar/internal/wm"
)

type WorkspaceModule struct {
	wmType   wm.WMType
	wm       wm.WindowManager
	host     module.ModuleHost
	mu       sync.RWMutex
	stopChan chan struct{}
	style    config.WorkspaceStyleConfig
	segment  config.SegmentConfig
	buttons  map[string]*WorkspaceButtonComponent
}

var _ components.Component = (*WorkspaceModule)(nil)

func init() {
	registry.Register("workspace", New)
}

func New() module.Module {
	defaults := config.DefaultWorkspaceConfig()
	return &WorkspaceModule{
		wmType:   wm.WMTypeAuto,
		stopChan: make(chan struct{}),
		style:    defaults.Style,
		buttons:  make(map[string]*WorkspaceButtonComponent),
	}
}

func (m *WorkspaceModule) Name() string {
	return "workspace"
}

func (m *WorkspaceModule) Capabilities() []module.Capability {
	return []module.Capability{module.CapIPC}
}

func (m *WorkspaceModule) Configure(cfg interface{}) error {
	wsCfg, ok := cfg.(*config.WorkspaceConfig)
	if !ok {
		return nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.style = wsCfg.Style
	m.segment = wsCfg.Segment
	return nil
}

func (m *WorkspaceModule) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	windowManager := m.wm
	segment := m.segment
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

	children := m.renderWorkspaceItems(ctx, workspaces)

	return &module.RenderTree{
		Root: &module.Node{
			Type:     module.NodeContainer,
			Children: children,
			Style: module.Style{
				Background:   colorConfigToModule(segment.Background),
				BorderRadius: segment.BorderRadius,
				SeparatorBg:  colorConfigToModule(segment.SeparatorBackground),
			},
		},
	}, nil
}

func (m *WorkspaceModule) renderWorkspaceItems(ctx context.Context, workspaces []wm.Workspace) []*module.Node {
	m.mu.Lock()
	if m.buttons == nil {
		m.buttons = make(map[string]*WorkspaceButtonComponent)
	}
	style := m.style

	next := make(map[string]struct{}, len(workspaces))
	buttons := make([]*WorkspaceButtonComponent, 0, len(workspaces))
	for _, ws := range workspaces {
		payload := workspaceActionPayload(ws)
		if payload == "" {
			continue
		}
		label := workspaceText(ws)
		buttonStyle := workspaceButtonStyle(style, ws)
		button, exists := m.buttons[payload]
		if !exists {
			button = NewWorkspaceButtonComponent(payload, label, payload, buttonStyle)
			m.buttons[payload] = button
			button.Trigger(ctx, nil)
		} else {
			button.SetState(label, payload, buttonStyle)
		}
		next[payload] = struct{}{}
		buttons = append(buttons, button)
	}

	for key := range m.buttons {
		if _, keep := next[key]; !keep {
			delete(m.buttons, key)
		}
	}
	m.mu.Unlock()

	items := make([]*module.Node, 0, len(buttons))
	for _, button := range buttons {
		tree, err := button.Render(ctx)
		if err != nil || tree == nil || tree.Root == nil {
			continue
		}
		items = append(items, tree.Root)
	}

	return items
}

func workspaceButtonStyle(style config.WorkspaceStyleConfig, ws wm.Workspace) module.Style {
	var color *module.Color
	var bgColor *module.Color
	var borderColor *module.Color

	if ws.Visible {
		color = colorConfigToModule(style.SelectedFg)
		bgColor = colorConfigToModule(style.SelectedBg)
		borderColor = colorConfigToModule(style.SelectedBorder)
	} else if ws.Urgent {
		color = colorConfigToModule(style.UrgentFg)
		bgColor = colorConfigToModule(style.UrgentBg)
		borderColor = colorConfigToModule(style.UrgentBorder)
	} else {
		color = colorConfigToModule(style.NormalFg)
		bgColor = nil
		borderColor = colorConfigToModule(style.NormalBorder)
	}

	return module.Style{
		Color:       color,
		Background:  bgColor,
		Padding:     style.Padding,
		Margin:      style.Margin,
		BorderWidth: style.BorderWidth,
		BorderColor: borderColor,
	}
}

func workspaceText(ws wm.Workspace) string {
	id := strings.TrimSpace(ws.ID)
	if id != "" {
		return id
	}

	name := strings.TrimSpace(ws.Name)
	if name == "" {
		return ""
	}

	if number := workspaceNumber(name); number != "" {
		return number
	}

	return name
}

func workspaceActionPayload(ws wm.Workspace) string {
	if id := strings.TrimSpace(ws.ID); id != "" {
		return id
	}
	name := strings.TrimSpace(ws.Name)
	if name != "" {
		return name
	}
	return ""
}

func workspaceNumber(name string) string {
	for i := 0; i < len(name); i++ {
		if name[i] < '0' || name[i] > '9' {
			if i == 0 {
				return ""
			}
			return name[:i]
		}
	}
	return name
}

func colorConfigToModule(c *config.ColorConfig) *module.Color {
	if c == nil {
		return nil
	}
	return &module.Color{R: c.R, G: c.G, B: c.B, A: c.A}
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
		m.buttons = make(map[string]*WorkspaceButtonComponent)
		return err
	}
	m.buttons = make(map[string]*WorkspaceButtonComponent)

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

func (m *WorkspaceModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	if ev.Type != module.UIEventButtonPress {
		return false
	}
	payload := strings.TrimSpace(ev.Payload)
	if payload == "" {
		return false
	}
	if err := m.SwitchWorkspace(payload); err != nil {
		return false
	}
	return true
}

func (m *WorkspaceModule) Trigger(ctx context.Context, requestUpdate func()) {
	_ = ctx
	if requestUpdate != nil {
		requestUpdate()
	}
}

func (m *WorkspaceModule) GetLayout() flex.Item {
	return flex.Item{}
}

func (m *WorkspaceModule) Handle(ctx context.Context, ev components.Event) bool {
	return m.HandleEvent(ctx, module.UIEvent{
		Type:   module.UIEventType(ev.Type),
		Target: module.WindowHandle(ev.Target),
		X:      ev.X,
		Y:      ev.Y,
		KeySym: ev.KeySym,
	})
}
