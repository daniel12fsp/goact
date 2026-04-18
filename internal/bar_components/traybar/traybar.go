package traybar

import (
	"context"
	"fmt"
	"sync"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"my_bar/internal/config"
	"my_bar/internal/display/tray"
	"my_bar/internal/flex"
	"my_bar/internal/log"
	"my_bar/internal/bar_components"
	"my_bar/internal/registry"
	"my_bar/internal/ui/components"
)

func init() {
	registry.Register("traybar", New)
}

type TraybarModule struct {
	host          module.ModuleHost
	trayHost      tray.Host
	iconSize      int
	spacing       int
	padding       [4]int
	xOffset       int
	stopped       bool
	lastLogState  string
	lastIconCount int
	onIconChange  func(int)
	mu            sync.RWMutex
	stopChan      chan struct{}
	ownConn       *xgb.Conn
	segment       config.SegmentConfig
}

var _ components.Component = (*TraybarModule)(nil)

const (
	stateNoTray   = "no_tray"
	stateTrayBusy = "tray_busy"
	stateNoIcons  = "no_icons"
	stateHasIcons = "has_icons"
)

func New() module.Module {
	defaults := config.DefaultTraybarConfig()
	return &TraybarModule{
		iconSize: defaults.IconSize,
		spacing:  defaults.Spacing,
		padding:  defaults.Padding,
		stopChan: make(chan struct{}),
	}
}

func (m *TraybarModule) Name() string {
	return "traybar"
}

func (m *TraybarModule) Capabilities() []module.Capability {
	return []module.Capability{module.CapIPC}
}

func (m *TraybarModule) Configure(cfg interface{}) error {
	traybarCfg, ok := cfg.(*config.TraybarConfig)
	if !ok {
		return nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if traybarCfg.IconSize > 0 {
		m.iconSize = traybarCfg.IconSize
	}
	if traybarCfg.Spacing > 0 {
		m.spacing = traybarCfg.Spacing
	}
	m.padding = traybarCfg.Padding
	m.segment = traybarCfg.Segment
	return nil
}

func (m *TraybarModule) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	trayHost := m.trayHost
	iconSize := m.iconSize
	padding := m.padding
	segment := m.segment
	spacing := m.spacing
	lastLogState := m.lastLogState
	lastIconCount := m.lastIconCount
	onIconChange := m.onIconChange
	m.mu.RUnlock()

	if trayHost == nil {
		log.Debug("traybar: trayHost is nil - Start() may have failed or not called yet")
		if lastLogState != stateNoTray {
			log.Debug("traybar: no tray host available")
			m.updateLogState(stateNoTray, 0)
		}
		return m.errorOutput("No Tray")
	}

	owning := trayHost.IsOwning()
	if !owning {
		log.Debug("traybar: not owning selection", "owning", owning)
		if lastLogState != stateTrayBusy {
			log.Debug("traybar: tray not owning selection")
			m.updateLogState(stateTrayBusy, 0)
		}
		return m.errorOutput("Tray Busy")
	}

	icons := trayHost.GetIcons()
	if len(icons) == 0 {
		if lastLogState != stateNoIcons {
			log.Debug("traybar: no icons to display")
			m.updateLogState(stateNoIcons, 0)
		}
		return m.emptyOutput()
	}

	if lastLogState != stateHasIcons || lastIconCount != len(icons) {
		log.Debug("traybar: rendering output", "icon_count", len(icons))
		m.updateLogState(stateHasIcons, len(icons))
	}

	if onIconChange != nil {
		onIconChange(len(icons))
	}

	children := make([]*module.Node, len(icons))
	for i, icon := range icons {
		children[i] = &module.Node{
			Type: module.NodeIcon,
			Text: icon.Name,
			Style: module.Style{
				Width: iconSize,
			},
		}
	}

	width := calculateWidthForCount(len(icons), iconSize, spacing)

	return &module.RenderTree{
		Root: &module.Node{
			Type:     module.NodeContainer,
			Children: children,
			Style: module.Style{
				Width:        width,
				Padding:      padding,
				Background:   colorConfigToModule(segment.Background),
				BorderRadius: segment.BorderRadius,
				SeparatorBg:  colorConfigToModule(segment.SeparatorBackground),
			},
		},
	}, nil
}

func (m *TraybarModule) errorOutput(msg string) (*module.RenderTree, error) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in errorOutput", "panic", r)
		}
	}()

	m.mu.RLock()
	iconSize := m.iconSize
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	errColor := colorConfigToModule(segment.Foreground)
	if errColor == nil {
		errColor = &module.Color{R: 220, G: 220, B: 220, A: 255}
	}

	errorWidth := iconSize + 60

	return &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Style: module.Style{
				Width:        errorWidth,
				Padding:      padding,
				Background:   colorConfigToModule(segment.Background),
				BorderRadius: segment.BorderRadius,
				SeparatorBg:  colorConfigToModule(segment.SeparatorBackground),
			},
			Children: []*module.Node{
				{
					Type:    module.NodeIcon,
					IconSrc: "error",
					Text:    "!",
					Style: module.Style{
						Color: errColor,
						Width: iconSize,
					},
				},
				{
					Type: module.NodeText,
					Text: msg,
					Style: module.Style{
						Color:   errColor,
						Padding: [4]int{0, 4, 0, 4},
					},
				},
			},
		},
	}, nil
}

func (m *TraybarModule) emptyOutput() (*module.RenderTree, error) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in emptyOutput", "panic", r)
		}
	}()

	m.mu.RLock()
	iconSize := m.iconSize
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	return &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Style: module.Style{
				Width:        iconSize,
				Padding:      padding,
				Background:   colorConfigToModule(segment.Background),
				BorderRadius: segment.BorderRadius,
				SeparatorBg:  colorConfigToModule(segment.SeparatorBackground),
			},
			Children: []*module.Node{},
		},
	}, nil
}

func (m *TraybarModule) Start(ctx context.Context, host module.ModuleHost) error {
	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in Start", "panic", r)
		}
	}()

	log.Info("traybar: starting module")

	m.mu.Lock()
	m.host = host
	m.stopChan = make(chan struct{})
	m.stopped = false
	iconSize := m.iconSize
	spacing := m.spacing
	xOffset := m.xOffset
	m.mu.Unlock()

	if host == nil {
		log.Debug("traybar: host is nil, skipping")
		return nil
	}

	win := host.GetWindow()
	if win == nil {
		log.Debug("traybar: no window available, skipping")
		return nil
	}

	log.Debug("traybar: received window", "window", win, "type", fmt.Sprintf("%T", win))

	var barWindow xproto.Window
	switch w := win.(type) {
	case xproto.Window:
		log.Debug("traybar: window is xproto.Window", "window", w)
		barWindow = w
	case uintptr:
		log.Debug("traybar: window is uintptr", "window", w)
		barWindow = xproto.Window(w)
	default:
		log.Debug("traybar: unknown window type", "type", fmt.Sprintf("%T", win))
		return nil
	}

	ownConn, err := xgb.NewConnDisplay("")
	if err != nil {
		log.Debug("traybar: failed to create X11 connection", "error", err)
		return nil
	}
	log.Debug("traybar: X11 connection established")
	m.ownConn = ownConn

	cfg := tray.TrayConfig{
		Conn:      ownConn,
		Screen:    0,
		BarWindow: barWindow,
		IconSize:  iconSize,
		Spacing:   spacing,
		BarHeight: host.GetBarHeight(),
	}

	th, err := tray.NewTrayHost(cfg)
	if err != nil {
		log.Debug("traybar: failed to create tray host", "error", err)
		ownConn.Close()
		return nil
	}
	log.Debug("traybar: tray host created", "barWindow", barWindow, "iconSize", iconSize, "spacing", spacing)

	if err := th.AcquireSelection(); err != nil {
		log.Debug("traybar: failed to acquire selection", "error", err)
		th.Close()
		ownConn.Close()
		return nil
	}

	log.Debug("traybar: selection acquired successfully")

	if xOffset != 0 {
		th.SetXOffset(xOffset)
	}

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		th.Close()
		ownConn.Close()
		return nil
	}
	m.trayHost = th
	m.ownConn = ownConn
	m.mu.Unlock()

	go m.runEventLoop(ctx)

	log.Info("traybar: started successfully")
	return nil
}

func (m *TraybarModule) runEventLoop(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in event loop", "panic", r)
		}
	}()

	log.Debug("traybar: event loop started")

	m.mu.RLock()
	trayHost := m.trayHost
	stopChan := m.stopChan
	m.mu.RUnlock()

	if trayHost == nil {
		log.Debug("traybar: event loop has no tray host")
		return
	}

	eventChan := make(chan error, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error("traybar: panic in ProcessEvents goroutine", "panic", r)
			}
		}()
		log.Debug("traybar: starting ProcessEvents")
		eventChan <- trayHost.ProcessEvents(ctx)
	}()

	for {
		select {
		case <-stopChan:
			log.Debug("traybar: event loop stopped via stopChan")
			return
		case <-ctx.Done():
			log.Debug("traybar: event loop stopped via context")
			return
		case err := <-eventChan:
			if err != nil {
				if err == context.Canceled || err == context.DeadlineExceeded {
					log.Debug("traybar: ProcessEvents exited", "error", err)
					return
				}
				log.Error("traybar: ProcessEvents error", "error", err)
			}
			return
		}
	}
}

func (m *TraybarModule) Stop() error {
	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in Stop", "panic", r)
		}
	}()

	log.Info("traybar: stopping module")

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return nil
	}
	m.stopped = true
	stopChan := m.stopChan
	m.stopChan = nil
	trayHost := m.trayHost
	m.trayHost = nil
	ownConn := m.ownConn
	m.ownConn = nil
	m.mu.Unlock()

	if stopChan != nil {
		close(stopChan)
	}

	if trayHost != nil {
		err := trayHost.Close()
		if err != nil {
			log.Error("traybar: error closing tray host", "error", err)
		}
		log.Info("traybar: tray host closed")
	}

	if ownConn != nil {
		ownConn.Close()
	}

	log.Info("traybar: module stopped")
	return nil
}

func (m *TraybarModule) SetIconSize(size int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in SetIconSize", "panic", r)
		}
	}()

	log.Debug("traybar: setting icon size", "size", size)
	m.iconSize = size
}

func (m *TraybarModule) SetSpacing(spacing int) {
	m.mu.Lock()
	h := m.trayHost
	m.spacing = spacing
	m.mu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in SetSpacing", "panic", r)
		}
	}()

	log.Debug("traybar: setting spacing", "spacing", spacing)
	if h != nil && spacing > 0 {
		h.SetSpacing(spacing)
	}
}

func (m *TraybarModule) SetXOffset(offset int) {
	m.mu.Lock()
	h := m.trayHost
	m.xOffset = offset
	m.mu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in SetXOffset", "panic", r)
		}
	}()

	log.Debug("traybar: setting x offset", "offset", offset)
	if h != nil {
		h.SetXOffset(offset)
	}
}

func (m *TraybarModule) SetPosition(x int) {
	m.SetXOffset(x)
}

func (m *TraybarModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

func (m *TraybarModule) Trigger(ctx context.Context, requestUpdate func()) {
	_ = ctx
	if requestUpdate != nil {
		requestUpdate()
	}
}

func (m *TraybarModule) GetLayout() flex.Item {
	return flex.Item{}
}

func (m *TraybarModule) Handle(ctx context.Context, ev components.Event) bool {
	return m.HandleEvent(ctx, module.UIEvent{
		Type:   module.UIEventType(ev.Type),
		Target: module.WindowHandle(ev.Target),
		X:      ev.X,
		Y:      ev.Y,
		KeySym: ev.KeySym,
	})
}

func (m *TraybarModule) CalculateWidth() int {
	m.mu.RLock()
	trayHost := m.trayHost
	iconSize := m.iconSize
	spacing := m.spacing
	m.mu.RUnlock()
	return calculateWidthNoLock(trayHost, iconSize, spacing)
}

func calculateWidthNoLock(trayHost tray.Host, iconSize, spacing int) int {
	var count int
	if trayHost != nil {
		count = len(trayHost.GetIcons())
	}

	return calculateWidthForCount(count, iconSize, spacing)
}

func calculateWidthForCount(count, iconSize, spacing int) int {

	if count == 0 {
		return 0
	}

	return count*(iconSize+spacing) - spacing
}

func (m *TraybarModule) updateLogState(state string, iconCount int) {
	m.mu.Lock()
	m.lastLogState = state
	m.lastIconCount = iconCount
	m.mu.Unlock()
}

func (m *TraybarModule) SetOnIconChange(fn func(int)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onIconChange = fn
}

func (m *TraybarModule) notifyIconChange(count int) {
	m.mu.RLock()
	fn := m.onIconChange
	m.mu.RUnlock()

	if fn != nil {
		fn(count)
	}
}

func colorConfigToModule(c *config.ColorConfig) *module.Color {
	if c == nil {
		return nil
	}
	return &module.Color{R: c.R, G: c.G, B: c.B, A: c.A}
}
