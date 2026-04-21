package traybar

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	module "my_bar/internal/bar/components"
	"my_bar/internal/bar/components/shared"
	"my_bar/internal/log"
	"my_bar/internal/ui_toolkit/target/display/tray"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

type TraybarModule struct {
	host             module.ModuleHost
	trayHost         tray.Host
	iconSize         int
	spacing          int
	padding          [4]int
	stopped          bool
	lastLogState     string
	lastIconCount    int
	onIconChange     func(int)
	mu               sync.RWMutex
	stopChan         chan struct{}
	ownConn          *xgb.Conn
	segment          shared.SegmentConfig
	lastInitAttempt  time.Time
	initRetryBackoff time.Duration
	wasLockedOut     bool
}

type trayInitState struct {
	host       module.ModuleHost
	iconSize   int
	spacing    int
	stopChan   chan struct{}
	hasTray    bool
	canAttempt bool
}

const (
	stateNoTray   = "no_tray"
	stateTrayBusy = "tray_busy"
	stateNoIcons  = "no_icons"
	stateHasIcons = "has_icons"
)

func New() module.Module {
	defaults := defaultConfig()
	return &TraybarModule{
		iconSize:         defaults.IconSize,
		spacing:          defaults.Spacing,
		padding:          defaults.Padding,
		segment:          defaults.Segment,
		stopChan:         make(chan struct{}),
		initRetryBackoff: defaults.InitRetryBackoff,
	}
}

func (m *TraybarModule) Configure(cfg interface{}) error {
	traybarCfg, ok := cfg.(componentConfig)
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
	if m.wasLockedOut {
		return nil, nil
	}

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
		if m.tryEnsureTrayHost(ctx) {
			m.mu.RLock()
			trayHost = m.trayHost
			m.mu.RUnlock()
		}
	}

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
			Type:     module.NodeImage,
			Text:     icon.Name,
			ImageAlt: icon.Name,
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
					Type:     module.NodeImage,
					ImageSrc: "error.svg",
					ImageAlt: "error",
					Text:     "!",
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

	if m.wasLockedOut {
		log.Info("traybar: disabled - another my_bar instance owns the lock")
		return nil
	}

	log.Info("traybar: starting module")

	m.mu.Lock()
	m.host = host
	m.stopChan = make(chan struct{})
	m.stopped = false
	m.mu.Unlock()

	m.tryEnsureTrayHost(ctx)

	log.Info("traybar: started successfully")
	return nil
}

func (m *TraybarModule) tryEnsureTrayHost(ctx context.Context) bool {
	if m.wasLockedOut {
		return false
	}

	state := m.getTrayInitState()
	if !state.canAttempt {
		return state.hasTray
	}

	if !m.beginTrayInitAttempt() {
		m.mu.RLock()
		hasTray := m.trayHost != nil
		m.mu.RUnlock()
		return hasTray
	}

	th, ownConn, err := m.buildTrayHost(state.host, state.iconSize, state.spacing)
	if err != nil {
		return false
	}

	if !m.installTrayHost(th, ownConn, state.stopChan) {
		closeTrayResources(th, ownConn)
		return false
	}

	go m.runEventLoop(ctx)
	return true
}

func (m *TraybarModule) getTrayInitState() trayInitState {
	m.mu.RLock()
	defer m.mu.RUnlock()

	state := trayInitState{
		host:     m.host,
		iconSize: m.iconSize,
		spacing:  m.spacing,
		stopChan: m.stopChan,
		hasTray:  m.trayHost != nil,
	}

	if state.hasTray || m.stopped {
		return state
	}

	if !m.lastInitAttempt.IsZero() && m.initRetryBackoff > 0 && time.Since(m.lastInitAttempt) < m.initRetryBackoff {
		return state
	}

	state.canAttempt = true
	return state
}

func (m *TraybarModule) beginTrayInitAttempt() bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.trayHost != nil || m.stopped {
		return false
	}

	m.lastInitAttempt = time.Now()
	return true
}

func (m *TraybarModule) buildTrayHost(host module.ModuleHost, iconSize, spacing int) (tray.Host, *xgb.Conn, error) {
	if host == nil {
		log.Debug("traybar: host is nil, skipping tray host init")
		return nil, nil, errors.New("host is nil")
	}

	win := host.GetWindow()
	if win == nil {
		log.Debug("traybar: no window available yet, deferring tray host init")
		return nil, nil, errors.New("window is nil")
	}

	log.Debug("traybar: received window", "window", win, "type", fmt.Sprintf("%T", win))

	barWindow, ok := barWindowFromHandle(win)
	if !ok {
		log.Error("traybar: unsupported bar window handle type", "type", fmt.Sprintf("%T", win))
		return nil, nil, errors.New("unsupported bar window handle")
	}

	ownConn, err := xgb.NewConnDisplay("")
	if err != nil {
		log.Error("traybar: failed to create X11 connection", "error", err)
		return nil, nil, err
	}
	log.Debug("traybar: X11 connection established")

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
		log.Error("traybar: failed to create tray host", "error", err)
		ownConn.Close()
		return nil, nil, err
	}
	log.Debug("traybar: tray host created", "barWindow", barWindow, "iconSize", iconSize, "spacing", spacing)

	if err := th.AcquireSelection(); err != nil {
		log.Error("traybar: failed to acquire selection", "error", err)
		_ = th.Close()
		ownConn.Close()
		return nil, nil, err
	}

	log.Debug("traybar: selection acquired successfully")
	return th, ownConn, nil
}

func (m *TraybarModule) installTrayHost(th tray.Host, ownConn *xgb.Conn, stopChan chan struct{}) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.stopped || m.trayHost != nil || m.stopChan != stopChan {
		return false
	}

	m.trayHost = th
	m.ownConn = ownConn
	return true
}

func closeTrayResources(th tray.Host, ownConn *xgb.Conn) {
	if th != nil {
		_ = th.Close()
	}
	if ownConn != nil {
		ownConn.Close()
	}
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
	m.mu.RLock()
	h := m.trayHost
	m.mu.RUnlock()

	if h != nil {
		h.SetXOffset(offset)
	}
}

func (m *TraybarModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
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

func colorConfigToModule(c *shared.ColorConfig) *module.Color {
	return shared.ColorFromConfig(c)
}

func barWindowFromHandle(win any) (xproto.Window, bool) {
	switch w := win.(type) {
	case xproto.Window:
		return w, true
	case uintptr:
		return xproto.Window(w), true
	case uint32:
		return xproto.Window(w), true
	case int:
		if w <= 0 {
			return 0, false
		}
		return xproto.Window(w), true
	default:
		return 0, false
	}
}
