package traybar

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	module "bar/components"
	"bar/components/shared"
	displayer "toolkit/displayer"
	x11tray "toolkit/displayer/x11/tray"
	"toolkit/log"
	"toolkit/tray"
	"toolkit/tray/xembed"
	uicomponent "toolkit/ui/components"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

const showOnPrimary = "primary"

// Module renders the system tray area in the bar.
type Module struct {
	backend          tray.Host
	host             module.Host
	trayHost         x11tray.Host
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
	forceTake        bool
	config           componentConfig
}

type trayInitState struct {
	host       module.Host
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
	newTrayHostFn    = func(cfg displayer.TrayConfig) (trayHostAccessor, error) { return x11tray.NewTrayHost(cfg) }
)

// New retains the legacy XEmbed constructor for callers that manage X11 windows.
// The declarative Traybar component selects its transport for the build backend.
func New() module.Component {
	return NewWithBackend(nil)
}

// NewWithBackend injects a portable tray host. A nil host selects native XEmbed.
func NewWithBackend(backend tray.Host) module.Component {
	defaults := defaultConfig()
	return &Module{
		backend:          backend,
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

// Configure applies configuration (component or monitor) to the Module.
func (m *Module) Configure(cfg interface{}) error {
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
			m.config.ShowOnMonitor = showOnPrimary
		}
		return nil

	case MonitorConfig:
		m.mu.Lock()
		defer m.mu.Unlock()
		m.forceTake = c.ForceTake
		m.config.MonitorID = c.MonitorID
		m.config.IsPrimary = c.IsPrimary
		if c.ShowOnMonitor != "" {
			m.config.ShowOnMonitor = c.ShowOnMonitor
		}
		log.Info("traybar: received monitor config", "monitor_id", c.MonitorID, "is_primary", c.IsPrimary, "force_take", c.ForceTake)
		return nil

	default:
		return nil
	}
}

// Render produces the traybar render tree.
func (m *Module) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	config := m.config
	m.mu.RUnlock()

	if !m.shouldRender(config) {
		log.Info("traybar: skipped render - not visible on this monitor", "monitor_id", config.MonitorID, "is_primary", config.IsPrimary, "show_on", config.ShowOnMonitor)
		return nil, nil
	}

	if m.backend != nil {
		return m.renderBackend(), nil
	}

	trayHost, iconSize, padding, segment, spacing := m.loadRenderState()
	trayHost = m.resolveTrayHost(ctx, trayHost)

	if trayHost == nil {
		return m.renderNoTray()
	}
	if !trayHost.IsOwning() {
		return m.renderTrayBusy()
	}

	icons := trayHost.GetIcons()
	if len(icons) == 0 {
		return m.renderNoIcons()
	}

	m.updateRenderLogging(len(icons))
	return m.renderIcons(icons, iconSize, spacing, padding, segment), nil
}

func (m *Module) loadRenderState() (trayHost x11tray.Host, iconSize int, padding [4]int, segment shared.SegmentConfig, spacing int) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.trayHost, m.iconSize, m.padding, m.segment, m.spacing
}

func (m *Module) resolveTrayHost(ctx context.Context, trayHost x11tray.Host) x11tray.Host {
	if trayHost != nil {
		if trayHost.IsOwning() {
			return trayHost
		}
		log.Info("traybar: tray host lost ownership, tearing down for re-init")
		m.tearDownTrayHostLocked(trayHost)
		trayHost = nil
	}
	if m.tryEnsureTrayHost(ctx) {
		m.mu.RLock()
		th := m.trayHost
		m.mu.RUnlock()
		return th
	}
	return nil
}

func (m *Module) renderNoTray() (*module.RenderTree, error) {
	m.updateLogStateIfChanged(stateNoTray)
	log.Debug("traybar: no tray host available - showing error indicator")
	return m.errorOutput("No Tray")
}

func (m *Module) renderTrayBusy() (*module.RenderTree, error) {
	m.updateLogStateIfChanged(stateTrayBusy)
	log.Info("traybar: system tray selection owned by another process")
	return m.errorOutput("Tray Busy")
}

func (m *Module) renderNoIcons() (*module.RenderTree, error) {
	m.updateLogStateIfChanged(stateNoIcons)
	log.Debug("traybar: tray host active but no icons docked yet")
	return &module.RenderTree{
		Root: &module.Node{Type: module.NodeContainer, Style: module.Style{Width: 0}},
	}, nil
}

func (m *Module) updateLogStateIfChanged(newState string) {
	m.mu.RLock()
	last := m.lastLogState
	m.mu.RUnlock()
	if last != newState {
		m.updateLogState(newState, 0)
	}
}

func (m *Module) updateRenderLogging(iconCount int) {
	m.mu.RLock()
	lastState := m.lastLogState
	lastCount := m.lastIconCount
	onChange := m.onIconChange
	m.mu.RUnlock()

	if lastState != stateHasIcons || lastCount != iconCount {
		log.Info("traybar: rendering icons", "icon_count", iconCount)
		m.updateLogState(stateHasIcons, iconCount)
	}

	if onChange != nil {
		onChange(iconCount)
	}
}

func (m *Module) renderIcons(icons []displayer.TrayIcon, iconSize, spacing int, padding [4]int, segment shared.SegmentConfig) *module.RenderTree {
	children := make([]*module.Node, len(icons))
	for i, icon := range icons {
		children[i] = &module.Node{
			Type:     module.NodeImage,
			Text:     icon.Name,
			ImageAlt: icon.Name,
			Style:    module.Style{Width: iconSize},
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
	}
}

func (m *Module) shouldRender(config componentConfig) bool {
	showOn := config.ShowOnMonitor
	if showOn == "" {
		showOn = showOnPrimary
	}

	switch showOn {
	case "all":
		return true
	case showOnPrimary:
		return config.IsPrimary
	case "none":
		return false
	default:
		return config.MonitorID == showOn
	}
}

func (m *Module) errorOutput(msg string) (*module.RenderTree, error) {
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

// Start initializes the traybar and begins the tray host.
func (m *Module) Start(ctx context.Context, host module.Host) error {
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

	if m.backend != nil {
		if err := m.backend.Start(ctx); err != nil {
			log.Error("traybar: start backend", "error", err)
			return fmt.Errorf("bar/traybar: start backend: %w", err)
		}
	} else {
		m.tryEnsureTrayHost(ctx)
	}

	log.Info("traybar: started successfully")
	return nil
}

func (m *Module) tryEnsureTrayHost(ctx context.Context) bool {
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

	// Step 1: build tray host and install it (sets m.trayHost) BEFORE
	// acquiring the selection. AcquireSelection sends MANAGER messages
	// that trigger dock requests. m.trayHost must be non-nil and the
	// event handler registered before that happens.
	th, ownConn, err := m.buildTrayHost(state.host, state.iconSize, state.spacing, state.forceTake)
	if err != nil {
		if errors.Is(err, errNoWindow) {
			m.clearInitBackoff()
		}
		return false
	}

	if !m.installTrayHost(th, ownConn, state.stopChan) {
		closeTrayResources(th, ownConn)
		return false
	}

	// Step 2: register event handler on the bar window.
	if win := state.host.GetWindow(); win != nil {
		if registrar, ok := win.(X11EventRegistrar); ok {
			registrar.RegisterTrayEventHandler(m.HandleTrayEvent)
		}
	}

	// Step 3: now acquire the selection. Clients see the MANAGER
	// message and send dock requests — handler + trayHost are ready.
	if err := xembed.New(th).Start(ctx); err != nil {
		log.Error("traybar: failed to acquire selection", "error", err)
		m.tearDownTrayHostLocked(th)
		return false
	}

	log.Info("traybar: tray host initialized successfully")
	return true
}

func (m *Module) clearInitBackoff() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastInitAttempt = time.Time{}
}

func (m *Module) getTrayInitState() trayInitState {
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

func (m *Module) beginTrayInitAttempt() bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.trayHost != nil || m.stopped {
		return false
	}

	m.lastInitAttempt = time.Now()
	return true
}

var errNoWindow = errors.New("window is nil")

func (m *Module) buildTrayHost(host module.Host, iconSize, spacing int, forceTake bool) (trayHostAccessor, *xgb.Conn, error) {
	if host == nil {
		log.Info("traybar: host is nil, skipping tray host init")
		return nil, nil, errors.New("host is nil")
	}
	win := host.GetWindow()
	if win == nil {
		log.Info("traybar: no bar window available yet, deferring tray host init")
		return nil, nil, errNoWindow
	}

	barWindow, conn, ownConn, err := resolveTraybarX11Conn(win)
	if err != nil {
		return nil, nil, err
	}

	th, err := newTrayHostFn(displayer.TrayConfig{
		Conn:      conn,
		Screen:    0,
		BarWindow: barWindow,
		IconSize:  iconSize,
		Spacing:   spacing,
		BarHeight: host.GetBarHeight(),
		ForceTake: forceTake,
	})
	if err != nil {
		log.Error("traybar: failed to create tray host", "error", err)
		if ownConn != nil {
			ownConn.Close()
		}
		return nil, nil, fmt.Errorf("create tray host: %w", err)
	}

	log.Debug("traybar: tray host created", "barWindow", barWindow, "iconSize", iconSize, "spacing", spacing)
	return th, ownConn, nil
}

func (m *Module) installTrayHost(th x11tray.Host, ownConn *xgb.Conn, stopChan chan struct{}) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.stopped || m.trayHost != nil || m.stopChan != stopChan {
		return false
	}

	m.trayHost = th
	m.ownConn = ownConn
	return true
}

var closeX11ConnFn = func(conn *xgb.Conn) { conn.Close() }

func closeTrayResources(th x11tray.Host, ownConn *xgb.Conn) {
	if th != nil {
		if err := th.Close(); err != nil {
			log.Debug("traybar: close tray resources", "error", err)
		}
	}
	if ownConn != nil {
		closeX11ConnFn(ownConn)
	}
}

func (m *Module) runEventLoop(ctx context.Context) { _ = ctx }

// HandleTrayEvent processes an X11 tray event.
func (m *Module) HandleTrayEvent(ev xgb.Event) bool {
	m.mu.RLock()
	trayHost := m.trayHost
	m.mu.RUnlock()
	if trayHost == nil {
		return false
	}

	switch ev.(type) {
	case xproto.ClientMessageEvent,
		xproto.ConfigureRequestEvent,
		xproto.ReparentNotifyEvent,
		xproto.DestroyNotifyEvent,
		xproto.UnmapNotifyEvent,
		xproto.SelectionClearEvent:
	default:
		return false
	}

	handler, ok := trayHost.(interface{ HandleEvent(xgb.Event) })
	if !ok {
		return false
	}
	handler.HandleEvent(ev)

	// On SelectionClear, tear down the stale host immediately so the next
	// Render will re-create it rather than waiting for Render to detect
	// the ownership loss.
	if _, isClear := ev.(xproto.SelectionClearEvent); isClear {
		m.tearDownTrayHostLocked(trayHost)
	}

	return true
}

// tearDownTrayHostLocked closes the given tray host and clears the module's
// host/connection references if they still match. Must be called without
// holding the write lock on Module.mu.
func (m *Module) tearDownTrayHostLocked(th x11tray.Host) {
	m.mu.Lock()
	if m.trayHost != th {
		m.mu.Unlock()
		return
	}
	ownConn := m.ownConn
	m.trayHost = nil
	m.ownConn = nil
	m.mu.Unlock()

	if err := th.Close(); err != nil {
		log.Debug("traybar: close tray host during teardown", "error", err)
	}
	if ownConn != nil {
		closeX11ConnFn(ownConn)
	}
}

// Stop shuts down the traybar and releases tray resources.
func (m *Module) Stop() error {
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
	m.lastInitAttempt = time.Time{}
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
		closeX11ConnFn(ownConn)
	}

	if m.backend != nil {
		if err := m.backend.Close(); err != nil {
			log.Error("traybar: close backend", "error", err)
			return fmt.Errorf("bar/traybar: close backend: %w", err)
		}
	}
	log.Info("traybar: module stopped")
	return nil
}

// SetIconSize updates the tray icon size.
func (m *Module) SetIconSize(size int) {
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

// SetSpacing updates the spacing between tray icons.
func (m *Module) SetSpacing(spacing int) {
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
	if positioned, ok := m.backend.(tray.PositionedHost); ok && spacing > 0 {
		positioned.SetSpacing(spacing)
	}
	if h != nil && spacing > 0 {
		h.SetSpacing(spacing)
	}
}

// SetXOffset sets the horizontal offset for tray positioning.
func (m *Module) SetXOffset(offset int) {
	m.mu.RLock()
	h := m.trayHost
	m.mu.RUnlock()

	if positioned, ok := m.backend.(tray.PositionedHost); ok {
		positioned.SetXOffset(offset)
	}
	if h != nil {
		h.SetXOffset(offset)
	}
}

// HandleEvent processes UI events for the Module.
func (m *Module) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	if m.backend == nil || ev.Type != module.UIEventButtonPress || ev.Payload == "" {
		return false
	}
	if err := m.backend.Activate(ctx, ev.Payload, ev.X, ev.Y); err != nil {
		log.Error("traybar: activate item", "error", err)
	}
	return true
}

// CalculateWidth computes the total width needed for tray icons.
func (m *Module) CalculateWidth() int {
	if m.backend != nil {
		m.mu.RLock()
		size, spacing := m.iconSize, m.spacing
		m.mu.RUnlock()
		return calculateWidthForCount(len(m.backend.Items()), size, spacing)
	}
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

func (m *Module) updateLogState(state string, iconCount int) {
	m.mu.Lock()
	m.lastLogState = state
	m.lastIconCount = iconCount
	m.mu.Unlock()
}

// SetOnIconChange registers a callback for icon count changes.
func (m *Module) SetOnIconChange(fn func(int)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onIconChange = fn
}

func (m *Module) notifyIconChange(count int) {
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
		if w <= 0 || w > math.MaxUint32 {
			return 0, nil, false
		}
		return xproto.Window(uint32(w)), nil, true
	default:
		return 0, nil, false
	}
}

// Def is the component definition for the traybar module, used for
// auto-registration.
type Def struct{}

// ComponentName returns the name of the traybar component.
func (Def) ComponentName() string { return "traybar" }

// NewComponent creates a new Module instance.
func (Def) NewComponent() uicomponent.RuntimeComponent { return NewWithBackend(defaultBackend()) }

// Traybar is the singleton component definition for auto-registration.
var Traybar Def

func resolveTraybarX11Conn(win interface{}) (barWindow xproto.Window, conn, ownConn *xgb.Conn, err error) {
	log.Debug("traybar: received window", "window", win, "type", fmt.Sprintf("%T", win))

	var ok bool
	barWindow, conn, ok = barWindowFromHandle(win)
	if !ok || barWindow == 0 {
		err = errors.New("unsupported bar window handle")
		log.Error("traybar: unsupported bar window handle type", "type", fmt.Sprintf("%T", win))
		return
	}
	if conn == nil {
		log.Warn("traybar: bar window handle missing X11 connection, falling back to dedicated connection")
		conn, err = newTrayX11ConnFn("")
		if err != nil {
			log.Error("traybar: failed to create fallback X11 connection", "error", err)
			return
		}
		ownConn = conn
	}
	return
}
