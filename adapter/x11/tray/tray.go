//go:build !nox11

package tray

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"sync"
	"time"

	xgb "github.com/BurntSushi/xgb"
	"github.com/BurntSushi/xgb/xproto"

	"toolkit/core"
	"toolkit/ferror"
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

	// diagWriter receives diagnostic log lines when non-nil.
	diagWriter io.Writer

	// bgPixel is the pre-allocated background color pixel for icon windows.
	bgPixel uint32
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
// Use SetDiagnosticWriter to send diagnostics to a custom writer instead.
func (h *Host) SetDiagnostics(enabled bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if enabled {
		h.diagWriter = os.Stderr
	} else {
		h.diagWriter = nil
	}
}

// SetDiagnosticWriter sets the io.Writer that receives tray diagnostic log
// lines. When non-nil, diagnostics are enabled and written to w. Pass nil to
// disable. This takes precedence over SetDiagnostics.
func (h *Host) SetDiagnosticWriter(w io.Writer) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.diagWriter = w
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
		return ferror.Errorf("tray", "X11 connect", "", err)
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
	h.ownerWindow = 0
	h.icons = nil
	h.deadDock = make(map[xproto.Window]int)

	ownerWin, err := h.createOwnerWindow()
	if err != nil {
		conn.Close()
		h.conn = nil
		return err
	}
	h.ownerWindow = ownerWin

	h.initBackgroundPixelLocked()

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
	h.recoverExistingIconsLocked()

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
	h.icons = nil
	h.deadDock = nil

	// Release the selection and close this tray connection before driver.Close
	// destroys the bar window. Docked client windows remain in the save-set;
	// X11 reparents them when the bar window goes away, which lets the next tray
	// host adopt surviving XEmbed tray windows instead of making Slack exit.
	if conn != nil {
		trayAtom, aErr := h.getTrayAtom()
		if aErr != nil {
			h.emitDiagnosticErrorLocked("tray_stop_get_selection_atom", aErr, "owner_window=%d", h.ownerWindow)
		} else if trayAtom != 0 {
			ownerReply, ownerErr := xproto.GetSelectionOwner(conn, trayAtom).Reply()
			if ownerErr != nil {
				h.emitDiagnosticErrorLocked("tray_stop_get_selection_owner", ownerErr, "tray_atom=%d owner_window=%d", trayAtom, h.ownerWindow)
			} else if ownerReply.Owner == h.ownerWindow {
				if err := xproto.SetSelectionOwnerChecked(conn, 0, trayAtom, xproto.TimeCurrentTime).Check(); err != nil {
					h.emitDiagnosticErrorLocked("tray_stop_release_selection", err, "tray_atom=%d owner_window=%d", trayAtom, h.ownerWindow)
				}
				conn.Sync()
				h.emitDiagnosticLocked("tray_stop_release_selection", "tray_atom=%d owner_window=%d", trayAtom, h.ownerWindow)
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
	// connection is closed. Unit-test and failed-start states may not have one.
	if conn != nil {
		select {
		case <-doneChan:
		case <-time.After(1 * time.Second):
		}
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

// Icons returns the current list of tray icons with cached pixel data.
// Pixel extraction happens at dock time and on PropertyNotify events.
// This method does not perform X11 round-trips.
func (h *Host) Icons() []core.TrayIcon {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if !h.started || !h.owning {
		return nil
	}

	visible := make([]core.TrayIcon, 0, len(h.icons))
	for _, icon := range h.icons {
		if icon.isVisible() {
			visible = append(visible, icon.toCore())
		}
	}
	return visible
}

// Count returns the number of docked tray icons without pixel extraction.
func (h *Host) Count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if !h.started || !h.owning {
		return 0
	}
	count := 0
	for _, icon := range h.icons {
		if icon.isVisible() {
			count++
		}
	}
	return count
}

// ---------------------------------------------------------------------------
// Window creation and atom init
// ---------------------------------------------------------------------------

func (h *Host) createOwnerWindow() (xproto.Window, error) {
	conn := h.conn

	ownerWindow, err := xproto.NewWindowId(conn)
	if err != nil {
		return 0, ferror.ErrorfWith("tray", "NewWindowId", err, "target=owner")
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
		return 0, ferror.ErrorfWith("tray", "CreateWindow", err, "target=owner")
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
			h.emitDiagnosticErrorLocked("tray_owner_destroy_after_create_failure", dErr, "owner_window=%d", ownerWindow)
		}
		return 0, ferror.ErrorfWith("tray", "ChangeWindowAttributes", err, "target=owner")
	}

	return ownerWindow, nil
}

// initBackgroundPixelLocked pre-allocates the background color pixel used
// for docked icon windows. The color is a dark navy (RGB 15, 23, 42).
// Must be called with h.mu held.
func (h *Host) initBackgroundPixelLocked() {
	if h.conn == nil || h.screen == nil {
		return
	}
	alloc, err := xproto.AllocColor(h.conn, h.screen.DefaultColormap,
		15*257, 23*257, 42*257).Reply()
	if err != nil {
		h.emitDiagnosticErrorLocked("tray_init_background_pixel", err, "")
		return
	}
	h.bgPixel = alloc.Pixel
}

func (h *Host) destroyOwnerWindow() {
	if h.conn == nil || h.ownerWindow == 0 {
		return
	}
	if err := xproto.DestroyWindowChecked(h.conn, h.ownerWindow).Check(); err != nil {
		h.emitDiagnosticErrorLocked("tray_owner_destroy", err, "owner_window=%d", h.ownerWindow)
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
		return 0, ferror.ErrorfWith("tray", "InternAtom", ErrNoX11Connection, "name=%q", name)
	}
	reply, err := xproto.InternAtom(h.conn, false, uint16(len(name)), name).Reply()
	if err != nil {
		return 0, ferror.ErrorfWith("tray", "InternAtom", err, "name=%q", name)
	}
	return reply.Atom, nil
}

func (h *Host) getTrayAtom() (xproto.Atom, error) {
	if h.trayAtom != 0 {
		return h.trayAtom, nil
	}
	if h.conn == nil {
		return 0, ferror.Errorf("tray", "getTrayAtom", "", ErrNoX11Connection)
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
	h.emitDiagnosticSeverityLocked(operation, "info", format, args...)
}

func (h *Host) emitDiagnosticErrorLocked(operation string, err error, format string, args ...interface{}) {
	if err == nil {
		return
	}
	msg := fmt.Sprintf(format, args...)
	if msg != "" {
		msg += " "
	}
	h.emitDiagnosticSeverityLocked(operation, "error", "%serror=%q", msg, err.Error())
}

func (h *Host) emitDiagnosticSeverityLocked(operation, severity, format string, args ...interface{}) {
	if h.diagWriter == nil {
		return
	}
	// Build the line directly to avoid the inner fmt.Sprintf allocation.
	var b strings.Builder
	b.WriteString("diagnostic source=traybar operation=")
	b.WriteString(operation)
	b.WriteString(" severity=")
	b.WriteString(severity)
	b.WriteByte(' ')
	if len(args) > 0 {
		fmt.Fprintf(&b, format, args...)
	} else {
		b.WriteString(format)
	}
	b.WriteByte('\n')
	if _, err := io.WriteString(h.diagWriter, b.String()); err != nil {
		_ = err // diagnostics write failure is non-fatal
	}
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
	if err != nil {
		h.emitDiagnosticErrorLocked("tray_window_property", err, "window=%d property=%q", window, propertyName)
		return nil
	}
	if reply == nil || len(reply.Value) == 0 {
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
		return ferror.Errorf("tray", "getTrayAtom", "", err)
	}

	managerAtom := h.atoms[AtomManager]
	if managerAtom == 0 {
		return ErrSelectionFailed
	}

	h.sendManagerMessage(managerAtom, trayAtom)
	h.conn.Sync()
	h.emitDiagnosticLocked("tray_selection_manager_notify", "stage=before_acquire tray_atom=%d owner_window=%d", trayAtom, h.ownerWindow)

	currentOwner, err := xproto.GetSelectionOwner(h.conn, trayAtom).Reply()
	if err != nil {
		return ferror.Errorf("tray", "GetSelectionOwner", "", err)
	}

	if currentOwner.Owner != 0 && currentOwner.Owner != h.ownerWindow {
		h.emitDiagnosticLocked("tray_selection_busy", "tray_atom=%d current_owner=%d owner_window=%d", trayAtom, currentOwner.Owner, h.ownerWindow)
		if !h.waitForSelectionRelease(trayAtom) {
			return ErrSelectionOwned
		}
	}

	err = xproto.SetSelectionOwnerChecked(h.conn, h.ownerWindow, trayAtom, xproto.TimeCurrentTime).Check()
	if err != nil {
		return ferror.Errorf("tray", "SetSelectionOwner", "", err)
	}
	h.conn.Sync()

	verify, err := xproto.GetSelectionOwner(h.conn, trayAtom).Reply()
	if err != nil {
		return ferror.ErrorfWith("tray", "GetSelectionOwner", err, "stage=verify")
	}
	if verify.Owner != h.ownerWindow {
		return ErrSelectionOwned
	}

	h.sendManagerMessage(managerAtom, trayAtom)
	h.conn.Sync()
	h.emitDiagnosticLocked("tray_selection_acquired", "tray_atom=%d owner_window=%d", trayAtom, h.ownerWindow)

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

	if err := xproto.SendEventChecked(h.conn, false, h.screen.Root, xproto.EventMaskStructureNotify, string(ev.Bytes())).Check(); err != nil {
		h.emitDiagnosticErrorLocked("tray_selection_manager_notify", err, "root=%d tray_atom=%d owner_window=%d", h.screen.Root, trayAtom, h.ownerWindow)
	}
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
				h.emitDiagnosticErrorLocked("tray_event_loop", err, "state=active")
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
	case xproto.PropertyNotifyEvent:
		h.invalidateIconPixels(e.Window)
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

	x, y := h.iconPosition(idx, h.barWidth())
	if err := xproto.ConfigureWindowChecked(h.conn, ev.Window,
		xproto.ConfigWindowX|xproto.ConfigWindowY|xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
		[]uint32{
			safeInt16ToUint32(x),
			safeInt16ToUint32(y),
			safeIntToUint32(h.iconSize),
			safeIntToUint32(h.iconSize),
		},
	).Check(); err != nil {
		h.emitDiagnosticErrorLocked("tray_configure_icon", err, "window=%d", ev.Window)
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
			h.emitDiagnosticErrorLocked("tray_selection_clear_get_atom", err, "selection=%d", ev.Selection)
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

func (h *Host) recoverExistingIconsLocked() {
	if h.conn == nil || h.screen == nil || !h.started || !h.owning {
		h.emitDiagnosticLocked("tray_recovery_skip", "reason=inactive")
		return
	}

	policy := core.DefaultTrayRecoveryPolicy()
	h.emitDiagnosticLocked("tray_recovery_start", "attempts=%d interval_ms=%d", policy.Attempts, policy.Interval.Milliseconds())
	outcome := core.RunTrayRecovery(policy, func(attempt int) core.TrayRecoveryScanResult {
		result := h.adoptExistingIconsLocked(attempt)
		h.emitDiagnosticLocked("tray_recovery_scan", "attempt=%d candidates=%d attached=%d icon_count=%d", attempt, result.Candidates, result.Attached, len(h.icons))
		return result
	}, time.Sleep)

	switch outcome.Result {
	case core.TrayRecoveryResultAttached:
		h.emitDiagnosticLocked("tray_recovery_complete", "result=attached attempt=%d icon_count=%d", outcome.Attempt, len(h.icons))
	case core.TrayRecoveryResultNoCandidates:
		h.emitDiagnosticLocked("tray_recovery_complete", "result=no_candidates attempt=%d icon_count=%d", outcome.Attempt, len(h.icons))
	case core.TrayRecoveryResultNoAttach:
		h.emitDiagnosticLocked("tray_recovery_complete", "result=no_attach attempt=%d icon_count=%d", outcome.Attempt, len(h.icons))
	}
}

func (h *Host) adoptExistingIconsLocked(attempt int) core.TrayRecoveryScanResult {
	var result core.TrayRecoveryScanResult
	if h.conn == nil || h.screen == nil {
		return result
	}
	tree, err := xproto.QueryTree(h.conn, h.screen.Root).Reply()
	if err != nil {
		h.emitDiagnosticErrorLocked("tray_recovery_query_tree", err, "attempt=%d root=%d", attempt, h.screen.Root)
		return result
	}
	if tree == nil {
		h.emitDiagnosticLocked("tray_recovery_query_tree", "attempt=%d result=nil_tree root=%d", attempt, h.screen.Root)
		return result
	}

	rejectCounts := make(map[string]int, 4)
	for _, window := range tree.Children {
		candidate, reason := h.isCandidateTrayIconLocked(window)
		if !candidate {
			rejectCounts[reason]++
			continue
		}
		result.Candidates++
		before := len(h.icons)
		h.emitDiagnosticLocked("tray_recovery_candidate", "attempt=%d window=%d", attempt, window)
		h.dockIconLocked(window, "adopt")
		if len(h.icons) > before {
			result.Attached++
		}
	}
	if len(rejectCounts) > 0 {
		h.emitDiagnosticLocked("tray_recovery_candidate_reject_summary", "attempt=%d total_rejected=%d reasons=%v", attempt, len(tree.Children)-result.Candidates, rejectCounts)
	}
	return result
}

func (h *Host) isCandidateTrayIconLocked(window xproto.Window) (bool, string) {
	if window == 0 {
		return false, "zero_window"
	}
	if window == h.ownerWindow {
		return false, "owner_window"
	}
	if window == h.barWindow {
		return false, "bar_window"
	}
	if h.icons.findIndex(window) >= 0 {
		return false, "already_tracked"
	}
	geo, err := xproto.GetGeometry(h.conn, xproto.Drawable(window)).Reply()
	if err != nil {
		// Expected transient: windows can disappear between tree query and geometry query.
		h.emitDiagnosticLocked("tray_recovery_candidate_geometry", "window=%d transient_gone", window)
		return false, "geometry_error"
	}
	if geo == nil {
		return false, "nil_geometry"
	}
	if geo.Width == 0 || geo.Height == 0 {
		return false, "zero_geometry"
	}
	if geo.Width > 64 || geo.Height > 64 {
		return false, "oversize"
	}
	if len(h.windowPropertyBytes(window, AtomXEmbedInfo, 2)) == 0 {
		return false, "missing_xembed_info"
	}
	return true, "candidate"
}

func (h *Host) dockIcon(window xproto.Window) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.dockIconLocked(window, "request")
}

func (h *Host) dockIconLocked(window xproto.Window, reason string) {
	if h.conn == nil || h.screen == nil || !h.started || !h.owning || h.barWindow == 0 {
		h.emitDiagnosticLocked("tray_item_dock_skip", "window=%d reason=inactive request_reason=%s", window, reason)
		return
	}
	if h.icons.findIndex(window) >= 0 {
		h.emitDiagnosticLocked("tray_item_dock_skip", "window=%d reason=already_tracked request_reason=%s", window, reason)
		return
	}

	if !h.checkDeadDock(window) {
		h.emitDiagnosticLocked("tray_item_dock_skip", "window=%d reason=dead_window request_reason=%s", window, reason)
		return
	}

	name, class, title := h.describeIconWindow(window)
	icon := newTrayIcon(window, name)
	x, y := h.iconPosition(len(h.icons), h.barWidth())
	h.emitDiagnosticLocked("tray_item_dock_attempt", "window=%d reason=%s name=%q class=%q title=%q x=%d y=%d", window, reason, name, class, title, x, y)

	if err := xproto.ChangeSaveSetChecked(h.conn, xproto.SetModeInsert, window).Check(); err != nil {
		h.emitDiagnosticErrorLocked("tray_item_change_save_set", err, "window=%d reason=%s", window, reason)
	}

	// During recovery the window may already be mapped and visible on
	// the root window. Explicitly unmapping here causes GDK-based clients
	// (Slack, GTK apps) to tear down their internal GdkWindow tracking.
	// Skip the pre-unmap for adoptions; after reparent/configure, still
	// map the tray window because X11 may leave the adopted child unmapped.
	if reason != "adopt" {
		if err := xproto.UnmapWindowChecked(h.conn, window).Check(); err != nil {
			h.emitDiagnosticErrorLocked("tray_item_unmap", err, "window=%d reason=%s", window, reason)
		}
	}

	err := xproto.ReparentWindowChecked(h.conn, window, h.barWindow, x, y).Check()
	if err != nil {
		h.incrementDeadDock(window)
		h.emitDiagnosticErrorLocked("tray_item_reparent", err, "window=%d bar_window=%d reason=%s", window, h.barWindow, reason)
		return
	}
	delete(h.deadDock, window)

	if h.bgPixel != 0 {
		if err := xproto.ChangeWindowAttributesChecked(h.conn, window,
			xproto.CwBackPixel, []uint32{h.bgPixel},
		).Check(); err != nil {
			h.emitDiagnosticErrorLocked("tray_item_set_background", err, "window=%d reason=%s", window, reason)
		}
	}
	if err := xproto.ChangeWindowAttributesChecked(h.conn, window,
		xproto.CwEventMask,
		[]uint32{xproto.EventMaskStructureNotify | xproto.EventMaskPropertyChange},
	).Check(); err != nil {
		h.emitDiagnosticErrorLocked("tray_item_set_event_mask", err, "window=%d reason=%s", window, reason)
	}
	if err := xproto.ConfigureWindowChecked(h.conn, window,
		xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
		[]uint32{safeIntToUint32(h.iconSize), safeIntToUint32(h.iconSize)},
	).Check(); err != nil {
		h.emitDiagnosticErrorLocked("tray_item_configure_size", err, "window=%d reason=%s", window, reason)
	}

	if err := xproto.MapWindowChecked(h.conn, window).Check(); err != nil {
		h.emitDiagnosticErrorLocked("tray_item_map", err, "window=%d reason=%s", window, reason)
	}

	h.sendXEmbedMessage(window, XEmbedEmbeddedNotify, 0, uint32(h.barWindow), XEmbedVersion)

	// Extract pixels immediately after mapping so cache is populated.
	h.refreshIconPixelsLocked(icon)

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

// invalidateIconPixels clears the pixel cache for an icon window in response
// to a PropertyNotify event (e.g. icon content changed).
func (h *Host) invalidateIconPixels(window xproto.Window) {
	h.mu.Lock()
	defer h.mu.Unlock()

	idx := h.icons.findIndex(window)
	if idx == -1 {
		return
	}
	h.refreshIconPixelsLocked(h.icons[idx])
}

func (h *Host) checkDeadDock(window xproto.Window) bool {
	attempts := h.deadDock[window]
	exists := h.windowExists(window)
	if exists {
		delete(h.deadDock, window)
		return true
	}
	h.incrementDeadDock(window)
	h.emitDiagnosticLocked("tray_item_dead_window", "window=%d attempts=%d", window, attempts+1)
	return false
}

func (h *Host) incrementDeadDock(window xproto.Window) {
	if h.deadDock == nil {
		h.deadDock = make(map[xproto.Window]int)
	}
	h.deadDock[window]++
}

// ---------------------------------------------------------------------------
// Positioning
// ---------------------------------------------------------------------------

func (h *Host) iconPosition(index, barWidth int) (x, y int16) {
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
	xVal := barWidth - iconAreaW + index*(h.iconSize+spacing)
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
		h.emitDiagnosticErrorLocked("tray_bar_geometry", err, "bar_window=%d", h.barWindow)
		return 0
	}
	return int(geo.Width)
}

func (h *Host) repositionIcons() {
	if h.conn == nil {
		return
	}
	barW := h.barWidth()
	for i, icon := range h.icons {
		x, y := h.iconPosition(i, barW)
		if err := xproto.ConfigureWindowChecked(h.conn, icon.window,
			xproto.ConfigWindowX|xproto.ConfigWindowY,
			[]uint32{safeInt16ToUint32(x), safeInt16ToUint32(y)},
		).Check(); err != nil {
			h.emitDiagnosticErrorLocked("tray_item_reposition", err, "window=%d index=%d", icon.window, i)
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

	if err := xproto.SendEventChecked(h.conn, false, window, xproto.EventMaskNoEvent, string(ev.Bytes())).Check(); err != nil {
		h.emitDiagnosticErrorLocked("tray_xembed_message", err, "window=%d opcode=%d detail=%d data1=%d data2=%d", window, opcode, detail, data1, data2)
	}
}

// ---------------------------------------------------------------------------
// Pixel extraction
// ---------------------------------------------------------------------------

func (h *Host) refreshIconPixelsLocked(icon *trayIcon) {
	if h.conn == nil || h.screen == nil || icon.window == 0 {
		return
	}

	geo, err := xproto.GetGeometry(h.conn, xproto.Drawable(icon.window)).Reply()
	if err != nil {
		h.emitPixelCaptureErrorLocked(icon, "tray_item_pixels_geometry", err, "window=%d", icon.window)
		return
	}

	iconW := int(geo.Width)
	iconH := int(geo.Height)
	if iconW <= 0 || iconH <= 0 {
		return
	}

	pixmap, err := xproto.NewPixmapId(h.conn)
	if err != nil {
		h.emitPixelCaptureErrorLocked(icon, "tray_item_pixels_pixmap_id", err, "window=%d", icon.window)
		return
	}
	if err := xproto.CreatePixmapChecked(h.conn, geo.Depth, pixmap, xproto.Drawable(h.screen.Root), geo.Width, geo.Height).Check(); err != nil {
		h.emitPixelCaptureErrorLocked(icon, "tray_item_pixels_create_pixmap", err, "window=%d width=%d height=%d depth=%d", icon.window, geo.Width, geo.Height, geo.Depth)
		return
	}
	defer xproto.FreePixmap(h.conn, pixmap)

	gc, err := xproto.NewGcontextId(h.conn)
	if err != nil {
		h.emitPixelCaptureErrorLocked(icon, "tray_item_pixels_gc_id", err, "window=%d", icon.window)
		return
	}
	if err := xproto.CreateGCChecked(h.conn, gc, xproto.Drawable(pixmap), 0, nil).Check(); err != nil {
		h.emitPixelCaptureErrorLocked(icon, "tray_item_pixels_create_gc", err, "window=%d pixmap=%d", icon.window, pixmap)
		return
	}
	defer xproto.FreeGC(h.conn, gc)

	if err := xproto.CopyAreaChecked(h.conn, xproto.Drawable(icon.window), xproto.Drawable(pixmap), gc, 0, 0, 0, 0, geo.Width, geo.Height).Check(); err != nil {
		h.emitPixelCaptureErrorLocked(icon, "tray_item_pixels_copy_area", err, "window=%d width=%d height=%d depth=%d", icon.window, geo.Width, geo.Height, geo.Depth)
		return
	}

	img, err := xproto.GetImage(h.conn, xproto.ImageFormatZPixmap, xproto.Drawable(pixmap),
		0, 0, geo.Width, geo.Height, 0xFFFFFFFF).Reply()
	if err != nil {
		h.emitPixelCaptureErrorLocked(icon, "tray_item_pixels_get_image", err, "window=%d pixmap=%d width=%d height=%d", icon.window, pixmap, geo.Width, geo.Height)
		return
	}

	if len(img.Data) == 0 {
		return
	}

	pixels := convertToRGBA(img.Data, int(img.Depth), iconW, iconH)
	if len(pixels) > 0 {
		icon.width = iconW
		icon.height = iconH
		icon.pixels = pixels
	}
}

func (h *Host) emitPixelCaptureErrorLocked(icon *trayIcon, operation string, err error, format string, args ...any) {
	if icon.pixelCaptureFailures == 0 {
		h.emitDiagnosticErrorLocked(operation, err, format, args...)
	}
	icon.pixelCaptureFailures++
}

// convertToRGBA converts raw X11 ZPixmap data to RGBA byte order.
// X11 typically returns 32 bits per pixel for both depth-32 and depth-24
// drawables: BGRA for depth 32, BGRX for depth 24.
func convertToRGBA(data []byte, depth, width, height int) []byte {
	if width <= 0 || height <= 0 {
		return nil
	}

	rgba := make([]byte, width*height*4)
	if depth == 24 || depth == 32 {
		if len(data) < width*height*4 {
			return nil
		}
		for i := 0; i < width*height; i++ {
			src := i * 4
			dst := i * 4
			rgba[dst+0] = data[src+2]
			rgba[dst+1] = data[src+1]
			rgba[dst+2] = data[src+0]
			if depth == 32 {
				rgba[dst+3] = data[src+3]
			} else {
				rgba[dst+3] = 0xFF
			}
		}
		return rgba
	}

	for i := 0; i < width*height; i++ {
		dst := i * 4
		rgba[dst+0] = 255
		rgba[dst+1] = 0
		rgba[dst+2] = 0
		rgba[dst+3] = 255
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
	if err != nil {
		h.emitDiagnosticErrorLocked("tray_window_exists", err, "window=%d", window)
		return false
	}
	return true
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
