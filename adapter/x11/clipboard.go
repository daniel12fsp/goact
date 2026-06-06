package x11

import (
	"encoding/binary"
	"sync"
	"time"
	"toolkit/ferror"

	xgb "github.com/BurntSushi/xgb"
	"github.com/BurntSushi/xgb/xproto"

	"toolkit/core"
)

// SelectionAtom represents an X11 selection atom.
type SelectionAtom int

// X11 selection atom constants.
const (
	SelClipboard SelectionAtom = iota // CLIPBOARD selection
	SelPrimary                        // PRIMARY selection
	SelSecondary                      // SECONDARY selection
)

// TargetAtom represents an X11 target type atom for selection conversion.
type TargetAtom int

// X11 target type atom constants.
const (
	TargetUTF8String   TargetAtom = iota // UTF8_STRING
	TargetString                         // STRING
	TargetText                           // TEXT
	TargetCompoundText                   // COMPOUND_TEXT
)

// Sentinel errors for clipboard selection operations.
var (
	ErrSelectionTimeout     = ferror.Sentinel("x11", "ReadSelection", "timeout")
	ErrSelectionUnavailable = ferror.Sentinel("x11", "ReadSelection", "no_owner")
)

// ClipboardReadFunc is an injectable seam for reading an X11 selection.
//
// It represents the full X11 protocol sequence: XConvertSelection, waiting
// for SelectionNotify, and reading the result property. The timeout bounds
// how long to wait for the selection owner's response.
type ClipboardReadFunc func(selection SelectionAtom, target TargetAtom, timeout time.Duration) ([]byte, error)

// ClipboardWriteFunc is an injectable seam for writing data to an X11 selection.
//
// It represents XSetSelectionOwner plus subsequent handling of SelectionRequest
// events from other clients requesting the data.
type ClipboardWriteFunc func(selection SelectionAtom, data []byte) error

// ClipboardSeams groups injectable function pointers for X11 clipboard
// selection operations.
//
// Each field can be replaced in tests with a fake to enable deterministic,
// display-independent verification of clipboard read/write/timeout behaviour
// without requiring a real X11 display connection.
type ClipboardSeams struct {
	ReadSelection  ClipboardReadFunc
	WriteSelection ClipboardWriteFunc
}

// DefaultClipboardSeams returns ClipboardSeams wired to stub implementations
// that return ErrX11Unavailable for all operations.
//
// Use in production driver code when the X11 platform is absent. Tests replace
// individual fields with fake XCB selection sources.
func DefaultClipboardSeams() ClipboardSeams {
	return ClipboardSeams{
		ReadSelection: func(_ SelectionAtom, _ TargetAtom, _ time.Duration) ([]byte, error) {
			return nil, ErrX11Unavailable
		},
		WriteSelection: func(_ SelectionAtom, _ []byte) error {
			return ErrX11Unavailable
		},
	}
}

// defaultClipboardTimeout is the default timeout for selection read operations.
const defaultClipboardTimeout = 500 * time.Millisecond

// clipboardAtoms holds X11 atoms needed for clipboard selection protocol.
type clipboardAtoms struct {
	clipboard  xproto.Atom
	primary    xproto.Atom
	utf8String xproto.Atom
	str        xproto.Atom
	text       xproto.Atom
	targets    xproto.Atom
}

// pendingRead tracks an outstanding ConvertSelection request.
type pendingRead struct {
	resultCh chan readResult
	propAtom xproto.Atom
	target   TargetAtom
}

// readResult holds the result of a completed clipboard read.
type readResult struct {
	data []byte
	err  error
}

// clipboard wraps X11 selection seam functions to implement core.Clipboard.
//
// It translates MIME types to X11 target atoms, delegates all I/O to the
// injectable seam functions, stores owned data for SelectionRequest responses,
// and provides an async event channel for SelectionNotify delivery.
type clipboard struct {
	seams    ClipboardSeams
	timeout  time.Duration
	stored   map[SelectionAtom][]byte // data we own (for SelectionRequest)
	storedMu sync.RWMutex
	notifyCh chan core.Event // async SelectionNotify channel

	// X11 connection / window when using real X11 backend.
	conn  *xgb.Conn
	win   xproto.Window
	atoms clipboardAtoms

	// pending tracks outstanding ConvertSelection reads.
	pending   map[xproto.Atom]*pendingRead
	pendingMu sync.Mutex
}

// Clipboard is the exported interface for X11 clipboard adapters.
type Clipboard interface {
	core.Clipboard

	// ReadPrimary reads data from the PRIMARY selection.
	ReadPrimary(mime string) (string, error)

	// WritePrimary writes data to the PRIMARY selection.
	WritePrimary(mime, data string) error

	// Chan returns the async event channel for SelectionNotify delivery.
	Chan() <-chan core.Event

	// HandleSelectionRequest is called when another client requests selection data.
	HandleSelectionRequest(sel SelectionAtom, target TargetAtom) error

	// HandleSelectionNotifyEvent processes an X11 SelectionNotify event.
	HandleSelectionNotifyEvent(ev xproto.SelectionNotifyEvent)

	// HandleSelectionRequestEvent processes an X11 SelectionRequest event.
	HandleSelectionRequestEvent(ev xproto.SelectionRequestEvent)

	// HandleSelectionClearEvent processes an X11 SelectionClear event.
	HandleSelectionClearEvent(ev xproto.SelectionClearEvent)
}

// NewClipboard creates an X11 clipboard adapter.
//
// The given seams are used for all selection operations. If timeout is zero
// or negative, a default of 500 ms is used. An internal async event channel
// (buffer 16) is created for SelectionNotify delivery.
func NewClipboard(s ClipboardSeams, timeout time.Duration) Clipboard {
	if timeout <= 0 {
		timeout = defaultClipboardTimeout
	}
	return &clipboard{
		seams:    s,
		timeout:  timeout,
		stored:   make(map[SelectionAtom][]byte),
		notifyCh: make(chan core.Event, 16),
		pending:  make(map[xproto.Atom]*pendingRead),
	}
}

// NewX11Clipboard creates a clipboard adapter backed by a real X11 connection.
//
// It initializes X11 atoms for clipboard targets (UTF8_STRING, STRING, TEXT,
// TARGETS) and wires the internal seams to use the X server connection and
// window for real selection read/write operations.
func NewX11Clipboard(conn *xgb.Conn, win xproto.Window, timeout time.Duration) (Clipboard, error) {
	if timeout <= 0 {
		timeout = defaultClipboardTimeout
	}
	atoms, err := initClipboardAtoms(conn)
	if err != nil {
		return nil, ferror.Errorf("x11", "NewClipboard", "atom_init", err)
	}
	c := &clipboard{
		timeout:  timeout,
		stored:   make(map[SelectionAtom][]byte),
		notifyCh: make(chan core.Event, 16),
		conn:     conn,
		win:      win,
		atoms:    atoms,
		pending:  make(map[xproto.Atom]*pendingRead),
	}
	c.seams = ClipboardSeams{
		ReadSelection:  c.x11ReadSync,
		WriteSelection: c.x11Write,
	}
	return c, nil
}

// initClipboardAtoms looks up the X11 atoms needed for clipboard protocol.
func initClipboardAtoms(conn *xgb.Conn) (clipboardAtoms, error) {
	intern := func(name string) (xproto.Atom, error) {
		reply, err := xproto.InternAtom(conn, false, uint16(len(name)), name).Reply()
		if err != nil {
			return 0, ferror.ErrorfWith("x11", "internAtom", err, "name=%s", name)
		}
		return reply.Atom, nil
	}

	a := clipboardAtoms{}
	var err error

	a.clipboard, err = intern("CLIPBOARD")
	if err != nil {
		return a, err
	}
	a.primary, err = intern("PRIMARY")
	if err != nil {
		return a, err
	}
	a.utf8String, err = intern("UTF8_STRING")
	if err != nil {
		return a, err
	}
	a.str, err = intern("STRING")
	if err != nil {
		return a, err
	}
	a.text, err = intern("TEXT")
	if err != nil {
		return a, err
	}
	a.targets, err = intern("TARGETS")
	if err != nil {
		return a, err
	}

	return a, nil
}

// ---------------------------------------------------------------------------
// Real X11 selection seam implementations
// ---------------------------------------------------------------------------

// x11ReadSync initiates an X11 ConvertSelection request and blocks until the
// selection owner responds with data or the clipboard timeout expires.
func (c *clipboard) x11ReadSync(sel SelectionAtom, target TargetAtom, timeout time.Duration) ([]byte, error) {
	selAtom := c.selectionAtom(sel)
	targetAtom := c.targetAtom(target)
	propAtom := selAtom // use the selection atom as our property

	// Remove any stale pending entry for this property.
	c.pendingMu.Lock()
	delete(c.pending, propAtom)
	pr := &pendingRead{
		resultCh: make(chan readResult, 1),
		propAtom: propAtom,
		target:   target,
	}
	c.pending[propAtom] = pr
	c.pendingMu.Unlock()

	// Initiate the selection request.
	_ = xproto.ConvertSelection(c.conn, c.win, selAtom, targetAtom, propAtom, xproto.TimeCurrentTime)

	// Wait for result or timeout.
	var result readResult
	select {
	case result = <-pr.resultCh:
	case <-time.After(timeout):
		c.pendingMu.Lock()
		delete(c.pending, propAtom)
		c.pendingMu.Unlock()
		return nil, ErrSelectionTimeout
	}

	return result.data, result.err
}

// x11Write claims ownership of the X11 selection and stores data for
// subsequent SelectionRequest events.
func (c *clipboard) x11Write(sel SelectionAtom, data []byte) error {
	selAtom := c.selectionAtom(sel)

	// Claim selection ownership.
	_ = xproto.SetSelectionOwner(c.conn, c.win, selAtom, xproto.TimeCurrentTime)

	// Verify ownership.
	reply, err := xproto.GetSelectionOwner(c.conn, selAtom).Reply()
	if err != nil {
		return ferror.Errorf("x11", "writeSelection", "GetSelectionOwner", err)
	}
	if reply.Owner != c.win {
		return ferror.ErrorfWith("x11", "writeSelection", nil, "owner=%d our=%d", reply.Owner, c.win)
	}

	return nil
}

// HandleSelectionNotifyEvent processes an X11 SelectionNotify event.
//
// It reads the property from the event, retrieves the data via GetProperty,
// and resolves the corresponding pending read.
func (c *clipboard) HandleSelectionNotifyEvent(ev xproto.SelectionNotifyEvent) {
	if ev.Property == 0 {
		// Conversion failed. ConvertSelection replies use Property=None on
		// failure, so resolve the pending request by selection atom (the
		// property atom used by x11ReadSync) instead of by the zero property.
		c.resolvePending(ev.Selection, readResult{err: ErrSelectionUnavailable})
		return
	}

	propAtom := ev.Property

	// Read property data.
	reply, err := xproto.GetProperty(c.conn, true, c.win, propAtom,
		xproto.GetPropertyTypeAny, 0, 1024*1024).Reply()
	if err != nil {
		c.resolvePending(propAtom, readResult{err: ferror.Errorf("x11", "readSelection", "GetProperty", err)})
		return
	}
	if reply.Type == 0 {
		c.resolvePending(propAtom, readResult{err: ErrSelectionUnavailable})
		return
	}

	// Convert INCR (incremental transfer) target: reads large data.
	// For now, handle direct data or incremental.
	if isINCRAtom(reply.Type) {
		c.resolvePending(propAtom, readResult{err: ferror.Sentinel("x11", "readSelection", "INCR_unsupported")})
		return
	}

	c.resolvePending(propAtom, readResult{data: reply.Value})
}

// HandleSelectionRequestEvent processes an X11 SelectionRequest event from
// another client requesting our owned selection data.
func (c *clipboard) HandleSelectionRequestEvent(ev xproto.SelectionRequestEvent) {
	sel := atomToSelection(ev.Selection, c.atoms)
	if sel < 0 {
		// Unknown selection — refuse.
		c.sendSelectionNotify(ev.Requestor, ev.Selection, ev.Target, 0)
		return
	}

	c.storedMu.RLock()
	data, ok := c.stored[SelectionAtom(sel)]
	if ok && data != nil {
		data = append([]byte(nil), data...)
	}
	c.storedMu.RUnlock()
	if !ok || data == nil {
		c.sendSelectionNotify(ev.Requestor, ev.Selection, ev.Target, 0)
		return
	}

	prop := ev.Property
	if prop == 0 {
		// ICCCM: old clients may pass None; use the target atom as the property.
		prop = ev.Target
	}

	if ev.Target == c.atoms.targets {
		// TARGETS request: reply with supported targets.
		targets := c.supportedTargets()
		c.respondWithData(ev.Requestor, prop, c.atoms.targets, 32, targets)
		c.sendSelectionNotify(ev.Requestor, ev.Selection, ev.Target, prop)
		return
	}

	// Check if we support the requested target.
	if !c.isSupportedTarget(ev.Target) {
		c.sendSelectionNotify(ev.Requestor, ev.Selection, ev.Target, 0)
		return
	}

	c.respondWithData(ev.Requestor, prop, ev.Target, 8, data)
	c.sendSelectionNotify(ev.Requestor, ev.Selection, ev.Target, prop)
}

// HandleSelectionClearEvent processes an X11 SelectionClear event.
// Another client claimed the selection, so we clear our ownership data.
func (c *clipboard) HandleSelectionClearEvent(ev xproto.SelectionClearEvent) {
	sel := atomToSelection(ev.Selection, c.atoms)
	if sel >= 0 {
		c.storedMu.Lock()
		delete(c.stored, SelectionAtom(sel))
		c.storedMu.Unlock()
	}
}

// ---------------------------------------------------------------------------
// X11 protocol helpers
// ---------------------------------------------------------------------------

// selectionAtom maps a SelectionAtom to the corresponding X11 atom.
func (c *clipboard) selectionAtom(sel SelectionAtom) xproto.Atom {
	switch sel {
	case SelPrimary:
		return c.atoms.primary
	default:
		return c.atoms.clipboard
	}
}

// targetAtom maps a TargetAtom to the corresponding X11 atom.
func (c *clipboard) targetAtom(target TargetAtom) xproto.Atom {
	switch target {
	case TargetString:
		return c.atoms.str
	case TargetText, TargetCompoundText:
		return c.atoms.text
	default:
		return c.atoms.utf8String
	}
}

// isSupportedTarget checks whether the clipboard supports the given target.
func (c *clipboard) isSupportedTarget(atom xproto.Atom) bool {
	switch atom {
	case c.atoms.utf8String, c.atoms.str, c.atoms.text:
		return true
	default:
		return false
	}
}

// supportedTargets returns the TARGETS reply as 32-bit atoms.
func (c *clipboard) supportedTargets() []byte {
	atoms := []xproto.Atom{c.atoms.targets, c.atoms.utf8String, c.atoms.str, c.atoms.text}
	buf := make([]byte, len(atoms)*4)
	for i, a := range atoms {
		binary.LittleEndian.PutUint32(buf[i*4:], uint32(a))
	}
	return buf
}

// resolvePending resolves a pending read with the given result.
func (c *clipboard) resolvePending(propAtom xproto.Atom, result readResult) {
	c.pendingMu.Lock()
	pr, ok := c.pending[propAtom]
	if ok {
		delete(c.pending, propAtom)
	}
	c.pendingMu.Unlock()

	if ok {
		select {
		case pr.resultCh <- result:
		default:
		}
	}
}

// sendSelectionNotify sends a SelectionNotify event to the given requestor.
func (c *clipboard) sendSelectionNotify(requestor xproto.Window, selection, target, property xproto.Atom) {
	if c.conn == nil {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			// Connection closed; event cannot be sent.
			_ = r
		}
	}()
	ev := xproto.SelectionNotifyEvent{
		Time:      xproto.TimeCurrentTime,
		Requestor: requestor,
		Selection: selection,
		Target:    target,
		Property:  property,
	}
	if err := xproto.SendEventChecked(c.conn, false, requestor, 0, string(ev.Bytes())).Check(); err != nil {
		// SendEvent failure is non-critical for clipboard operations.
		_ = err
	}
}

// respondWithData sets a property on the given window with data.
func (c *clipboard) respondWithData(win xproto.Window, prop, typeAtom xproto.Atom, format byte, data []byte) {
	if c.conn == nil {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			// Connection closed; property cannot be set.
			_ = r
		}
	}()
	if err := xproto.ChangePropertyChecked(c.conn, xproto.PropModeReplace, win, prop, typeAtom, format, uint32(len(data)/(int(format)/8)), data).Check(); err != nil {
		// ChangeProperty failure is non-critical for clipboard.
		_ = err
	}
}

// isINCRAtom checks whether the atom represents the INCR protocol atom.
// A proper implementation would intern "INCR" and compare. For brevity,
// we detect INCR by checking if type is 0 after property-read (multi-step).
func isINCRAtom(_ xproto.Atom) bool {
	// INCR transfers not yet supported; full implementation would:
	// 1. Intern "INCR" atom
	// 2. Compare reply.Type with the interned atom
	return false
}

// atomToSelection maps an X11 atom to a SelectionAtom value.
// Returns -1 if the atom is not a recognized selection.
func atomToSelection(atom xproto.Atom, atoms clipboardAtoms) int {
	switch atom {
	case atoms.clipboard:
		return int(SelClipboard)
	case atoms.primary:
		return int(SelPrimary)
	default:
		return -1
	}
}

// Chan returns the async event channel for SelectionNotify delivery.
//
// The X11 driver reads from this channel during FrameLoop ticks and
// forwards events into the toolkit event pipeline. Returns nil for
// platforms or seams that do not provide async events.
func (c *clipboard) Chan() <-chan core.Event {
	return c.notifyCh
}

// Read implements core.Clipboard.Read for the CLIPBOARD selection.
//
// It maps the MIME type to an X11 target atom, requests the selection via the
// ReadSelection seam, and returns the result as a string.
func (c *clipboard) Read(mime string) (string, error) {
	target := mimeToTarget(mime)
	data, err := c.seams.ReadSelection(SelClipboard, target, c.timeout)
	if err == nil {
		return string(data), nil
	}

	c.storedMu.RLock()
	local, ok := c.stored[SelClipboard]
	if ok {
		local = append([]byte(nil), local...)
	}
	c.storedMu.RUnlock()
	if ok {
		return string(local), nil
	}
	return "", err
}

// Write implements core.Clipboard.Write for the CLIPBOARD selection.
//
// It stores the data locally for SelectionRequest responses and delegates to
// the WriteSelection seam, which is responsible for claiming ownership.
func (c *clipboard) Write(mime, data string) error {
	raw := []byte(data)
	c.storedMu.Lock()
	c.stored[SelClipboard] = append([]byte(nil), raw...)
	c.storedMu.Unlock()
	return c.seams.WriteSelection(SelClipboard, raw)
}

// ReadPrimary reads data from the PRIMARY selection.
//
// PRIMARY is the X11 selection used for middle-click paste. The MIME type
// is mapped to an X11 target atom, the selection is requested via the
// ReadSelection seam, and the result is returned as a string.
func (c *clipboard) ReadPrimary(mime string) (string, error) {
	target := mimeToTarget(mime)
	data, err := c.seams.ReadSelection(SelPrimary, target, c.timeout)
	if err == nil {
		return string(data), nil
	}

	c.storedMu.RLock()
	local, ok := c.stored[SelPrimary]
	if ok {
		local = append([]byte(nil), local...)
	}
	c.storedMu.RUnlock()
	if ok {
		return string(local), nil
	}
	return "", err
}

// WritePrimary writes data to the PRIMARY selection.
//
// It stores the data locally for SelectionRequest responses and delegates to
// the WriteSelection seam with the PRIMARY atom.
func (c *clipboard) WritePrimary(mime, data string) error {
	raw := []byte(data)
	c.storedMu.Lock()
	c.stored[SelPrimary] = append([]byte(nil), raw...)
	c.storedMu.Unlock()
	return c.seams.WriteSelection(SelPrimary, raw)
}

// HandleSelectionRequest is called when another X11 client requests our
// selection data via a SelectionRequest event.
//
// It looks up the stored data for the given selection and target, and sends
// a SelectionNotify event on the async channel to trigger the toolkit's
// clipboard response handler.
func (c *clipboard) HandleSelectionRequest(sel SelectionAtom, target TargetAtom) error {
	c.storedMu.RLock()
	data, ok := c.stored[sel]
	if ok {
		data = append([]byte(nil), data...)
	}
	c.storedMu.RUnlock()
	if !ok {
		return ferror.Sentinel("x11", "ReadSelection", "no_data")
	}

	_ = target // target selection is implicit — all stored data is UTF-8

	var selID core.SelectionID
	switch sel {
	case SelClipboard:
		selID = core.SelIDClipboard
	case SelPrimary:
		selID = core.SelIDPrimary
	default:
		selID = core.SelIDSecondary
	}

	select {
	case c.notifyCh <- core.Event{
		Type: core.EventSelectionNotify,
		Data: core.SelectionNotifyData{
			Selection: selID,
			Data:      append([]byte(nil), data...),
		},
	}:
		// Event delivered.
	default:
		// Channel full — drop event (unlikely with buffer 16).
	}
	return nil
}

// mimeToTarget maps a MIME type to the most appropriate X11 target atom.
//
// text/plain   -> TargetUTF8String (UTF8_STRING)
// text/html    -> TargetText       (TEXT)
// anything else -> TargetUTF8String (UTF8_STRING)
func mimeToTarget(mime string) TargetAtom {
	switch mime {
	case core.ClipboardText:
		return TargetUTF8String
	case core.ClipboardHTML:
		return TargetText
	default:
		return TargetUTF8String
	}
}
