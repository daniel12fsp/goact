package x11

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	displayer "ui_toolkit/displayer"
	"ui_toolkit/log"
)

var ErrSelectionFailed = displayer.ErrSelectionFailed
var ErrAlreadyOwned = displayer.ErrAlreadyOwned
var ErrNoX11Connection = displayer.ErrNoX11Connection

// TrayConfig is an alias for the displayer TrayConfig so tests in this
// package can construct config values without importing displayer.
type TrayConfig = displayer.TrayConfig

type TrayHost struct {
	conn        *xgb.Conn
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
}

const deadDockSuppressAfter = 3

var _ displayer.TrayBackend = (*TrayHost)(nil)

func (h *TrayHost) Connect(cfg displayer.TrayConfig) error {
	tray, err := NewTrayHost(cfg)
	if err != nil {
		return err
	}
	*h = *tray
	return nil
}

func (h *TrayHost) Start(barWindow xproto.Window) error {
	h.barWindow = barWindow
	return nil
}

func NewTrayHost(cfg displayer.TrayConfig) (*TrayHost, error) {
	if cfg.Conn == nil {
		return nil, displayer.ErrNoX11Connection
	}
	if cfg.BarWindow == 0 {
		return nil, errors.New("bar window required")
	}

	setup := xproto.Setup(cfg.Conn)
	if len(setup.Roots) == 0 {
		return nil, displayer.ErrNoX11Connection
	}

	screenNum := cfg.Screen
	if screenNum < 0 || screenNum >= len(setup.Roots) {
		screenNum = 0
	}

	host := &TrayHost{
		conn:      cfg.Conn,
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

	ownerWindow, err := xproto.NewWindowId(cfg.Conn)
	if err != nil {
		return nil, fmt.Errorf("failed to allocate tray owner window id: %w", err)
	}

	err = xproto.CreateWindowChecked(
		cfg.Conn,
		host.screen.RootDepth,
		ownerWindow,
		host.screen.Root,
		0, 0,
		1, 1,
		0,
		xproto.WindowClassInputOutput,
		host.screen.RootVisual,
		xproto.CwOverrideRedirect,
		[]uint32{1},
	).Check()
	if err == nil {
		err = xproto.ChangeWindowAttributesChecked(
			cfg.Conn,
			ownerWindow,
			xproto.CwEventMask,
			[]uint32{xproto.EventMaskStructureNotify | xproto.EventMaskPropertyChange | xproto.EventMaskSubstructureNotify},
		).Check()
	}
	if err != nil {
		return nil, fmt.Errorf("failed to create tray owner window: %w", err)
	}
	host.ownerWindow = ownerWindow

	if err := host.initAtoms(); err != nil {
		_ = xproto.DestroyWindowChecked(cfg.Conn, ownerWindow).Check()
		return nil, fmt.Errorf("failed to init atoms: %w", err)
	}

	return host, nil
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
	reply, err := xproto.InternAtom(h.conn, false, uint16(len(name)), name).Reply()
	if err != nil {
		return 0, fmt.Errorf("failed to intern atom %s: %w", name, err)
	}
	return reply.Atom, nil
}

func (h *TrayHost) getSystemTrayAtom(screenNum int) (xproto.Atom, error) {
	name := fmt.Sprintf(SystemTraySelectionFormat, screenNum)
	return h.internAtom(name)
}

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

	// Announce our intent to become the system tray BEFORE attempting
	// to acquire the selection. Well-behaved tray apps listen for
	// MANAGER on the root window and release the selection on receipt.
	h.sendManagerMessage(managerAtom, trayAtom)
	h.conn.Sync()

	currentOwner, err := xproto.GetSelectionOwner(h.conn, trayAtom).Reply()
	if err != nil {
		return fmt.Errorf("failed to get selection owner: %w", err)
	}

	if currentOwner.Owner != 0 && currentOwner.Owner != h.ownerWindow {
		// Another client owns the selection. X11 SetSelectionOwner
		// from a non-owning client is silently rejected by the X
		// server; we cannot force-take it. The MANAGER message we
		// sent above should prompt well-behaved apps to release.
		// Poll briefly in case the owner is about to release.
		if h.forceTake || !h.windowExists(currentOwner.Owner) {
			acquired := h.pollForSelectionRelease(trayAtom)
			if !acquired {
				log.Info("traybar: selection still owned by another client after poll", "owner", currentOwner.Owner)
				return ErrAlreadyOwned
			}
		} else {
			log.Info("traybar: selection owned by another client", "owner", currentOwner.Owner)
			return ErrAlreadyOwned
		}
	}

	if err := xproto.SetSelectionOwnerChecked(
		h.conn,
		h.ownerWindow,
		trayAtom,
		xproto.TimeCurrentTime,
	).Check(); err != nil {
		return ErrSelectionFailed
	}
	h.conn.Sync()

	// Verify we actually own the selection. SetSelectionOwner.Check()
	// only validates protocol-level correctness (valid window/atom);
	// the X server may silently reject ownership changes from a
	// non-owning client. GetSelectionOwner is a round-trip that
	// returns the authoritative server state.
	verify, _ := xproto.GetSelectionOwner(h.conn, trayAtom).Reply()
	if verify.Owner != h.ownerWindow {
		log.Info("traybar: SetSelectionOwner appeared to succeed but selection is still owned by another client", "actual_owner", verify.Owner, "our_window", h.ownerWindow)
		return ErrAlreadyOwned
	}

	// Broadcast MANAGER again after ownership is confirmed. Some clients only
	// react to MANAGER as a post-acquisition announcement and re-dock only
	// after they observe the new confirmed owner.
	h.sendManagerMessage(managerAtom, trayAtom)
	h.conn.Sync()

	h.owning = true
	log.Info("traybar: acquired system tray selection", "owner_window", h.ownerWindow, "bar_window", h.barWindow)
	return nil
}

// pollForSelectionRelease polls GetSelectionOwner until the selection is
// free (owner 0 or our window). Returns true if acquired, false on timeout.
func (h *TrayHost) pollForSelectionRelease(trayAtom xproto.Atom) bool {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		owner, err := xproto.GetSelectionOwner(h.conn, trayAtom).Reply()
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

	xproto.SendEvent(
		h.conn,
		false,
		h.screen.Root,
		xproto.EventMaskStructureNotify,
		string(ev.Bytes()),
	)
}

func (h *TrayHost) ProcessEvents(ctx context.Context) error {
	heartbeat := time.NewTicker(30 * time.Second)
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
	// Ignore transient UnmapNotify events produced during docking.
	// We explicitly unmap before reparent/map, and treating that as
	// an undock causes icons to disappear immediately.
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
	_ = xproto.ConfigureWindowChecked(h.conn, ev.Window,
		xproto.ConfigWindowX|xproto.ConfigWindowY|xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
		[]uint32{signed16ToUint32(x), signed16ToUint32(y), uint32(h.iconSize), uint32(h.iconSize)}).Check()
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

	// Verify the icon window exists before attempting to reparent.
	// If the client destroyed and recreated the window between dock
	// requests, the old window ID may be invalid.
	if h.conn == nil || h.screen == nil {
		return
	}

	attempts := h.deadDock[window]
	nextAttempts, shouldAttemptDock, shouldLogDeadDock, recovered := nextDeadDockState(attempts, h.windowExists(window))
	if shouldAttemptDock {
		if recovered {
			log.Info("traybar: window became queryable again; retrying dock", "window", window, "previous_failures", attempts)
		}
		delete(h.deadDock, window)
	} else {
		h.deadDock[window] = nextAttempts
		if shouldLogDeadDock {
			log.Warn("traybar: dock request window not queryable, skipping dock", "window", window, "attempt", nextAttempts)
		}
		return
	}

	log.Debug("traybar: docking icon", "window", window, "bar_window", h.barWindow, "x", x, "y", y, "icon_size", h.iconSize, "bar_height", h.barHeight, "existing_icons", len(h.icons))

	// Put the client icon in our save-set so if the bar process dies
	// (e.g. SIGKILL/restart), X re-parents the icon back to root instead
	// of destroying it with the bar window.
	_ = xproto.ChangeSaveSetChecked(h.conn, xproto.SetModeInsert, window).Check()

	_ = xproto.UnmapWindowChecked(h.conn, window).Check()

	if err := xproto.ReparentWindowChecked(h.conn, window, h.barWindow, x, y).Check(); err != nil {
		h.deadDock[window]++
		if h.deadDock[window] <= deadDockSuppressAfter {
			log.Warn("traybar: ReparentWindow failed", "window", window, "bar_window", h.barWindow, "x", x, "y", y, "error", err, "attempt", h.deadDock[window])
		}
		return
	}
	delete(h.deadDock, window)

	_ = xproto.ChangeWindowAttributesChecked(
		h.conn,
		window,
		xproto.CwOverrideRedirect,
		[]uint32{1},
	).Check()
	_ = xproto.ChangeWindowAttributesChecked(
		h.conn,
		window,
		xproto.CwEventMask,
		[]uint32{xproto.EventMaskStructureNotify | xproto.EventMaskPropertyChange},
	).Check()

	if err := xproto.ConfigureWindowChecked(h.conn, window,
		xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
		[]uint32{uint32(h.iconSize), uint32(h.iconSize)}).Check(); err != nil {
		log.Warn("traybar: ConfigureWindow failed", "window", window, "error", err)
		return
	}

	xproto.MapWindow(h.conn, window)
	h.sendXEmbedMessage(window, XEmbedEmbeddedNotify, 0, uint32(h.barWindow), XEmbedVersion)

	icon.SetEmbedded()
	h.icons = append(h.icons, icon)
	h.repositionIconsLocked()
	log.Info("traybar: icon docked", "icon_window", window, "icon_count", len(h.icons))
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

func (h *TrayHost) SetXOffset(offset int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.xOffset = offset
	h.repositionIconsLocked()
}

func (h *TrayHost) SetSpacing(spacing int) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if spacing <= 0 {
		return
	}

	h.spacing = spacing
	h.repositionIconsLocked()
}

func (h *TrayHost) calculateIconPosition(index int) (int16, int16) {
	spacing := h.spacing
	if spacing <= 0 {
		spacing = DefaultSpacing
	}

	x := int16(h.xOffset + index*(int(h.iconSize)+spacing))
	y := int16((h.barHeight - h.iconSize) / 2)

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
		x := int16(h.xOffset + i*(int(h.iconSize)+spacing))
		y := int16((h.barHeight - h.iconSize) / 2)

		_ = xproto.ConfigureWindowChecked(h.conn, icon.Window,
			xproto.ConfigWindowX|xproto.ConfigWindowY,
			[]uint32{signed16ToUint32(x), signed16ToUint32(y)}).Check()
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

	xproto.SendEvent(h.conn, false, window, xproto.EventMaskNoEvent, string(ev.Bytes()))
}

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

func (h *TrayHost) SetIcons(icons []displayer.TrayIcon) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.icons = FromDisplay(icons)
	h.repositionIconsLocked()
}

func (h *TrayHost) GetIconCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.icons)
}

func (h *TrayHost) IsOwning() bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.owning
}

func (h *TrayHost) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.stopChan == nil {
		return nil
	}

	close(h.stopChan)
	h.stopChan = nil

	h.undockAllIconsLocked()

	// Ensure all reparent/map requests are flushed to the X server
	// before the connection is closed. Without this, tray icon windows
	// may remain children of the bar window and get destroyed when the
	// bar window is destroyed, preventing clients from re-docking.
	h.conn.Sync()

	trayAtom, err := h.getSystemTrayAtom(h.screenNum)
	if err == nil {
		currentOwner, ownerErr := xproto.GetSelectionOwner(h.conn, trayAtom).Reply()
		if ownerErr == nil && currentOwner.Owner == h.ownerWindow {
			_ = xproto.SetSelectionOwnerChecked(h.conn, 0, trayAtom, xproto.TimeCurrentTime).Check()
			// Ensure selection release is flushed so the next instance
			// can immediately acquire it without seeing a stale owner.
			h.conn.Sync()
		}
	}

	if h.ownerWindow != 0 {
		_ = xproto.DestroyWindowChecked(h.conn, h.ownerWindow).Check()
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

		_ = xproto.ChangeSaveSetChecked(h.conn, xproto.SetModeDelete, icon.Window).Check()
		_ = xproto.ReparentWindowChecked(h.conn, icon.Window, h.screen.Root, 0, 0).Check()
		_ = xproto.MapWindowChecked(h.conn, icon.Window).Check()
		log.Debug("traybar: undocked icon on close", "icon_window", icon.Window)
	}

	// Immediately flush all reparent/map requests so clients
	// detect they are no longer embedded before the connection closes.
	h.conn.Sync()
}

func (h *TrayHost) Run(ctx context.Context) error {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-h.stopChan:
				return
			case <-time.After(1 * time.Second):
				if iconCount := h.GetIconCount(); iconCount > 0 {
					log.Debug("traybar: icons docked", "count", iconCount)
				}
			}
		}
	}()

	return h.ProcessEvents(ctx)
}

func signed16ToUint32(v int16) uint32 {
	return uint32(int32(v))
}

func (h *TrayHost) windowExists(window xproto.Window) bool {
	if window == 0 {
		return false
	}
	_, err := xproto.GetWindowAttributes(h.conn, window).Reply()
	return err == nil
}
