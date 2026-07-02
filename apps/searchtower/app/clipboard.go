package app

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
)

// clipboardWriter writes text to the system clipboard. The tower owns this
// adapter — there is no framework clipboard plumbing — and degrades cleanly
// when no clipboard tool is installed.
type clipboardWriter interface {
	WriteText(text string) error
}

// errClipboardUnavailable is returned when no supported clipboard tool exists
// on the host. The tower emits a diagnostic and continues.
var errClipboardUnavailable = errors.New("no clipboard tool installed (wl-copy, xclip, or xsel)")

// newClipboardWriter returns the first available system clipboard writer, or
// an always-erroring writer when none is installed. Wayland hosts prefer
// wl-copy; X11 hosts fall back to xclip then xsel.
func newClipboardWriter() clipboardWriter {
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		if p, err := exec.LookPath("wl-copy"); err == nil {
			return &subprocessClipboard{path: p}
		}
	}
	if p, err := exec.LookPath("xclip"); err == nil {
		return &subprocessClipboard{path: p, args: []string{"-selection", "clipboard"}}
	}
	if p, err := exec.LookPath("xsel"); err == nil {
		return &subprocessClipboard{path: p, args: []string{"--clipboard", "--input"}}
	}
	return unavailableClipboard{}
}

// subprocessClipboard writes by piping text through stdin to an external tool,
// so the value never touches argv and needs no shell quoting.
type subprocessClipboard struct {
	path string
	args []string
}

func (c *subprocessClipboard) WriteText(text string) error {
	cmd := exec.Command(c.path, c.args...)
	cmd.Stdin = strings.NewReader(text)
	// Discard output so a chatty tool cannot corrupt the render surface.
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	return cmd.Run()
}

// unavailableClipboard is selected when no clipboard tool is present.
type unavailableClipboard struct{}

func (unavailableClipboard) WriteText(string) error { return errClipboardUnavailable }
