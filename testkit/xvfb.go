package testkit

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// XvfbPolicy controls how an XvfbHarness obtains a virtual X11 display.
type XvfbPolicy int

const (
	// XvfbPolicyAuto reuses the existing DISPLAY when set; otherwise
	// starts a new Xvfb instance.
	XvfbPolicyAuto XvfbPolicy = iota

	// XvfbPolicyDisplayOnly uses the existing DISPLAY only. Start
	// fails when DISPLAY is empty.
	XvfbPolicyDisplayOnly

	// XvfbPolicyXvfbOnly always starts a fresh Xvfb instance regardless
	// of whether DISPLAY is set.
	XvfbPolicyXvfbOnly
)

// String returns a human-readable policy name.
func (p XvfbPolicy) String() string {
	switch p {
	case XvfbPolicyAuto:
		return "auto"
	case XvfbPolicyDisplayOnly:
		return "display-only"
	case XvfbPolicyXvfbOnly:
		return "xvfb-only"
	default:
		return "unknown"
	}
}

// ErrXvfbUnavailable is returned when Xvfb cannot be started because
// the binary is not found on the system PATH.
var ErrXvfbUnavailable = errors.New("testkit: xvfb binary not found on PATH")

// ErrDisplayUnavailable is returned when no DISPLAY is set and the
// policy does not permit starting Xvfb.
var ErrDisplayUnavailable = errors.New("testkit: no DISPLAY set and policy does not allow Xvfb fallback")

// XvfbHarness manages an Xvfb process for X11 integration tests.
//
// It reuses an existing DISPLAY when the policy allows it, or starts
// Xvfb on a virtual display when needed. Close stops the Xvfb process
// if one was started.
//
// Check errors before side effects: Start fails fast when a required
// dependency (Xvfb binary) is missing.
type XvfbHarness struct {
	policy  XvfbPolicy
	display string
	cmd     *exec.Cmd
	started bool
}

// NewXvfbHarness creates an XvfbHarness with the given policy.
//
// Use XvfbPolicyAuto to reuse DISPLAY when available and fall back
// to Xvfb. Use XvfbPolicyDisplayOnly to require a real display.
// Use XvfbPolicyXvfbOnly to always run a virtual display.
func NewXvfbHarness(policy XvfbPolicy) *XvfbHarness {
	return &XvfbHarness{policy: policy}
}

// Display returns the DISPLAY string (e.g., ":99") established by
// Start. Returns the empty string until Start succeeds.
func (h *XvfbHarness) Display() string { return h.display }

// Started reports whether an Xvfb process was started (as opposed
// to reusing an existing DISPLAY).
func (h *XvfbHarness) Started() bool { return h.started }

// Policy returns the policy the harness was created with.
func (h *XvfbHarness) Policy() XvfbPolicy { return h.policy }

// Start prepares the display according to the configured policy.
//
// For XvfbPolicyAuto: reuses DISPLAY if set; otherwise starts Xvfb.
// For XvfbPolicyDisplayOnly: uses DISPLAY, fails if empty.
// For XvfbPolicyXvfbOnly: always starts Xvfb.
//
// Start fails before side effects when:
//   - The policy requires Xvfb but the binary is not found on PATH.
//   - The policy requires a real display but DISPLAY is empty.
//   - Xvfb start fails.
func (h *XvfbHarness) Start() error {
	switch h.policy {
	case XvfbPolicyDisplayOnly:
		return h.startDisplayOnly()
	case XvfbPolicyXvfbOnly:
		return h.startXvfb()
	case XvfbPolicyAuto:
		if d := os.Getenv("DISPLAY"); d != "" {
			h.display = d
			return nil
		}
		return h.startXvfb()
	default:
		return fmt.Errorf("testkit: unknown Xvfb policy %d", h.policy)
	}
}

// Close stops the Xvfb process if one was started by this harness.
// It does not unset or modify the DISPLAY environment variable.
func (h *XvfbHarness) Close() error {
	if h.cmd == nil || h.cmd.Process == nil {
		return nil
	}

	// Give XGB client goroutines time to finish their own close handshake before
	// the test display disappears. Killing Xvfb immediately can race xgb.Conn.Close
	// and panic inside the dependency on a double close of reqChan.
	time.Sleep(100 * time.Millisecond)

	if err := h.cmd.Process.Kill(); err != nil {
		// Process already exited.
		_ = err
	}
	if err := h.cmd.Wait(); err != nil {
		// Wait error after kill.
		_ = err
	}
	h.cmd = nil
	h.started = false
	return nil
}

// startDisplayOnly validates that DISPLAY is set.
func (h *XvfbHarness) startDisplayOnly() error {
	d := os.Getenv("DISPLAY")
	if d == "" {
		return ErrDisplayUnavailable
	}
	h.display = d
	return nil
}

// startXvfb checks for the Xvfb binary and starts it on a virtual
// display. Fails before side effects when the binary is missing.
func (h *XvfbHarness) startXvfb() error {
	// Fail before side effects: check Xvfb exists on PATH.
	path, err := exec.LookPath("Xvfb")
	if err != nil {
		return ErrXvfbUnavailable
	}

	readFD, writeFD, err := os.Pipe()
	if err != nil {
		return fmt.Errorf("testkit: Xvfb display pipe: %w", err)
	}
	defer func() {
		if cerr := readFD.Close(); cerr != nil {
			err = fmt.Errorf("testkit: Xvfb readfd close: %w", cerr)
		}
	}()

	cmd := exec.Command(path, "-displayfd", "3", "-screen", "0", "1024x768x24", "-nolisten", "tcp")
	cmd.ExtraFiles = []*os.File{writeFD}
	// Discard Xvfb output; it goes to stderr by default.
	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Start(); err != nil {
		if cerr := writeFD.Close(); cerr != nil && err == nil {
			err = cerr
		}
		return fmt.Errorf("testkit: Xvfb start failed: %w", err)
	}
	if err := writeFD.Close(); err != nil {
		return fmt.Errorf("testkit: Xvfb writefd close: %w", err)
	}

	displayCh := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		buf := make([]byte, 32)
		n, err := readFD.Read(buf)
		if err != nil {
			errCh <- err
			return
		}
		displayCh <- strings.TrimSpace(string(buf[:n]))
	}()

	select {
	case displayNum := <-displayCh:
		if displayNum == "" {
			if err := cmd.Process.Kill(); err != nil {
				// Process already exited.
				_ = err
			}
			if err := cmd.Wait(); err != nil {
				// Wait error after kill.
				_ = err
			}
			return fmt.Errorf("testkit: Xvfb did not report a display")
		}
		h.display = ":" + displayNum
		h.cmd = cmd
		h.started = true
		return nil
	case err := <-errCh:
		if kerr := cmd.Process.Kill(); kerr != nil {
			// Process already exited.
			_ = err
		}
		if werr := cmd.Wait(); werr != nil {
			// Wait error after kill.
			_ = err
		}
		return fmt.Errorf("testkit: Xvfb display read failed: %w", err)
	case <-time.After(2 * time.Second):
		if kerr := cmd.Process.Kill(); kerr != nil {
			// Process already exited.
			_ = err
		}
		if werr := cmd.Wait(); werr != nil {
			// Wait error after kill.
			_ = err
		}
		return fmt.Errorf("testkit: Xvfb did not become ready")
	}
}

// ParseDisplayNumber extracts the display number from an X11 display
// string (e.g., ":99" returns 99). Returns 0 and an error if the
// string does not contain a valid display number.
func ParseDisplayNumber(display string) (int, error) {
	// Accept formats: ":N", ":N.S", "host:N", "host:N.S"
	// We want the N part.
	if !strings.HasPrefix(display, ":") {
		// Might be "host:N" — find the colon.
		idx := strings.LastIndex(display, ":")
		if idx < 0 {
			return 0, fmt.Errorf("testkit: no colon in display string %q", display)
		}
		display = display[idx:]
	}
	// Strip screen suffix ".S"
	display = strings.TrimPrefix(display, ":")
	if idx := strings.IndexByte(display, '.'); idx >= 0 {
		display = display[:idx]
	}
	if display == "" {
		return 0, fmt.Errorf("testkit: empty display number in %q", display)
	}
	n, err := strconv.Atoi(display)
	if err != nil {
		return 0, fmt.Errorf("testkit: invalid display number %q: %w", display, err)
	}
	return n, nil
}
