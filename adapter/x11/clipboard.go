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
// It translates MIME types to X11 target atoms and delegates all I/O to the
// injectable seam functions, enabling deterministic testing through fakes.
type clipboard struct {
	seams   ClipboardSeams
	timeout time.Duration
}

// NewClipboard creates an X11 clipboard adapter.
//
// The given seams are used for all selection operations. If timeout is zero
// or negative, a default of 500 ms is used.
func NewClipboard(s ClipboardSeams, timeout time.Duration) *clipboard {
	if timeout <= 0 {
		timeout = defaultClipboardTimeout
	}
	return &clipboard{seams: s, timeout: timeout}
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
// It delegates to the WriteSelection seam, which is responsible for claiming
// ownership and handling subsequent SelectionRequest events.
func (c *clipboard) Write(mime, data string) error {
	return c.seams.WriteSelection(SelClipboard, []byte(data))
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
