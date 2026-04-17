package traybar

import (
	"context"
	"fmt"
	"sync"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"my_bar/internal/config"
	"my_bar/internal/display/tray"
	"my_bar/internal/log"
	"my_bar/internal/module"
	"my_bar/internal/registry"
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
	lastLogState  string
	lastIconCount int
	onIconChange  func(int)
	mu            sync.RWMutex
	stopChan      chan struct{}
	ownConn       *xgb.Conn
	segment       config.SegmentConfig
}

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

func (m *TraybarModule) Output(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in Output", "panic", r)
		}
	}()

	if m.trayHost == nil {
		log.Debug("traybar: trayHost is nil - Start() may have failed or not called yet")
		if m.lastLogState != stateNoTray {
			log.Debug("traybar: no tray host available")
			m.lastLogState = stateNoTray
		}
		return m.errorOutput("No Tray")
	}

	if !m.trayHost.IsOwning() {
		log.Debug("traybar: not owning selection", "owning", m.trayHost.IsOwning())
		if m.lastLogState != stateTrayBusy {
			log.Debug("traybar: tray not owning selection")
			m.lastLogState = stateTrayBusy
		}
		return m.errorOutput("Tray Busy")
	}

	icons := m.trayHost.GetIcons()
	if len(icons) == 0 {
		if m.lastLogState != stateNoIcons {
			log.Debug("traybar: no icons to display")
			m.lastLogState = stateNoIcons
		}
		return m.emptyOutput()
	}

	if m.lastLogState != stateHasIcons || m.lastIconCount != len(icons) {
		log.Debug("traybar: rendering output", "icon_count", len(icons))
		m.lastLogState = stateHasIcons
		m.lastIconCount = len(icons)
	}

	iconSize := m.iconSize
	padding := m.padding
	segment := m.segment
	spacing := m.spacing

	m.mu.RUnlock()
	m.notifyIconChange(len(icons))
	m.mu.RLock()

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

	width := calculateWidthNoLock(m.trayHost, iconSize, spacing)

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
	m.mu.Lock()
	defer m.mu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in Start", "panic", r)
		}
	}()

	log.Info("traybar: starting module")

	m.host = host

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
		IconSize:  m.iconSize,
		BarHeight: host.GetBarHeight(),
	}

	th, err := tray.NewTrayHost(cfg)
	if err != nil {
		log.Debug("traybar: failed to create tray host", "error", err)
		return nil
	}
	log.Debug("traybar: tray host created", "barWindow", barWindow, "iconSize", m.iconSize)

	if err := th.AcquireSelection(); err != nil {
		log.Debug("traybar: failed to acquire selection", "error", err)
		th.Close()
		return nil
	}

	log.Debug("traybar: selection acquired successfully")

	m.trayHost = th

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

	eventChan := make(chan error, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error("traybar: panic in ProcessEvents goroutine", "panic", r)
			}
		}()
		log.Debug("traybar: starting ProcessEvents")
		eventChan <- m.trayHost.ProcessEvents(ctx)
	}()

	for {
		select {
		case <-m.stopChan:
			log.Debug("traybar: event loop stopped via stopChan")
			return
		case <-ctx.Done():
			log.Debug("traybar: event loop stopped via context")
			return
		case err := <-eventChan:
			if err != nil {
				log.Error("traybar: ProcessEvents error", "error", err)
			}
			return
		}
	}
}

func (m *TraybarModule) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in Stop", "panic", r)
		}
	}()

	log.Info("traybar: stopping module")

	close(m.stopChan)

	if m.trayHost != nil {
		err := m.trayHost.Close()
		if err != nil {
			log.Error("traybar: error closing tray host", "error", err)
		}
		m.trayHost = nil
		log.Info("traybar: tray host closed")
	}

	if m.ownConn != nil {
		m.ownConn.Close()
		m.ownConn = nil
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
	defer m.mu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in SetSpacing", "panic", r)
		}
	}()

	log.Debug("traybar: setting spacing", "spacing", spacing)
	m.spacing = spacing
}

func (m *TraybarModule) SetXOffset(offset int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in SetXOffset", "panic", r)
		}
	}()

	log.Debug("traybar: setting x offset", "offset", offset)
	m.xOffset = offset
	if m.trayHost != nil {
		m.trayHost.SetXOffset(offset)
	}
}

func (m *TraybarModule) SetPosition(x int) {
	m.SetXOffset(x)
}

func (m *TraybarModule) CalculateWidth() int {
	return calculateWidthNoLock(m.trayHost, m.iconSize, m.spacing)
}

func calculateWidthNoLock(trayHost tray.Host, iconSize, spacing int) int {
	var count int
	if trayHost != nil {
		count = trayHost.GetIconCount()
	}

	if count == 0 {
		return 0
	}

	return count*(iconSize+spacing) - spacing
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
