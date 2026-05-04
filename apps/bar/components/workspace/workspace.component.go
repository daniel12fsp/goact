package workspace

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode"

	module "bar/components"
	"bar/components/shared"
	"bar/components/wm"
	"ui_toolkit/log"
	uicomponent "ui_toolkit/ui/components"
)

type WorkspaceModule struct {
	wmType      wm.WMType
	wm          wm.WindowManager
	host        module.ModuleHost
	mu          sync.RWMutex
	stopChan    chan struct{}
	style       WorkspaceStyleConfig
	segment     shared.SegmentConfig
	buttons     map[string]*WorkspaceButtonComponent
	monitorID   string
	monitorName string
}

func New() module.Component {
	defaults := defaultConfig()
	return &WorkspaceModule{
		wmType:   wm.WMTypeAuto,
		stopChan: make(chan struct{}),
		style:    defaults.Style,
		segment:  defaults.Segment,
		buttons:  make(map[string]*WorkspaceButtonComponent),
	}
}

func (m *WorkspaceModule) Configure(cfg interface{}) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	switch wsCfg := cfg.(type) {
	case ComponentConfig:
		m.style = wsCfg.Style
		m.segment = wsCfg.Segment
		if wsCfg.MonitorID != "" {
			m.monitorID = wsCfg.MonitorID
		}
		if wsCfg.MonitorName != "" {
			m.monitorName = wsCfg.MonitorName
		}
	case struct {
		MonitorID   string
		MonitorName string
	}:
		if wsCfg.MonitorID != "" {
			m.monitorID = wsCfg.MonitorID
		}
		if wsCfg.MonitorName != "" {
			m.monitorName = wsCfg.MonitorName
		}
	case struct{ MonitorID string }:
		if wsCfg.MonitorID != "" {
			m.monitorID = wsCfg.MonitorID
		}
	}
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
							Color: shared.MustColorPtrFromHex("#ff6464ff"),
						},
					},
				},
			},
		}, nil
	}

	log.Debug("workspace: getting workspaces")
	workspaces, err := windowManager.GetWorkspaces()
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "socket not found") ||
			strings.Contains(errMsg, "i3 not running") ||
			strings.Contains(errMsg, "broken pipe") ||
			strings.Contains(errMsg, "connection failed after") ||
			strings.Contains(errMsg, "not connected") {
			log.Debug("workspace: no window manager available", "error", err)
			return nil, nil
		}

		log.Error("workspace module error", "error", err)
		return &module.RenderTree{
			Root: &module.Node{
				Type: module.NodeContainer,
				Children: []*module.Node{
					{
						Type:     module.NodeImage,
						ImageSrc: "error.svg",
						ImageAlt: "error",
						Text:     "✗",
						Style: module.Style{
							Color: shared.MustColorPtrFromHex("#ff6464ff"),
						},
					},
					{
						Type: module.NodeText,
						Text: "workspace",
						Style: module.Style{
							Color:   shared.MustColorPtrFromHex("#ff6464ff"),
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
	monitorID := m.monitorID
	monitorName := m.monitorName
	activeOutput := activeOutputID(workspaces)
	log.Info(
		"workspace: monitor filter context",
		"monitor_id", monitorID,
		"monitor_name", monitorName,
		"active_output", activeOutput,
		"workspace_count", len(workspaces),
	)

	if monitorID != "" || monitorName != "" {
		filtered := make([]wm.Workspace, 0, len(workspaces))
		for _, ws := range workspaces {
			matched := outputMatchesMonitor(ws.Output, monitorID, monitorName)
			log.Info(
				"workspace: output match",
				"workspace", workspaceActionPayload(ws),
				"output", ws.Output,
				"matched", matched,
			)
			if matched {
				filtered = append(filtered, ws)
			}
		}
		workspaces = filtered
		log.Debug("workspace: filtered workspaces", "count", len(workspaces))
	}

	next := make(map[string]struct{}, len(workspaces))
	buttons := make([]*WorkspaceButtonComponent, 0, len(workspaces))
	for _, ws := range workspaces {
		payload := workspaceActionPayload(ws)
		if payload == "" {
			continue
		}
		label := workspaceText(ws)
		buttonStyle := workspaceButtonStyle(style, ws, monitorID, activeOutput)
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

func workspaceButtonStyle(style WorkspaceStyleConfig, ws wm.Workspace, monitorID string, activeOutput string) module.Style {
	var color *module.Color
	var bgColor *module.Color
	var borderColor *module.Color

	if ws.Urgent {
		color = colorHexToModule(style.UrgentFg)
		bgColor = colorHexToModule(style.UrgentBg)
		borderColor = colorHexToModule(style.UrgentBorder)
	} else if ws.Focused {
		color = colorHexToModule(style.FocusedFg)
		bgColor = colorHexToModule(style.FocusedBg)
		borderColor = colorHexToModule(style.FocusedBorder)
	} else if workspaceOnActiveMonitor(ws, monitorID, activeOutput) {
		color = colorHexToModule(style.ActiveFg)
		bgColor = colorHexToModule(style.ActiveBg)
		borderColor = colorHexToModule(style.ActiveBorder)
	} else {
		color = colorHexToModule(style.InactiveFg)
		bgColor = colorHexToModule(style.InactiveBg)
		borderColor = colorHexToModule(style.InactiveBorder)
	}

	return module.Style{
		Color:       color,
		Background:  bgColor,
		FontSize:    12,
		Padding:     style.Padding,
		Margin:      style.Margin,
		BorderWidth: style.BorderWidth,
		BorderColor: borderColor,
	}
}

func activeOutputID(workspaces []wm.Workspace) string {
	for _, ws := range workspaces {
		if ws.Focused {
			return strings.TrimSpace(ws.Output)
		}
	}
	return ""
}

func workspaceOnActiveMonitor(ws wm.Workspace, monitorID string, activeOutput string) bool {
	wsOutput := strings.TrimSpace(ws.Output)
	if activeOutput != "" {
		return wsOutput == activeOutput
	}
	if monitorID == "" {
		return false
	}
	if wsOutput == "" {
		return true
	}
	return wsOutput == strings.TrimSpace(monitorID)
}

func outputMatchesMonitor(output string, monitorID string, monitorName string) bool {
	if output == "" {
		return false
	}
	if output == monitorID || output == monitorName {
		return true
	}
	normalizedOutput := normalizeOutputName(output)
	if normalizedOutput == "" {
		return false
	}
	return normalizedOutput == normalizeOutputName(monitorID) || normalizedOutput == normalizeOutputName(monitorName)
}

func normalizeOutputName(value string) string {
	if value == "" {
		return ""
	}
	v := strings.ToLower(strings.TrimSpace(value))
	v = strings.ReplaceAll(v, "displayport", "dp")
	v = strings.ReplaceAll(v, "display port", "dp")
	v = strings.ReplaceAll(v, "hdmi-a", "hdmi")
	v = strings.ReplaceAll(v, "hdmi", "hdmi")
	b := strings.Builder{}
	b.Grow(len(v))
	for _, r := range v {
		if unicode.IsDigit(r) || (r >= 'a' && r <= 'z') {
			b.WriteRune(r)
		}
	}
	return b.String()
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

func colorHexToModule(hexColor string) *module.Color {
	value := strings.TrimSpace(hexColor)
	if value == "" {
		return nil
	}
	value = strings.TrimPrefix(value, "#")
	if len(value) != 6 && len(value) != 8 {
		return nil
	}

	r, ok := parseHexByte(value[0:2])
	if !ok {
		return nil
	}
	g, ok := parseHexByte(value[2:4])
	if !ok {
		return nil
	}
	b, ok := parseHexByte(value[4:6])
	if !ok {
		return nil
	}
	a := uint8(0xff)
	if len(value) == 8 {
		a, ok = parseHexByte(value[6:8])
		if !ok {
			return nil
		}
	}

	return &module.Color{R: r, G: g, B: b, A: a}
}

func colorConfigToModule(c *shared.ColorConfig) *module.Color {
	return shared.ColorFromConfig(c)
}

func parseHexByte(value string) (uint8, bool) {
	parsed, err := strconv.ParseUint(value, 16, 8)
	if err != nil {
		return 0, false
	}
	return uint8(parsed), true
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
	stopChan := m.stopChan
	m.stopChan = nil
	windowManager := m.wm
	m.wm = nil
	m.buttons = make(map[string]*WorkspaceButtonComponent)
	m.mu.Unlock()

	if stopChan != nil {
		close(stopChan)
	}

	if windowManager != nil {
		return windowManager.Close()
	}

	return nil
}

func (m *WorkspaceModule) watchEvents(ctx context.Context) {
	m.mu.RLock()
	windowManager := m.wm
	stopChan := m.stopChan
	host := m.host
	m.mu.RUnlock()

	if windowManager == nil {
		return
	}

	eventChan := windowManager.Subscribe()

	for {
		select {
		case <-stopChan:
			return
		case <-ctx.Done():
			return
		case event, ok := <-eventChan:
			if !ok {
				return
			}
			_ = event
			if host != nil {
				host.Schedule(0, func() {})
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

type Def struct{}

func (Def) ComponentName() string                      { return "workspace" }
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

var Workspace Def
