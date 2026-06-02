package x11

import (
	"errors"
	"time"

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
	ErrSelectionTimeout     = errors.New("x11: clipboard selection request timed out")
	ErrSelectionUnavailable = errors.New("x11: no owner for selection")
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

// clipboard wraps X11 selection seam functions to implement core.Clipboard.
//
// It translates MIME types to X11 target atoms, delegates all I/O to the
// injectable seam functions, stores owned data for SelectionRequest responses,
// and provides an async event channel for SelectionNotify delivery.
type clipboard struct {
	seams    ClipboardSeams
	timeout  time.Duration
	stored   map[SelectionAtom][]byte // data we own (for SelectionRequest)
	notifyCh chan core.Event          // async SelectionNotify channel
}

// NewClipboard creates an X11 clipboard adapter.
//
// The given seams are used for all selection operations. If timeout is zero
// or negative, a default of 500 ms is used. An internal async event channel
// (buffer 16) is created for SelectionNotify delivery.
func NewClipboard(s ClipboardSeams, timeout time.Duration) *clipboard {
	if timeout <= 0 {
		timeout = defaultClipboardTimeout
	}
	return &clipboard{
		seams:    s,
		timeout:  timeout,
		stored:   make(map[SelectionAtom][]byte),
		notifyCh: make(chan core.Event, 16),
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
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Write implements core.Clipboard.Write for the CLIPBOARD selection.
//
// It stores the data locally for SelectionRequest responses and delegates to
// the WriteSelection seam, which is responsible for claiming ownership.
func (c *clipboard) Write(mime, data string) error {
	raw := []byte(data)
	c.stored[SelClipboard] = raw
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
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WritePrimary writes data to the PRIMARY selection.
//
// It stores the data locally for SelectionRequest responses and delegates to
// the WriteSelection seam with the PRIMARY atom.
func (c *clipboard) WritePrimary(mime, data string) error {
	raw := []byte(data)
	c.stored[SelPrimary] = raw
	return c.seams.WriteSelection(SelPrimary, raw)
}

// HandleSelectionRequest is called when another X11 client requests our
// selection data via a SelectionRequest event.
//
// It looks up the stored data for the given selection and target, and sends
// a SelectionNotify event on the async channel to trigger the toolkit's
// clipboard response handler.
func (c *clipboard) HandleSelectionRequest(sel SelectionAtom, target TargetAtom) error {
	data, ok := c.stored[sel]
	if !ok {
		return errors.New("x11: no data stored for selection")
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
