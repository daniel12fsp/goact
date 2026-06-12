//go:build !nox11

package tray

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"sync"
	"time"

	xgb "github.com/BurntSushi/xgb"
	"github.com/BurntSushi/xgb/xproto"

	"toolkit/core"
)

// Sentinel errors for tray operations.
var (
	ErrAlreadyStarted  = errors.New("tray host already started")
	ErrNotStarted      = errors.New("tray host not started")
	ErrSelectionFailed = errors.New("failed to acquire system tray selection")
	ErrSelectionOwned  = errors.New("system tray selection owned by another process")
	ErrNoX11Display    = errors.New("no X11 display available")
	ErrNoX11Connection = errors.New("tray X11 connection not initialized")
	ErrInvalidWindowID = errors.New("invalid bar window ID")
)

// Host implements core.TrayService using the freedesktop.org system tray
// protocol over an independent X11 connection.
type Host struct {
	mu sync.RWMutex

	conn      *xgb.Conn
	screen    *xproto.ScreenInfo
	screenNum int

	barWindow   xproto.Window
	ownerWindow xproto.Window

	atoms    map[string]xproto.Atom
	trayAtom xproto.Atom

	icons     iconList
	iconSize  int
	spacing   int
	barHeight int

	owning  bool
	started bool

	// stopChan and doneChan coordinate shutdown of the event loop.
	stopChan chan struct{}
	doneChan chan struct{}
	cancel   context.CancelFunc

	deadDock map[xproto.Window]int

	diagnostics bool
}

// NewHost creates a new tray host. Call Start() to initialize.
func NewHost(iconSize, spacing, barHeight int) *Host {
	if iconSize <= 0 {
		iconSize = DefaultIconSize
	}
	if spacing < 0 {
		spacing = DefaultSpacing
	}
	if barHeight <= 0 {
		barHeight = iconSize * 2
	}
	return &Host{
		iconSize:  iconSize,
		spacing:   spacing,
		barHeight: barHeight,
		stopChan:  make(chan struct{}),
		doneChan:  make(chan struct{}),
		deadDock:  make(map[xproto.Window]int),
	}
}

// SetDiagnostics enables or disables tray lifecycle diagnostics on stderr.
func (h *Host) SetDiagnostics(enabled bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.diagnostics = enabled
}

// Start initializes the X11 connection and tray host. windowID is the X11
// window ID (as uintptr) of the bar window that will host tray icons.
func (h *Host) Start(windowID uintptr) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.started {
		return ErrAlreadyStarted
	}
	if windowID == 0 {
		return ErrInvalidWindowID
	}

	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		return fmt.Errorf("tray: X11 connect: %w", err)
	}

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		conn.Close()
		return ErrNoX11Display
	}

	h.conn = conn
	h.screen = &setup.Roots[0]
	h.screenNum = 0
	h.trayAtom = 0
	h.barWindow = xproto.Window(windowID)

	ownerWin, err := h.createOwnerWindow()
	if err != nil {
		conn.Close()
		h.conn = nil
		return err
	}
	h.ownerWindow = ownerWin

	if err := h.initAtoms(); err != nil {
		h.destroyOwnerWindow()
		conn.Close()
		h.conn = nil
		return err
	}

	if err := h.acquireSelection(); err != nil {
		h.destroyOwnerWindow()
		conn.Close()
		h.conn = nil
		return err
	}

	h.owning = true
	h.started = true
	h.adoptExistingIconsLocked()

	ctx, cancel := context.WithCancel(context.Background())
	h.cancel = cancel
	h.stopChan = make(chan struct{})
	h.doneChan = make(chan struct{})
	go h.eventLoop(ctx, conn, h.stopChan, h.doneChan)

	return nil
}

// Stop shuts down the tray host, releases the selection, and cleans up.
func (h *Host) Stop() error {
	h.mu.Lock()
	if !h.started {
		h.mu.Unlock()
		return nil
	}
	h.started = false

	if h.cancel != nil {
		h.cancel()
	}
	close(h.stopChan)

	conn := h.conn
	doneChan := h.doneChan
	icons := h.icons
	h.icons = nil
	h.deadDock = nil

	// Release the selection and close this tray connection before driver.Close
	// destroys the bar window. Docked client windows remain in the save-set;
	// X11 reparents them when the bar window goes away, which lets the next tray
	// host adopt surviving XEmbed tray windows instead of making Slack exit.
	_ = icons
	if conn != nil {
		trayAtom, aErr := h.getTrayAtom()
		if aErr == nil && trayAtom != 0 {
			ownerReply, ownerErr := xproto.GetSelectionOwner(conn, trayAtom).Reply()
			if ownerErr == nil && ownerReply.Owner == h.ownerWindow {
				if err := xproto.SetSelectionOwnerChecked(conn, 0, trayAtom, xproto.TimeCurrentTime).Check(); err != nil {
					_ = err
				}
				conn.Sync()
			}
		}
	}

	h.destroyOwnerWindow()

	// Close the connection now so that the event-loop goroutine's
	// WaitForEvent returns and it can exit.
	if conn != nil {
		conn.Close()
	}
	h.conn = nil
	h.owning = false

	h.mu.Unlock()

	// Wait for the event-loop goroutine to terminate now that the
	// connection is closed.
	select {
	case <-doneChan:
	case <-time.After(1 * time.Second):
	}

	return nil
}

// State returns the current tray host state.
func (h *Host) State() core.TrayState {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if !h.started || h.conn == nil {
		return core.TrayStateUnavailable
	}
	if !h.owning {
		return core.TrayStateBusy
	}
	if len(h.icons) == 0 {
		return core.TrayStateNoIcons
	}
	return core.TrayStateActive
}

// Icons returns the current list of tray icons with pixel data.
func (h *Host) Icons() []core.TrayIcon {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if !h.started || !h.owning {
		return nil
	}

	visible := make([]core.TrayIcon, 0, len(h.icons))
	for _, icon := range h.icons {
		if icon.isVisible() {
			if h.conn != nil && icon.pixels == nil {
				h.refreshIconPixelsLocked(icon)
			}
			visible = append(visible, icon.toCore())
		}
	}
	return visible
}

// ---------------------------------------------------------------------------
// Window creation and atom init
// ---------------------------------------------------------------------------

func (h *Host) createOwnerWindow() (xproto.Window, error) {
	conn := h.conn

	ownerWindow, err := xproto.NewWindowId(conn)
	if err != nil {
		return 0, fmt.Errorf("tray: NewWindowId for owner: %w", err)
	}

	err = xproto.CreateWindowChecked(
		conn,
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
	).Check()
	if err != nil {
		return 0, fmt.Errorf("tray: CreateWindow for owner: %w", err)
	}

	err = xproto.ChangeWindowAttributesChecked(
		conn,
		ownerWindow,
		xproto.CwEventMask,
		[]uint32{
			xproto.EventMaskStructureNotify |
				xproto.EventMaskPropertyChange |
				xproto.EventMaskSubstructureNotify,
		},
	).Check()
	if err != nil {
		if dErr := xproto.DestroyWindowChecked(conn, ownerWindow).Check(); dErr != nil {
			_ = dErr
		}
		return 0, fmt.Errorf("tray: ChangeWindowAttributes for owner: %w", err)
	}

	return ownerWindow, nil
}

func (h *Host) destroyOwnerWindow() {
	if h.conn == nil || h.ownerWindow == 0 {
		return
	}
	if err := xproto.DestroyWindowChecked(h.conn, h.ownerWindow).Check(); err != nil {
		_ = err
	}
	h.ownerWindow = 0
}

func (h *Host) initAtoms() error {
	atomNames := []string{
		AtomManager,
		AtomXEmbed,
		AtomXEmbedInfo,
		AtomNetSystemTrayOpcode,
		AtomNetSystemTrayMessageData,
		AtomNetSystemTrayOrientation,
		AtomNetSystemTrayColors,
		AtomWMClass,
		AtomWMName,
		AtomNetWMName,
	}

	h.atoms = make(map[string]xproto.Atom, len(atomNames))
	for _, name := range atomNames {
		atom, err := h.internAtom(name)
		if err != nil {
			return err
		}
		h.atoms[name] = atom
	}
	return nil
}

func (h *Host) internAtom(name string) (xproto.Atom, error) {
	if h.conn == nil {
		return 0, fmt.Errorf("tray: InternAtom(%q): %w", name, ErrNoX11Connection)
	}
	reply, err := xproto.InternAtom(h.conn, false, uint16(len(name)), name).Reply()
	if err != nil {
		return 0, fmt.Errorf("tray: InternAtom(%q): %w", name, err)
	}
	return reply.Atom, nil
}

func (h *Host) getTrayAtom() (xproto.Atom, error) {
	if h.trayAtom != 0 {
		return h.trayAtom, nil
	}
	if h.conn == nil {
		return 0, fmt.Errorf("tray: getTrayAtom: %w", ErrNoX11Connection)
	}
	name := fmt.Sprintf(SystemTraySelectionFormat, h.screenNum)
	atom, err := h.internAtom(name)
	if err != nil {
		return 0, err
	}
	h.trayAtom = atom
	return atom, nil
}

func (h *Host) emitDiagnosticLocked(operation, format string, args ...interface{}) {
	if !h.diagnostics {
		return
	}
	fmt.Fprintf(os.Stderr, "diagnostic source=traybar operation=%s severity=info %s\n", operation, fmt.Sprintf(format, args...))
}

func (h *Host) describeIconWindow(window xproto.Window) (name, class, title string) {
	class = h.windowPropertyString(window, AtomWMClass)
	title = h.windowPropertyString(window, AtomNetWMName)
	if title == "" {
		title = h.windowPropertyString(window, AtomWMName)
	}

	name = class
	if name == "" {
		name = title
	}
	if name == "" {
		name = fmt.Sprintf("tray-%d", window)
	}
	return name, class, title
}

func (h *Host) windowPropertyString(window xproto.Window, propertyName string) string {
	valueBytes := h.windowPropertyBytes(window, propertyName, 1024)
	if len(valueBytes) == 0 {
		return ""
	}

	value := string(valueBytes)
	value = strings.ReplaceAll(value, "\x00", " ")
	value = strings.TrimSpace(value)
	return strings.Join(strings.Fields(value), " ")
}

func (h *Host) windowPropertyBytes(window xproto.Window, propertyName string, length uint32) []byte {
	atom := h.atoms[propertyName]
	if atom == 0 || h.conn == nil || window == 0 {
		return nil
	}
	reply, err := xproto.GetProperty(h.conn, false, window, atom, xproto.GetPropertyTypeAny, 0, length).Reply()
	if err != nil || reply == nil || len(reply.Value) == 0 {
		return nil
	}
	return reply.Value
}

// ---------------------------------------------------------------------------
// Selection acquisition
// ---------------------------------------------------------------------------

func (h *Host) acquireSelection() error {
	trayAtom, err := h.getTrayAtom()
	if err != nil {
		return fmt.Errorf("tray: getTrayAtom: %w", err)
	}

	managerAtom := h.atoms[AtomManager]
	if managerAtom == 0 {
		return ErrSelectionFailed
	}

	h.sendManagerMessage(managerAtom, trayAtom)
	h.conn.Sync()

	currentOwner, err := xproto.GetSelectionOwner(h.conn, trayAtom).Reply()
	if err != nil {
		return fmt.Errorf("tray: GetSelectionOwner: %w", err)
	}

	if currentOwner.Owner != 0 && currentOwner.Owner != h.ownerWindow {
		if !h.waitForSelectionRelease(trayAtom) {
			return ErrSelectionOwned
		}
	}

	err = xproto.SetSelectionOwnerChecked(h.conn, h.ownerWindow, trayAtom, xproto.TimeCurrentTime).Check()
	if err != nil {
		return fmt.Errorf("tray: SetSelectionOwner: %w", err)
	}
	h.conn.Sync()

	verify, err := xproto.GetSelectionOwner(h.conn, trayAtom).Reply()
	if err != nil {
		return fmt.Errorf("tray: verify GetSelectionOwner: %w", err)
	}
	if verify.Owner != h.ownerWindow {
		return ErrSelectionOwned
	}

	h.sendManagerMessage(managerAtom, trayAtom)
	h.conn.Sync()

	return nil
}

func (h *Host) waitForSelectionRelease(trayAtom xproto.Atom) bool {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		owner, err := xproto.GetSelectionOwner(h.conn, trayAtom).Reply()
		if err != nil {
			return false
		}
		if owner.Owner == 0 || owner.Owner == h.ownerWindow {
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return false
}

func (h *Host) sendManagerMessage(managerAtom, trayAtom xproto.Atom) {
	data := xproto.ClientMessageDataUnionData32New([]uint32{
		uint32(xproto.TimeCurrentTime),
		uint32(trayAtom),
		uint32(h.ownerWindow),
		0, 0,
	})

	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: h.screen.Root,
		Type:   managerAtom,
		Data:   data,
	}

	xproto.SendEvent(h.conn, false, h.screen.Root, xproto.EventMaskStructureNotify, string(ev.Bytes()))
}

// ---------------------------------------------------------------------------
// Event loop
// ---------------------------------------------------------------------------

func (h *Host) eventLoop(ctx context.Context, conn *xgb.Conn, stopChan <-chan struct{}, doneChan chan<- struct{}) {
	defer close(doneChan)

	for {
		select {
		case <-ctx.Done():
			return
		case <-stopChan:
			return
		default:
		}

		ev, err := conn.WaitForEvent()
		if err != nil {
			h.mu.Lock()
			if h.conn == conn {
				h.owning = false
			}
			h.mu.Unlock()
			return
		}
		if ev == nil {
			continue
		}

		select {
		case <-ctx.Done():
			return
		case <-stopChan:
			return
		default:
		}
		h.handleEvent(ev)
	}
}

func (h *Host) handleEvent(ev xgb.Event) {
	switch e := ev.(type) {
	case xproto.ClientMessageEvent:
		h.handleClientMessage(e)
	case xproto.ConfigureRequestEvent:
		h.handleConfigureRequest(e)
	case xproto.ReparentNotifyEvent:
		if e.Parent != h.barWindow {
			h.undockIcon(e.Window)
		}
	case xproto.DestroyNotifyEvent:
		h.undockIcon(e.Window)
	case xproto.SelectionClearEvent:
		h.handleSelectionClear(e)
	}
}

func (h *Host) handleClientMessage(ev xproto.ClientMessageEvent) {
	h.mu.RLock()
	active := h.started && h.conn != nil && h.owning
	opcodeAtom := h.atoms[AtomNetSystemTrayOpcode]
	ownerWindow := h.ownerWindow
	h.mu.RUnlock()

	if !active {
		return
	}
	if ev.Type != opcodeAtom {
		return
	}
	if ev.Window != ownerWindow {
		return
	}

	data := ev.Data.Data32
	if len(data) < 5 {
		return
	}

	if data[1] != OpcodeRequestDock {
		return
	}

	window := xproto.Window(data[2])
	if window == 0 {
		return
	}

	h.dockIcon(window)
}

func (h *Host) handleConfigureRequest(ev xproto.ConfigureRequestEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.conn == nil || !h.started {
		return
	}
	idx := h.icons.findIndex(ev.Window)
	if idx == -1 {
		return
	}

	x, y := h.iconPosition(idx)
	if err := xproto.ConfigureWindowChecked(h.conn, ev.Window,
		xproto.ConfigWindowX|xproto.ConfigWindowY|xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
		[]uint32{
			safeInt16ToUint32(x),
			safeInt16ToUint32(y),
			safeIntToUint32(h.iconSize),
			safeIntToUint32(h.iconSize),
		},
	).Check(); err != nil {
		_ = err
	}
}

func (h *Host) handleSelectionClear(ev xproto.SelectionClearEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()

	trayAtom := h.trayAtom
	if trayAtom == 0 {
		var err error
		trayAtom, err = h.getTrayAtom()
		if err != nil {
			return
		}
	}
	if ev.Selection == trayAtom {
		h.owning = false
	}
}

// ---------------------------------------------------------------------------
// Icon docking / undocking
// ---------------------------------------------------------------------------

func (h *Host) adoptExistingIconsLocked() {
	if h.conn == nil || h.screen == nil {
		return
	}
	tree, err := xproto.QueryTree(h.conn, h.screen.Root).Reply()
	if err != nil || tree == nil {
		return
	}
	for _, window := range tree.Children {
		if !h.isCandidateTrayIconLocked(window) {
			continue
		}
		h.dockIconLocked(window, "adopt")
	}
}

func (h *Host) isCandidateTrayIconLocked(window xproto.Window) bool {
	if window == 0 || window == h.ownerWindow || window == h.barWindow || h.icons.findIndex(window) >= 0 {
		return false
	}
	geo, err := xproto.GetGeometry(h.conn, xproto.Drawable(window)).Reply()
	if err != nil || geo == nil || geo.Width == 0 || geo.Height == 0 {
		return false
	}
	return len(h.windowPropertyBytes(window, AtomXEmbedInfo, 2)) > 0 && geo.Width <= 64 && geo.Height <= 64
}

func (h *Host) dockIcon(window xproto.Window) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.dockIconLocked(window, "request")
}

func (h *Host) dockIconLocked(window xproto.Window, reason string) {
	if h.conn == nil || h.screen == nil || !h.started || !h.owning || h.barWindow == 0 {
		return
	}
	if h.icons.findIndex(window) >= 0 {
		return
	}

	if !h.checkDeadDock(window) {
		return
	}

	name, class, title := h.describeIconWindow(window)
	icon := newTrayIcon(window, name)
	x, y := h.iconPosition(len(h.icons))

	if err := xproto.ChangeSaveSetChecked(h.conn, xproto.SetModeInsert, window).Check(); err != nil {
		_ = err
	}
	if err := xproto.UnmapWindowChecked(h.conn, window).Check(); err != nil {
		_ = err
	}

	err := xproto.ReparentWindowChecked(h.conn, window, h.barWindow, x, y).Check()
	if err != nil {
		h.deadDock[window]++
		return
	}
	delete(h.deadDock, window)

	// Set the icon window's background pixel to match the bar.
	if alloc, aerr := xproto.AllocColor(h.conn, h.screen.DefaultColormap,
		15*257, 23*257, 42*257).Reply(); aerr == nil {
		if err := xproto.ChangeWindowAttributesChecked(h.conn, window,
			xproto.CwBackPixel, []uint32{alloc.Pixel},
		).Check(); err != nil {
			_ = err
		}
	}
	if err := xproto.ChangeWindowAttributesChecked(h.conn, window,
		xproto.CwEventMask,
		[]uint32{xproto.EventMaskStructureNotify | xproto.EventMaskPropertyChange},
	).Check(); err != nil {
		_ = err
	}
	if err := xproto.ConfigureWindowChecked(h.conn, window,
		xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
		[]uint32{safeIntToUint32(h.iconSize), safeIntToUint32(h.iconSize)},
	).Check(); err != nil {
		_ = err
	}

	xproto.MapWindow(h.conn, window)

	h.sendXEmbedMessage(window, XEmbedEmbeddedNotify, 0, uint32(h.barWindow), XEmbedVersion)

	icon.setEmbedded()
	h.icons = append(h.icons, icon)
	h.emitDiagnosticLocked("tray_item_attach", "window=%d reason=%s name=%q class=%q title=%q icon_count=%d", window, reason, name, class, title, len(h.icons))
	h.repositionIcons()
}

func (h *Host) undockIcon(window xproto.Window) {
	h.mu.Lock()
	defer h.mu.Unlock()

	idx := h.icons.findIndex(window)
	if idx == -1 {
		return
	}
	name := h.icons[idx].name
	h.icons.remove(idx)
	h.emitDiagnosticLocked("tray_item_detach", "window=%d name=%q icon_count=%d", window, name, len(h.icons))
	h.repositionIcons()
}

func (h *Host) checkDeadDock(window xproto.Window) bool {
	attempts := h.deadDock[window]
	exists := h.windowExists(window)
	if exists {
		delete(h.deadDock, window)
		return true
	}
	h.deadDock[window] = attempts + 1
	return false
}

// ---------------------------------------------------------------------------
// Positioning
// ---------------------------------------------------------------------------

func (h *Host) iconPosition(index int) (x, y int16) {
	spacing := h.spacing
	if spacing < 0 {
		spacing = 0
	}

	numIcons := len(h.icons)
	iconAreaW := numIcons*h.iconSize + (numIcons-1)*spacing
	if iconAreaW < 0 {
		iconAreaW = 0
	}

	// Position icons from the right edge of the bar window, matching the
	// flex layout where traybar is the rightmost element.
	barW := h.barWidth()
	xVal := barW - iconAreaW + index*(h.iconSize+spacing)
	yVal := (h.barHeight - h.iconSize) / 2

	return safeIntToInt16(xVal), safeIntToInt16(yVal)
}

// barWidth queries the bar window's current width from the X server.
// Returns 0 when the connection or window is not available.
func (h *Host) barWidth() int {
	if h.conn == nil || h.barWindow == 0 {
		return 0
	}
	geo, err := xproto.GetGeometry(h.conn, xproto.Drawable(h.barWindow)).Reply()
	if err != nil {
		return 0
	}
	return int(geo.Width)
}

func (h *Host) repositionIcons() {
	if h.conn == nil {
		return
	}
	for i, icon := range h.icons {
		x, y := h.iconPosition(i)
		if err := xproto.ConfigureWindowChecked(h.conn, icon.window,
			xproto.ConfigWindowX|xproto.ConfigWindowY,
			[]uint32{safeInt16ToUint32(x), safeInt16ToUint32(y)},
		).Check(); err != nil {
			_ = err
		}
	}
}

// ---------------------------------------------------------------------------
// XEMBED
// ---------------------------------------------------------------------------

func (h *Host) sendXEmbedMessage(window xproto.Window, opcode, detail, data1, data2 uint32) {
	if h.conn == nil {
		return
	}
	xembedAtom := h.atoms[AtomXEmbed]
	if xembedAtom == 0 {
		return
	}

	msgData := xproto.ClientMessageDataUnionData32New([]uint32{
		uint32(xproto.TimeCurrentTime),
		opcode,
		detail,
		data1,
		data2,
	})

	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: window,
		Type:   xembedAtom,
		Data:   msgData,
	}

	xproto.SendEvent(h.conn, false, window, xproto.EventMaskNoEvent, string(ev.Bytes()))
}

// ---------------------------------------------------------------------------
// Pixel extraction
// ---------------------------------------------------------------------------

func (h *Host) refreshIconPixelsLocked(icon *trayIcon) {
	if h.conn == nil || icon.window == 0 {
		return
	}

	geo, err := xproto.GetGeometry(h.conn, xproto.Drawable(icon.window)).Reply()
	if err != nil {
		return
	}

	iconW := int(geo.Width)
	iconH := int(geo.Height)
	if iconW <= 0 || iconH <= 0 {
		return
	}

	img, err := xproto.GetImage(h.conn, xproto.ImageFormatZPixmap, xproto.Drawable(icon.window),
		0, 0, geo.Width, geo.Height, 0xFFFFFFFF).Reply()
	if err != nil {
		return
	}

	if len(img.Data) == 0 {
		return
	}

	pixels := convertToRGBA(img.Data, int(geo.Depth), iconW, iconH)
	if len(pixels) > 0 {
		icon.width = iconW
		icon.height = iconH
		icon.pixels = pixels
	}
}

// convertToRGBA converts raw X11 ZPixmap data to RGBA byte order.
// X11 typically uses BGRA (depth 32) or BGRX (depth 24).
func convertToRGBA(data []byte, depth, width, height int) []byte {
	rgba := make([]byte, width*height*4)
	switch depth {
	case 32:
		for i := 0; i < width*height; i++ {
			src := i * 4
			dst := i * 4
			rgba[dst+0] = data[src+2]
			rgba[dst+1] = data[src+1]
			rgba[dst+2] = data[src+0]
			rgba[dst+3] = data[src+3]
		}
	case 24:
		for i := 0; i < width*height; i++ {
			src := i * 3
			dst := i * 4
			rgba[dst+0] = data[src+2]
			rgba[dst+1] = data[src+1]
			rgba[dst+2] = data[src+0]
			rgba[dst+3] = 0xFF
		}
	default:
		for i := 0; i < width*height; i++ {
			dst := i * 4
			rgba[dst+0] = 255
			rgba[dst+1] = 0
			rgba[dst+2] = 0
			rgba[dst+3] = 255
		}
	}
	return rgba
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func (h *Host) windowExists(window xproto.Window) bool {
	if h.conn == nil || window == 0 {
		return false
	}
	_, err := xproto.GetWindowAttributes(h.conn, window).Reply()
	return err == nil
}

func safeIntToUint32(v int) uint32 {
	if v < 0 {
		return 0
	}
	return uint32(v)
}

func safeInt16ToUint32(v int16) uint32 {
	return uint32(int32(v))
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

var _ core.TrayService = (*Host)(nil)
