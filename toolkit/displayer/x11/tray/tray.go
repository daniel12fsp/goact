package x11

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	displayer "toolkit/displayer"
	x11parent "toolkit/displayer/x11"
	"toolkit/log"
)

// ErrSelectionFailed is returned when the system tray selection cannot be acquired.
var ErrSelectionFailed = displayer.ErrSelectionFailed

// ErrAlreadyOwned is returned when another tray manager already owns the selection.
var ErrAlreadyOwned = displayer.ErrAlreadyOwned

// ErrNoX11Connection is returned when no X11 display connection is available.
var ErrNoX11Connection = displayer.ErrNoX11Connection

// TrayConfig is an alias for the displayer TrayConfig.
type TrayConfig = displayer.TrayConfig

// x11conn is the X11 connection interface from the parent package.
type x11conn = x11parent.Conn

// TrayHost manages the freedesktop.org system tray protocol.
type TrayHost struct {
	conn        x11conn
	screen      *xproto.ScreenInfo
	screenNum   int
	barWindow   xproto.Window
	ownerWindow xproto.Window
	atoms       map[string]xproto.Atom

	icons     IconList
	iconSize  int
	spacing   int
	barHeight int
	owning    bool
	xOffset   int
	forceTake bool

	mu       sync.RWMutex
	stopChan chan struct{}
	deadDock map[xproto.Window]int

	// heartbeat is the interval between ProcessEvents alive checks. Default 30s.
	heartbeat time.Duration
	// connFactory, if set, is used instead of NewTrayHost for Connect.
	connFactory ConnFactory
	// logInterval is the interval between icon count log checks in Run. Default 1s.
	logInterval time.Duration
}

const deadDockSuppressAfter = 3

var _ displayer.TrayBackend = (*TrayHost)(nil)

// ConnFactory creates a TrayHost from a TrayConfig. Used to inject test doubles.
type ConnFactory func(cfg displayer.TrayConfig) (*TrayHost, error)

// newTrayHostWithConn creates a TrayHost with a pre-configured connection (for testing).
func newTrayHostWithConn(c x11conn) *TrayHost {
	return &TrayHost{conn: c}
}

// Connect initializes or reconnects the TrayHost using the given configuration.
func (h *TrayHost) Connect(cfg displayer.TrayConfig) error {
	var tray *TrayHost
	var err error
	if h.connFactory != nil {
		tray, err = h.connFactory(cfg)
	} else {
		tray, err = NewTrayHost(cfg)
	}
	if err != nil {
		return err
	}
	h.copyFrom(tray)
	return nil
}

func (h *TrayHost) copyFrom(t *TrayHost) {
	h.conn = t.conn
	h.screen = t.screen
	h.screenNum = t.screenNum
	h.barWindow = t.barWindow
	h.ownerWindow = t.ownerWindow
	h.atoms = t.atoms
	h.icons = t.icons
	h.iconSize = t.iconSize
	h.spacing = t.spacing
	h.barHeight = t.barHeight
	h.owning = t.owning
	h.xOffset = t.xOffset
	h.forceTake = t.forceTake
	h.stopChan = t.stopChan
	h.deadDock = t.deadDock
}

// Start sets the bar window that will host tray icons.
func (h *TrayHost) Start(barWindow xproto.Window) error {
	h.barWindow = barWindow
	return nil
}

// NewTrayHost creates a TrayHost using the given configuration and a real X11 connection.
func NewTrayHost(cfg displayer.TrayConfig) (*TrayHost, error) {
	if cfg.Conn == nil {
		return nil, displayer.ErrNoX11Connection
	}
	if cfg.BarWindow == 0 {
		return nil, errors.New("bar window required")
	}

	conn := newRealTrayConnFromXGB(cfg.Conn)
	return newTrayHostWithConfig(cfg, conn)
}

func newTrayHostWithConfig(cfg displayer.TrayConfig, conn x11conn) (*TrayHost, error) {
	setup := conn.SetupInfo()
	if len(setup.Roots) == 0 {
		return nil, displayer.ErrNoX11Connection
	}

	screenNum := cfg.Screen
	if screenNum < 0 || screenNum >= len(setup.Roots) {
		screenNum = 0
	}

	host := &TrayHost{
		conn:      conn,
		screen:    &setup.Roots[screenNum],
		screenNum: screenNum,
		barWindow: cfg.BarWindow,
		icons:     make(IconList, 0),
		iconSize:  displayer.DefaultIconSize,
		spacing:   displayer.DefaultSpacing,
		barHeight: cfg.BarHeight,
		atoms:     make(map[string]xproto.Atom),
		stopChan:  make(chan struct{}),
		forceTake: cfg.ForceTake,
		deadDock:  make(map[xproto.Window]int),
	}

	if cfg.IconSize > 0 {
		host.iconSize = cfg.IconSize
	}
	if cfg.Spacing > 0 {
		host.spacing = cfg.Spacing
	}
	if host.barHeight <= 0 {
		host.barHeight = host.iconSize * 2
	}

	ownerWindow, err := host.createOwnerWindow(conn)
	if err != nil {
		return nil, err
	}
	host.ownerWindow = ownerWindow

	return host, nil
}

func (h *TrayHost) createOwnerWindow(conn x11conn) (xproto.Window, error) {
	ownerWindow, err := conn.NewWindowID()
	if err != nil {
		return 0, fmt.Errorf("failed to allocate tray owner window id: %w", err)
	}

	err = conn.CreateWindowChecked(
		h.screen.RootDepth,
		ownerWindow,
		h.screen.Root,
		0, 0,
		1, 1,
		0,
		xproto.WindowClassInputOutput,
		h.screen.RootVisual,
		xproto.CwOverrideRedirect,
		[]uint32{1},
	)
	if err == nil {
		err = conn.ChangeWindowAttributesChecked(
			ownerWindow,
			xproto.CwEventMask,
			[]uint32{xproto.EventMaskStructureNotify | xproto.EventMaskPropertyChange | xproto.EventMaskSubstructureNotify},
		)
	}
	if err != nil {
		return 0, fmt.Errorf("failed to create tray owner window: %w", err)
	}

	if err := h.initAtoms(); err != nil {
		if dErr := conn.DestroyWindowChecked(ownerWindow); dErr != nil {
			log.Warn("traybar: failed to destroy owner window during cleanup", "error", dErr, "window", ownerWindow)
		}
		return 0, fmt.Errorf("failed to init atoms: %w", err)
	}

	return ownerWindow, nil
}

// newRealTrayConnFromXGB wraps a raw *xgb.Conn.
func newRealTrayConnFromXGB(raw *xgb.Conn) x11conn {
	return x11parent.NewRealX11Conn(raw)
}

func (h *TrayHost) initAtoms() error {
	atomNames := []string{
		AtomManager,
		AtomXEmbed,
		AtomXEmbedInfo,
		AtomNetSystemTrayOpcode,
		AtomNetSystemTrayMessageData,
		AtomNetSystemTrayOrientation,
		AtomNetSystemTrayColors,
	}

	for _, name := range atomNames {
		atom, err := h.internAtom(name)
		if err != nil {
			return err
		}
		h.atoms[name] = atom
	}

	return nil
}

func (h *TrayHost) internAtom(name string) (xproto.Atom, error) {
	return h.conn.InternAtom(false, name)
}

func (h *TrayHost) getSystemTrayAtom(screenNum int) (xproto.Atom, error) {
	name := fmt.Sprintf(SystemTraySelectionFormat, screenNum)
	return h.internAtom(name)
}

// AcquireSelection attempts to claim the system tray selection.
func (h *TrayHost) AcquireSelection() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	trayAtom, err := h.getSystemTrayAtom(h.screenNum)
	if err != nil {
		return err
	}

	managerAtom := h.atoms[AtomManager]
	if managerAtom == 0 {
		return ErrSelectionFailed
	}

	h.sendManagerMessage(managerAtom, trayAtom)
	h.conn.Sync()

	currentOwner, err := h.conn.GetSelectionOwnerReply(trayAtom)
	if err != nil {
		return fmt.Errorf("failed to get selection owner: %w", err)
	}

	if currentOwner.Owner != 0 && currentOwner.Owner != h.ownerWindow {
		if !h.checkAndForceTake(currentOwner, trayAtom) {
			log.Info("traybar: selection owned by another client", "owner", currentOwner.Owner)
			return ErrAlreadyOwned
		}
	}

	if err := h.conn.SetSelectionOwnerChecked(h.ownerWindow, trayAtom, xproto.TimeCurrentTime); err != nil {
		return ErrSelectionFailed
	}
	h.conn.Sync()

	verify, verr := h.conn.GetSelectionOwnerReply(trayAtom)
	if verr != nil {
		log.Warn("traybar: failed to verify selection owner", "error", verr)
		return ErrSelectionFailed
	}
	if verify.Owner != h.ownerWindow {
		log.Info("traybar: SetSelectionOwner appeared to succeed but selection is still owned by another client", "actual_owner", verify.Owner, "our_window", h.ownerWindow)
		return ErrAlreadyOwned
	}

	h.sendManagerMessage(managerAtom, trayAtom)
	h.conn.Sync()

	h.owning = true
	log.Info("traybar: acquired system tray selection", "owner_window", h.ownerWindow, "bar_window", h.barWindow)
	return nil
}

func (h *TrayHost) pollForSelectionRelease(trayAtom xproto.Atom) bool {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		owner, err := h.conn.GetSelectionOwnerReply(trayAtom)
		if err != nil {
			return false
		}
		if owner.Owner == 0 || owner.Owner == h.ownerWindow {
			log.Debug("traybar: selection released by previous owner")
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return false
}

func (h *TrayHost) checkAndForceTake(owner *xproto.GetSelectionOwnerReply, trayAtom xproto.Atom) bool {
	if h.forceTake || !h.windowExists(owner.Owner) {
		acquired := h.pollForSelectionRelease(trayAtom)
		if !acquired {
			log.Info("traybar: selection still owned by another client after poll", "owner", owner.Owner)
			return false
		}
		return true
	}
	return false
}

func (h *TrayHost) sendManagerMessage(managerAtom, trayAtom xproto.Atom) {
	data := []uint32{
		uint32(xproto.TimeCurrentTime),
		uint32(trayAtom),
		uint32(h.ownerWindow),
		0, 0,
	}

	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: h.screen.Root,
		Type:   managerAtom,
	}
	ev.Data = xproto.ClientMessageDataUnionData32New(data)

	h.conn.SendEvent(
		false,
		h.screen.Root,
		xproto.EventMaskStructureNotify,
		string(ev.Bytes()),
	)
}

// ProcessEvents reads X11 events in a loop until context is cancelled or stopChan closes.
func (h *TrayHost) ProcessEvents(ctx context.Context) error {
	dur := h.heartbeat
	if dur <= 0 {
		dur = 30 * time.Second
	}
	heartbeat := time.NewTicker(dur)
	defer heartbeat.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-h.stopChan:
			return nil
		case <-heartbeat.C:
			log.Debug("traybar: ProcessEvents alive, waiting for events")
		default:
			ev, err := h.conn.WaitForEvent()
			if err != nil {
				return fmt.Errorf("event error: %w", err)
			}
			if ev == nil {
				continue
			}
			h.HandleEvent(ev)
		}
	}
}

// HandleEvent dispatches a raw X11 event to the appropriate handler.
func (h *TrayHost) HandleEvent(ev xgb.Event) {
	switch e := ev.(type) {
	case xproto.ClientMessageEvent:
		h.handleClientMessage(e)
	case xproto.ConfigureRequestEvent:
		h.handleConfigureRequest(e)
	case xproto.ReparentNotifyEvent:
		h.handleReparentNotify(e)
	case xproto.DestroyNotifyEvent:
		h.undockIcon(e.Window)
	case xproto.UnmapNotifyEvent:
		h.handleUnmapNotify(e)
	case xproto.SelectionClearEvent:
		h.handleSelectionClear(e)
	}
}

func (h *TrayHost) handleUnmapNotify(ev xproto.UnmapNotifyEvent) {
	h.mu.RLock()
	idx := h.iconIndexLocked(ev.Window)
	h.mu.RUnlock()
	if idx >= 0 {
		return
	}
}

func (h *TrayHost) handleClientMessage(ev xproto.ClientMessageEvent) {
	h.mu.RLock()
	opcodeAtom := h.atoms[AtomNetSystemTrayOpcode]
	ownerWindow := h.ownerWindow
	h.mu.RUnlock()

	log.Info("traybar: received ClientMessage", "ev_type", ev.Type, "ev_window", ev.Window, "expected_type", opcodeAtom, "expected_window", ownerWindow)

	if ev.Type != opcodeAtom {
		log.Info("traybar: ClientMessage ignored - wrong type", "ev_type", ev.Type, "expected", opcodeAtom)
		return
	}
	if ev.Window != ownerWindow {
		log.Info("traybar: ClientMessage ignored - wrong window", "ev_window", ev.Window, "expected", ownerWindow)
		return
	}

	data := ev.Data.Data32
	if len(data) < 5 {
		log.Info("traybar: ClientMessage ignored - data too short", "data_len", len(data))
		return
	}

	if data[1] != OpcodeRequestDock {
		log.Info("traybar: ClientMessage ignored - not a dock request", "opcode", data[1])
		return
	}

	window := xproto.Window(data[2])
	if window == 0 {
		log.Info("traybar: ClientMessage ignored - zero window")
		return
	}
	log.Info("traybar: dock request received", "icon_window", window)
	h.dockIcon(window)
}

func (h *TrayHost) handleSelectionClear(ev xproto.SelectionClearEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()

	trayAtom, err := h.getSystemTrayAtom(h.screenNum)
	if err != nil {
		return
	}

	if ev.Selection == trayAtom {
		h.owning = false
	}
}

func (h *TrayHost) handleConfigureRequest(ev xproto.ConfigureRequestEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()

	idx := h.iconIndexLocked(ev.Window)
	if idx == -1 {
		return
	}

	x, y := h.calculateIconPosition(idx)
	if err := h.conn.ConfigureWindowChecked(ev.Window,
		xproto.ConfigWindowX|xproto.ConfigWindowY|xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
		[]uint32{safeInt16ToUint32(x), safeInt16ToUint32(y), safeIntToUint32(h.iconSize), safeIntToUint32(h.iconSize)}); err != nil {
		log.Warn("traybar: ConfigureWindow failed", "window", ev.Window, "error", err)
	}
}

func (h *TrayHost) handleReparentNotify(ev xproto.ReparentNotifyEvent) {
	if ev.Parent == h.barWindow {
		return
	}
	h.undockIcon(ev.Window)
}

func (h *TrayHost) dockIcon(window xproto.Window) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.dockIconLocked(window)
}

func (h *TrayHost) dockIconLocked(window xproto.Window) {
	if h.iconIndexLocked(window) >= 0 {
		log.Debug("traybar: icon already tracked, ignoring duplicate dock request", "icon_window", window)
		return
	}

	icon := NewTrayIcon(window)
	x, y := h.calculateIconPosition(len(h.icons))

	if h.conn == nil || h.screen == nil {
		return
	}

	if !h.checkDeadDock(window) {
		return
	}

	log.Debug("traybar: docking icon", "window", window, "bar_window", h.barWindow, "x", x, "y", y, "icon_size", h.iconSize, "bar_height", h.barHeight, "existing_icons", len(h.icons))

	if err := h.conn.ChangeSaveSetChecked(xproto.SetModeInsert, window); err != nil {
		log.Warn("traybar: ChangeSaveSet failed", "window", window, "error", err)
	}
	if err := h.conn.UnmapWindowChecked(window); err != nil {
		log.Warn("traybar: UnmapWindow failed", "window", window, "error", err)
	}

	if err := h.conn.ReparentWindowChecked(window, h.barWindow, x, y); err != nil {
		h.deadDock[window]++
		if h.deadDock[window] <= deadDockSuppressAfter {
			log.Warn("traybar: ReparentWindow failed", "window", window, "bar_window", h.barWindow, "x", x, "y", y, "error", err, "attempt", h.deadDock[window])
		}
		return
	}
	delete(h.deadDock, window)

	if !h.setupDockedIcon(window) {
		return
	}

	h.conn.MapWindow(window)
	h.sendXEmbedMessage(window, XEmbedEmbeddedNotify, 0, uint32(h.barWindow), XEmbedVersion)

	icon.SetEmbedded()
	h.icons = append(h.icons, icon)
	h.repositionIconsLocked()
	log.Info("traybar: icon docked", "icon_window", window, "icon_count", len(h.icons))
}

func (h *TrayHost) checkDeadDock(window xproto.Window) bool {
	attempts := h.deadDock[window]
	nextAttempts, shouldAttemptDock, shouldLogDeadDock, recovered := nextDeadDockState(attempts, h.windowExists(window))
	if shouldAttemptDock {
		if recovered {
			log.Info("traybar: window became queryable again; retrying dock", "window", window, "previous_failures", attempts)
		}
		delete(h.deadDock, window)
		return true
	}
	h.deadDock[window] = nextAttempts
	if shouldLogDeadDock {
		log.Warn("traybar: dock request window not queryable, skipping dock", "window", window, "attempt", nextAttempts)
	}
	return false
}

func (h *TrayHost) setupDockedIcon(window xproto.Window) bool {
	if err := h.conn.ChangeWindowAttributesChecked(
		window,
		xproto.CwOverrideRedirect,
		[]uint32{1},
	); err != nil {
		log.Warn("traybar: ChangeWindowAttributes (override) failed", "window", window, "error", err)
	}
	if err := h.conn.ChangeWindowAttributesChecked(
		window,
		xproto.CwEventMask,
		[]uint32{xproto.EventMaskStructureNotify | xproto.EventMaskPropertyChange},
	); err != nil {
		log.Warn("traybar: ChangeWindowAttributes (event mask) failed", "window", window, "error", err)
	}

	if err := h.conn.ConfigureWindowChecked(window,
		xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
		[]uint32{safeIntToUint32(h.iconSize), safeIntToUint32(h.iconSize)}); err != nil {
		log.Warn("traybar: ConfigureWindow failed", "window", window, "error", err)
		return false
	}
	return true
}

func nextDeadDockState(attempts int, exists bool) (nextAttempts int, shouldAttemptDock bool, shouldLogDeadDock bool, recovered bool) {
	if exists {
		return 0, true, false, attempts > 0
	}

	nextAttempts = attempts + 1
	shouldAttemptDock = false
	shouldLogDeadDock = nextAttempts <= deadDockSuppressAfter
	recovered = false
	return nextAttempts, shouldAttemptDock, shouldLogDeadDock, recovered
}

// SetXOffset sets the horizontal pixel offset for icon positioning.
func (h *TrayHost) SetXOffset(offset int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.xOffset = offset
	h.repositionIconsLocked()
}

// SetSpacing sets the pixel spacing between tray icons.
func (h *TrayHost) SetSpacing(spacing int) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if spacing <= 0 {
		return
	}

	h.spacing = spacing
	h.repositionIconsLocked()
}

// calculateIconPosition returns the X,Y pixel coordinates for an icon at the given index.
func (h *TrayHost) calculateIconPosition(index int) (int16, int16) {
	spacing := h.spacing
	if spacing <= 0 {
		spacing = DefaultSpacing
	}

	x := safeIntToInt16(h.xOffset + index*(h.iconSize+spacing))
	y := safeIntToInt16((h.barHeight - h.iconSize) / 2)

	return x, y
}

func (h *TrayHost) undockIcon(window xproto.Window) {
	h.mu.Lock()
	defer h.mu.Unlock()

	idx := h.iconIndexLocked(window)
	if idx == -1 {
		return
	}

	h.icons = append(h.icons[:idx], h.icons[idx+1:]...)
	h.repositionIconsLocked()
}

func (h *TrayHost) iconIndexLocked(window xproto.Window) int {
	for i, icon := range h.icons {
		if icon.Window == window {
			return i
		}
	}
	return -1
}

func (h *TrayHost) repositionIconsLocked() {
	spacing := h.spacing
	if spacing <= 0 {
		spacing = DefaultSpacing
	}

	for i, icon := range h.icons {
		x := safeIntToInt16(h.xOffset + i*(h.iconSize+spacing))
		y := safeIntToInt16((h.barHeight - h.iconSize) / 2)

		if err := h.conn.ConfigureWindowChecked(icon.Window,
			xproto.ConfigWindowX|xproto.ConfigWindowY,
			[]uint32{safeInt16ToUint32(x), safeInt16ToUint32(y)}); err != nil {
			log.Warn("traybar: reposition ConfigureWindow failed", "window", icon.Window, "error", err)
		}
	}
}

func (h *TrayHost) sendXEmbedMessage(window xproto.Window, opcode, detail, data1, data2 uint32) {
	xembedAtom := h.atoms[AtomXEmbed]
	if xembedAtom == 0 {
		return
	}

	data := []uint32{
		uint32(xproto.TimeCurrentTime),
		opcode,
		detail,
		data1,
		data2,
	}

	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: window,
		Type:   xembedAtom,
	}
	ev.Data = xproto.ClientMessageDataUnionData32New(data)

	h.conn.SendEvent(false, window, xproto.EventMaskNoEvent, string(ev.Bytes()))
}

// GetIcons returns the current list of visible tray icons.
func (h *TrayHost) GetIcons() []displayer.TrayIcon {
	h.mu.RLock()
	defer h.mu.RUnlock()

	result := make([]displayer.TrayIcon, 0, len(h.icons))
	for _, icon := range h.icons {
		if icon.IsVisible() {
			result = append(result, *icon.ToDisplay())
		}
	}
	return result
}

// SetIcons replaces the tray icon list and repositions accordingly.
func (h *TrayHost) SetIcons(icons []displayer.TrayIcon) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.icons = FromDisplay(icons)
	h.repositionIconsLocked()
}

// GetIconCount returns the number of tracked tray icons.
func (h *TrayHost) GetIconCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.icons)
}

// IsOwning returns true if this host currently owns the system tray selection.
func (h *TrayHost) IsOwning() bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.owning
}

// Close releases the system tray selection and destroys resources.
func (h *TrayHost) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.stopChan == nil {
		return nil
	}

	close(h.stopChan)
	h.stopChan = nil

	h.undockAllIconsLocked()

	h.conn.Sync()

	trayAtom, err := h.getSystemTrayAtom(h.screenNum)
	if err == nil {
		currentOwner, ownerErr := h.conn.GetSelectionOwnerReply(trayAtom)
		if ownerErr == nil && currentOwner.Owner == h.ownerWindow {
			if sErr := h.conn.SetSelectionOwnerChecked(0, trayAtom, xproto.TimeCurrentTime); sErr != nil {
				log.Warn("traybar: SetSelectionOwner failed on close", "error", sErr)
			}
			h.conn.Sync()
		}
	}

	if h.ownerWindow != 0 {
		if dErr := h.conn.DestroyWindowChecked(h.ownerWindow); dErr != nil {
			log.Warn("traybar: DestroyWindow failed on close", "error", dErr, "window", h.ownerWindow)
		}
		h.ownerWindow = 0
	}

	h.icons = nil
	h.owning = false
	return nil
}

func (h *TrayHost) undockAllIconsLocked() {
	if h.conn == nil || h.screen == nil {
		return
	}

	for _, icon := range h.icons {
		if icon == nil || icon.Window == 0 {
			continue
		}

		if err := h.conn.ChangeSaveSetChecked(xproto.SetModeDelete, icon.Window); err != nil {
			log.Warn("traybar: ChangeSaveSet (delete) failed", "window", icon.Window, "error", err)
		}
		if err := h.conn.ReparentWindowChecked(icon.Window, h.screen.Root, 0, 0); err != nil {
			log.Warn("traybar: ReparentWindow (undock) failed", "window", icon.Window, "error", err)
		}
		if err := h.conn.MapWindowChecked(icon.Window); err != nil {
			log.Warn("traybar: MapWindow (undock) failed", "window", icon.Window, "error", err)
		}
		log.Debug("traybar: undocked icon on close", "icon_window", icon.Window)
	}

	h.conn.Sync()
}

// Run starts the tray event loop and a logging goroutine.
func (h *TrayHost) Run(ctx context.Context) error {
	logDur := h.logInterval
	if logDur <= 0 {
		logDur = 1 * time.Second
	}
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-h.stopChan:
				return
			case <-time.After(logDur):
				if iconCount := h.GetIconCount(); iconCount > 0 {
					log.Debug("traybar: icons docked", "count", iconCount)
				}
			}
		}
	}()

	return h.ProcessEvents(ctx)
}

func safeInt16ToUint32(v int16) uint32 {
	return uint32(int32(v))
}

func safeIntToUint32(v int) uint32 {
	if v < 0 {
		return 0
	}
	return uint32(v)
}

func safeIntToInt16(v int) int16 {
	if v < math.MinInt16 {
		return math.MinInt16
	}
	if v > math.MaxInt16 {
		return math.MaxInt16
	}
	return int16(v)
}

func (h *TrayHost) windowExists(window xproto.Window) bool {
	if window == 0 {
		return false
	}
	_, err := h.conn.GetWindowAttributesReply(window)
	return err == nil
}
