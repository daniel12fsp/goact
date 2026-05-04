package traybar

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	module "bar/components"
	"bar/components/shared"
	displayer "ui_toolkit/displayer"
	x11tray "ui_toolkit/displayer/x11/tray"
	"ui_toolkit/log"
	uicomponent "ui_toolkit/ui/components"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

type TraybarModule struct {
	host             module.ModuleHost
	trayHost         x11tray.Host
	iconSize         int
	spacing          int
	padding          [4]int
	stopped          bool
	lastLogState     string
	lastIconCount    int
	onIconChange      func(int)
	mu                sync.RWMutex
	stopChan          chan struct{}
	ownConn           *xgb.Conn
	segment           shared.SegmentConfig
	lastInitAttempt  time.Time
	initRetryBackoff time.Duration
	forceTake        bool
	config           componentConfig
}

type trayInitState struct {
	host       module.ModuleHost
	iconSize   int
	spacing    int
	stopChan   chan struct{}
	hasTray    bool
	canAttempt bool
	forceTake  bool
}

const (
	stateNoTray   = "no_tray"
	stateTrayBusy = "tray_busy"
	stateNoIcons  = "no_icons"
	stateHasIcons = "has_icons"
)

var (
	newTrayX11ConnFn = func(displayName string) (*xgb.Conn, error) { return xgb.NewConnDisplay(displayName) }
	newTrayHostFn    = x11tray.NewTrayHost
)

func New() module.Component {
	defaults := defaultConfig()
	return &TraybarModule{
		iconSize:         defaults.IconSize,
		spacing:          defaults.Spacing,
		padding:          defaults.Padding,
		segment:          defaults.Segment,
		stopChan:         make(chan struct{}),
		initRetryBackoff: defaults.InitRetryBackoff,
		config: componentConfig{
			ShowOnMonitor: defaults.ShowOnMonitor,
		},
	}
}

func (m *TraybarModule) Configure(cfg interface{}) error {
	switch c := cfg.(type) {
	case componentConfig:
		m.mu.Lock()
		defer m.mu.Unlock()

		if c.IconSize > 0 {
			m.iconSize = c.IconSize
		}
		if c.Spacing > 0 {
			m.spacing = c.Spacing
		}
		m.padding = c.Padding
		m.segment = c.Segment
		m.forceTake = c.ForceTake
		m.initRetryBackoff = c.InitRetryBackoff
		// Preserve monitor config fields that may have been set earlier.
		m.config.ShowOnMonitor = c.ShowOnMonitor
		if c.ShowOnMonitor == "" {
			m.config.ShowOnMonitor = "primary"
		}
		return nil

	case MonitorConfig:
		m.mu.Lock()
		defer m.mu.Unlock()
		m.forceTake = c.ForceTake
		m.config.MonitorID = c.MonitorID
		m.config.IsPrimary = c.IsPrimary
		log.Info("traybar: received monitor config", "monitor_id", c.MonitorID, "is_primary", c.IsPrimary, "force_take", c.ForceTake)
		return nil

	default:
		return nil
	}
}

func (m *TraybarModule) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	config := m.config
	m.mu.RUnlock()

	if !m.shouldRender(config) {
		log.Info("traybar: skipped render - not visible on this monitor", "monitor_id", config.MonitorID, "is_primary", config.IsPrimary, "show_on", config.ShowOnMonitor)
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
		if lastLogState != stateNoTray {
			log.Info("traybar: no tray host available - showing error indicator")
			m.updateLogState(stateNoTray, 0)
		}
		return m.errorOutput("No Tray")
	}

	owning := trayHost.IsOwning()
	if !owning {
		if lastLogState != stateTrayBusy {
			log.Info("traybar: system tray selection owned by another process", "owning", owning)
			m.updateLogState(stateTrayBusy, 0)
		}
		return m.errorOutput("Tray Busy")
	}

	icons := trayHost.GetIcons()
	if len(icons) == 0 {
		if lastLogState != stateNoIcons {
			log.Info("traybar: tray host active but no icons docked yet")
			m.updateLogState(stateNoIcons, 0)
		}
		return &module.RenderTree{
			Root: &module.Node{
				Type:  module.NodeContainer,
				Style: module.Style{Width: 0},
			},
		}, nil
	}

	if lastLogState != stateHasIcons || lastIconCount != len(icons) {
		log.Info("traybar: rendering icons", "icon_count", len(icons))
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

func (m *TraybarModule) shouldRender(config componentConfig) bool {
	showOn := config.ShowOnMonitor
	if showOn == "" {
		showOn = "primary"
	}

	switch showOn {
	case "all":
		return true
	case "primary":
		return config.IsPrimary
	case "none":
		return false
	default:
		return config.MonitorID == showOn
	}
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
		errColor = shared.MustColorPtrFromHex("#dcdcdcff")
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
	m.mu.Unlock()

	m.tryEnsureTrayHost(ctx)

	log.Info("traybar: started successfully")
	return nil
}

func (m *TraybarModule) tryEnsureTrayHost(ctx context.Context) bool {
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

	th, ownConn, err := m.buildTrayHost(state.host, state.iconSize, state.spacing, state.forceTake)
	if err != nil {
		// Don't back off for transient failures (window not yet available).
		// The window is set after Start() by SetRuntimeWindow, which happens
		// a few milliseconds later. Only apply backoff for real errors.
		if errors.Is(err, errNoWindow) {
			m.clearInitBackoff()
		}
		return false
	}

	if !m.installTrayHost(th, ownConn, state.stopChan) {
		closeTrayResources(th, ownConn)
		return false
	}

	log.Info("traybar: tray host initialized successfully")
	go m.runEventLoop(ctx)
	return true
}

func (m *TraybarModule) clearInitBackoff() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastInitAttempt = time.Time{}
}

func (m *TraybarModule) getTrayInitState() trayInitState {
	m.mu.RLock()
	defer m.mu.RUnlock()

	state := trayInitState{
		host:      m.host,
		iconSize:  m.iconSize,
		spacing:   m.spacing,
		stopChan:  m.stopChan,
		hasTray:   m.trayHost != nil,
		forceTake: m.forceTake,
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

var errNoWindow = errors.New("window is nil")

func (m *TraybarModule) buildTrayHost(host module.ModuleHost, iconSize, spacing int, forceTake bool) (x11tray.Host, *xgb.Conn, error) {
	if host == nil {
		log.Info("traybar: host is nil, skipping tray host init")
		return nil, nil, errors.New("host is nil")
	}

	win := host.GetWindow()
	if win == nil {
		log.Info("traybar: no bar window available yet, deferring tray host init")
		return nil, nil, errNoWindow
	}

	log.Debug("traybar: received window", "window", win, "type", fmt.Sprintf("%T", win))

	barWindow, _, ok := barWindowFromHandle(win)
	if !ok || barWindow == 0 {
		log.Error("traybar: unsupported bar window handle type", "type", fmt.Sprintf("%T", win))
		return nil, nil, errors.New("unsupported bar window handle")
	}

	// Use a dedicated X11 connection for the traybar. Sharing the bar's
	// connection causes a data race on WaitForEvent — the bar's main event
	// loop competes with the traybar's ProcessEvents, and ClientMessage
	// dock requests get consumed by the bar and discarded.
	ownConn, err := newTrayX11ConnFn("")
	if err != nil {
		log.Error("traybar: failed to create X11 connection", "error", err)
		return nil, nil, err
	}
	log.Debug("traybar: dedicated X11 connection established")

	cfg := displayer.TrayConfig{
		Conn:      ownConn,
		Screen:    0,
		BarWindow: barWindow,
		IconSize:  iconSize,
		Spacing:   spacing,
		BarHeight: host.GetBarHeight(),
		ForceTake: forceTake,
	}

	th, err := newTrayHostFn(cfg)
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

func (m *TraybarModule) installTrayHost(th x11tray.Host, ownConn *xgb.Conn, stopChan chan struct{}) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.stopped || m.trayHost != nil || m.stopChan != stopChan {
		return false
	}

	m.trayHost = th
	m.ownConn = ownConn
	return true
}

func closeTrayResources(th x11tray.Host, ownConn *xgb.Conn) {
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

	log.Info("traybar: event loop starting")

	m.mu.RLock()
	trayHost := m.trayHost
	stopChan := m.stopChan
	m.mu.RUnlock()

	if trayHost == nil {
		log.Info("traybar: event loop has no tray host, aborting")
		return
	}

	eventChan := make(chan error, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error("traybar: panic in ProcessEvents goroutine", "panic", r)
			}
		}()
		log.Info("traybar: ProcessEvents started")
		eventChan <- trayHost.ProcessEvents(ctx)
	}()

	for {
		select {
		case <-stopChan:
			log.Info("traybar: event loop stopped via stopChan")
			return
		case <-ctx.Done():
			log.Info("traybar: event loop stopped via context")
			return
		case err := <-eventChan:
			if err != nil {
				if err == context.Canceled || err == context.DeadlineExceeded {
					log.Info("traybar: ProcessEvents exited", "error", err)
					return
				}
				log.Error("traybar: ProcessEvents error", "error", err)
			}
			log.Info("traybar: ProcessEvents returned, event loop exiting")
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

func calculateWidthNoLock(trayHost x11tray.Host, iconSize, spacing int) int {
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

// x11WindowConn is satisfied by x11WindowHandle from the X11 display backend.
type x11WindowConn interface {
	X11Window() xproto.Window
	X11Conn() *xgb.Conn
}

func barWindowFromHandle(win any) (xproto.Window, *xgb.Conn, bool) {
	if xw, ok := win.(x11WindowConn); ok {
		return xw.X11Window(), xw.X11Conn(), true
	}
	switch w := win.(type) {
	case xproto.Window:
		return w, nil, true
	case uintptr:
		return xproto.Window(w), nil, true
	case uint32:
		return xproto.Window(w), nil, true
	case int:
		if w <= 0 {
			return 0, nil, false
		}
		return xproto.Window(w), nil, true
	default:
		return 0, nil, false
	}
}

type Def struct{}

func (Def) ComponentName() string                      { return "traybar" }
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

var Traybar Def
