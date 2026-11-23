// Package workspace provides a bar module that displays workspace indicators
// for window managers (i3, sway).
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
	"toolkit/log"
	uicomponent "toolkit/ui/components"
)

// Module renders workspace buttons and handles workspace switching
// via the active window manager.
type Module struct {
	newWindowManager func(wm.Type) (wm.WindowManager, error)
	wmType           wm.Type
	wm               wm.WindowManager
	host             module.Host
	mu               sync.RWMutex
	stopChan         chan struct{}
	style            StyleConfig
	segment          shared.SegmentConfig
	buttons          map[string]*ButtonComponent
	monitorID        string
	monitorName      string
}

// Option configures workspace dependencies at construction.
type Option func(*Module)

// WithWindowManagerFactory supplies the window manager connection factory.
func WithWindowManagerFactory(factory func(wm.Type) (wm.WindowManager, error)) Option {
	return func(m *Module) { m.newWindowManager = factory }
}

// New creates a new Module with default configuration.
func New(opts ...Option) module.Component {
	defaults := defaultConfig()
	m := &Module{
		wmType:   wm.WMTypeAuto,
		stopChan: make(chan struct{}),
		style:    defaults.Style,
		segment:  defaults.Segment,
		buttons:  make(map[string]*ButtonComponent),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(m)
		}
	}
	return m
}

// Configure applies workspace configuration, including window manager
// type, styling, and monitor filtering.
func (m *Module) Configure(cfg interface{}) error {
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

// Render produces the workspace indicator render tree.
func (m *Module) Render(ctx context.Context) (*module.RenderTree, error) {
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
			Type:       module.NodeContainer,
			ModuleName: "workspace",
			Children:   children,
			Style: module.Style{
				Background:   colorConfigToModule(segment.Background),
				BorderRadius: segment.BorderRadius,
				SeparatorBg:  colorConfigToModule(segment.SeparatorBackground),
			},
		},
	}, nil
}

func (m *Module) renderWorkspaceItems(ctx context.Context, workspaces []wm.Workspace) []*module.Node {
	m.mu.Lock()
	if m.buttons == nil {
		m.buttons = make(map[string]*ButtonComponent)
	}
	style := m.style
	monitorID := m.monitorID
	monitorName := m.monitorName
	activeOutput := activeOutputID(workspaces)
	log.Debug(
		"workspace: monitor filter context",
		"monitor_id", monitorID, "monitor_name", monitorName,
		"active_output", activeOutput, "workspace_count", len(workspaces),
	)

	filtered := filterWorkspacesForMonitor(workspaces, monitorID, monitorName)
	buttons, next := buildWorkspaceButtons(m.buttons, filtered, style, monitorID, activeOutput, ctx)
	cleanupStaleButtons(m.buttons, next)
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

func filterWorkspacesForMonitor(workspaces []wm.Workspace, monitorID, monitorName string) []wm.Workspace {
	if monitorID == "" && monitorName == "" {
		return workspaces
	}
	filtered := make([]wm.Workspace, 0, len(workspaces))
	for _, ws := range workspaces {
		matched := outputMatchesMonitor(ws.Output, monitorID, monitorName)
		log.Info("workspace: output match", "workspace", workspaceActionPayload(ws), "output", ws.Output, "matched", matched)
		if matched {
			filtered = append(filtered, ws)
		}
	}
	log.Debug("workspace: filtered workspaces", "count", len(filtered))
	return filtered
}

func buildWorkspaceButtons(buttons map[string]*ButtonComponent, workspaces []wm.Workspace, style StyleConfig, monitorID, activeOutput string, ctx context.Context) ([]*ButtonComponent, map[string]struct{}) {
	next := make(map[string]struct{}, len(workspaces))
	result := make([]*ButtonComponent, 0, len(workspaces))
	for _, ws := range workspaces {
		payload := workspaceActionPayload(ws)
		if payload == "" {
			continue
		}
		label := workspaceText(ws)
		buttonStyle := workspaceButtonStyle(style, ws, monitorID, activeOutput)
		button, exists := buttons[payload]
		if !exists {
			button = NewWorkspaceButtonComponent(payload, label, payload, buttonStyle)
			buttons[payload] = button
			button.Trigger(ctx, nil)
		} else {
			button.SetState(label, payload, buttonStyle)
		}
		next[payload] = struct{}{}
		result = append(result, button)
	}
	return result, next
}

func cleanupStaleButtons(buttons map[string]*ButtonComponent, keep map[string]struct{}) {
	for key := range buttons {
		if _, ok := keep[key]; !ok {
			delete(buttons, key)
		}
	}
}

func workspaceButtonStyle(style StyleConfig, ws wm.Workspace, monitorID string, activeOutput string) module.Style {
	var color *module.Color
	var bgColor *module.Color
	var borderColor *module.Color

	if ws.Focused {
		color = colorHexToModule(style.FocusedFg)
		bgColor = colorHexToModule(style.FocusedBg)
		borderColor = colorHexToModule(style.FocusedBorder)
	} else if ws.Urgent {
		color = colorHexToModule(style.UrgentFg)
		bgColor = colorHexToModule(style.UrgentBg)
		borderColor = colorHexToModule(style.UrgentBorder)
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
		Color:        color,
		Background:   bgColor,
		FontSize:     14,
		Padding:      style.Padding,
		Margin:       style.Margin,
		BorderWidth:  style.BorderWidth,
		BorderColor:  borderColor,
		BorderRadius: 6,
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

// Start initializes the workspace module and begins watching for workspace
// changes from the window manager.
func (m *Module) Start(ctx context.Context, host module.Host) error {
	m.mu.RLock()
	wmType := m.wmType
	m.mu.RUnlock()

	var (
		windowManager wm.WindowManager
		err           error
	)

	factory := m.newWindowManager
	if factory == nil {
		factory = wm.NewWindowManager
	}
	windowManager, err = factory(wmType)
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

// Stop terminates workspace event watching and closes the window manager
// connection.
func (m *Module) Stop() error {
	m.mu.Lock()
	stopChan := m.stopChan
	m.stopChan = nil
	windowManager := m.wm
	m.wm = nil
	m.buttons = make(map[string]*ButtonComponent)
	m.mu.Unlock()

	if stopChan != nil {
		close(stopChan)
	}

	if windowManager != nil {
		return windowManager.Close()
	}

	return nil
}

func (m *Module) watchEvents(ctx context.Context) {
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

// SetBackend configures the window manager type for the Module.
func (m *Module) SetBackend(wmType wm.Type) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.wmType = wmType
}

// SwitchWorkspace switches to the workspace with the given ID.
func (m *Module) SwitchWorkspace(id string) error {
	m.mu.RLock()
	windowManager := m.wm
	m.mu.RUnlock()

	if windowManager == nil {
		return fmt.Errorf("no window manager available")
	}

	return windowManager.SwitchWorkspace(id)
}

// HandleEvent processes workspace switching UI button press events.
func (m *Module) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	if ev.Type != module.UIEventButtonPress {
		return false
	}
	payload := strings.TrimSpace(ev.Payload)
	if payload == "" {
		return false
	}
	log.Debug("workspace: HandleEvent", "payload", payload)
	if err := m.SwitchWorkspace(payload); err != nil {
		log.Debug("workspace: SwitchWorkspace failed", "payload", payload, "error", err)
		return false
	}
	return true
}

// Def is the component definition for the workspace module, used for
// auto-registration.
type Def struct{}

// ComponentName returns the name of the workspace component.
func (Def) ComponentName() string { return "workspace" }

// NewComponent creates a new Module instance.
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

// Workspace is the singleton component definition for auto-registration.
var Workspace Def
