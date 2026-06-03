package testkit

import (
	"errors"
	"os"
	"testing"
)

// ---------------------------------------------------------------------------
// XvfbPolicy tests
// ---------------------------------------------------------------------------

func TestXvfbPolicyString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		policy XvfbPolicy
		want   string
	}{
		{XvfbPolicyAuto, "auto"},
		{XvfbPolicyDisplayOnly, "display-only"},
		{XvfbPolicyXvfbOnly, "xvfb-only"},
		{XvfbPolicy(99), "unknown"},
	}

	for _, tt := range tests {
		got := tt.policy.String()
		if got != tt.want {
			t.Errorf("XvfbPolicy(%d).String() = %q, want %q", tt.policy, got, tt.want)
		}
	}
}

// ---------------------------------------------------------------------------
// XvfbHarness — DisplayOnly policy
// ---------------------------------------------------------------------------

func TestXvfbHarnessDisplayOnlyWithDisplay(t *testing.T) {
	// Set DISPLAY, then restore.
	old := os.Getenv("DISPLAY")
	os.Setenv("DISPLAY", ":99")
	defer os.Setenv("DISPLAY", old)

	h := NewXvfbHarness(XvfbPolicyDisplayOnly)

	if err := h.Start(); err != nil {
		t.Fatalf("Start: unexpected error: %v", err)
	}
	defer h.Close()

	if h.Display() != ":99" {
		t.Errorf("Display = %q, want %q", h.Display(), ":99")
	}
	if h.Started() {
		t.Error("Expected Started()=false for reused display")
	}
}

func TestXvfbHarnessDisplayOnlyEmptyDisplay(t *testing.T) {
	old := os.Getenv("DISPLAY")
	os.Unsetenv("DISPLAY")
	defer os.Setenv("DISPLAY", old)

	h := NewXvfbHarness(XvfbPolicyDisplayOnly)

	err := h.Start()
	if err == nil {
		t.Fatal("expected error for empty DISPLAY with DisplayOnly policy")
	}
	if !errors.Is(err, ErrDisplayUnavailable) {
		t.Errorf("error = %v, want %v", err, ErrDisplayUnavailable)
	}
	if h.Display() != "" {
		t.Errorf("Display = %q, want empty", h.Display())
	}
}

// ---------------------------------------------------------------------------
// XvfbHarness — Auto policy
// ---------------------------------------------------------------------------

func TestXvfbHarnessAutoReusesDisplay(t *testing.T) {
	old := os.Getenv("DISPLAY")
	os.Setenv("DISPLAY", ":42")
	defer os.Setenv("DISPLAY", old)

	h := NewXvfbHarness(XvfbPolicyAuto)

	if err := h.Start(); err != nil {
		t.Fatalf("Start: unexpected error: %v", err)
	}
	defer h.Close()

	if h.Display() != ":42" {
		t.Errorf("Display = %q, want %q", h.Display(), ":42")
	}
	if h.Started() {
		t.Error("Expected Started()=false for reused display")
	}
}

func TestXvfbHarnessAutoFallsBackToXvfb(t *testing.T) {
	old := os.Getenv("DISPLAY")
	os.Unsetenv("DISPLAY")
	defer os.Setenv("DISPLAY", old)

	h := NewXvfbHarness(XvfbPolicyAuto)

	// When DISPLAY is unset, Auto policy falls back to Xvfb.
	// If Xvfb is available on PATH, Start should succeed and start
	// a virtual display. If Xvfb is unavailable, Start should fail
	// with ErrXvfbUnavailable (fast fail, no side effects).
	err := h.Start()
	if err != nil {
		if !errors.Is(err, ErrXvfbUnavailable) {
			t.Fatalf("Start: unexpected error: %v", err)
		}
		// Xvfb not on PATH — expected for non-X11 CI.
		if h.Display() != "" {
			t.Errorf("Display = %q, want empty after failure", h.Display())
		}
		if h.Started() {
			t.Error("Expected Started()=false when Xvfb unavailable")
		}
		return
	}
	defer h.Close()

	// Xvfb started successfully.
	if h.Display() == "" {
		t.Error("Display() is empty after successful start")
	}
	if !h.Started() {
		t.Error("Expected Started()=true when Xvfb was started")
	}
}

// ---------------------------------------------------------------------------
// XvfbHarness — XvfbOnly policy
// ---------------------------------------------------------------------------

func TestXvfbHarnessXvfbOnlyPolicy(t *testing.T) {
	// This test verifies XvfbOnly behavior regardless of whether
	// Xvfb is available on this system.

	h := NewXvfbHarness(XvfbPolicyXvfbOnly)

	err := h.Start()
	if err != nil {
		if !errors.Is(err, ErrXvfbUnavailable) {
			t.Fatalf("Start: unexpected error: %v", err)
		}
		// Xvfb not on PATH — expected for non-X11 CI.
		if h.Display() != "" {
			t.Errorf("Display = %q, want empty after failure", h.Display())
		}
		if h.Started() {
			t.Error("Expected Started()=false when Xvfb unavailable")
		}
		return
	}
	defer h.Close()

	// Xvfb started successfully.
	if h.Display() == "" {
		t.Error("Display() is empty after successful start")
	}
	if !h.Started() {
		t.Error("Expected Started()=true when Xvfb was started")
	}
}

// ---------------------------------------------------------------------------
// XvfbHarness — Close when not started
// ---------------------------------------------------------------------------

func TestXvfbHarnessCloseWithoutStart(t *testing.T) {
	t.Parallel()

	h := NewXvfbHarness(XvfbPolicyAuto)
	// Close on a harness that was never started should be a no-op.
	if err := h.Close(); err != nil {
		t.Errorf("Close: unexpected error: %v", err)
	}
}

func TestXvfbHarnessCloseWithReusedDisplay(t *testing.T) {
	old := os.Getenv("DISPLAY")
	os.Setenv("DISPLAY", ":0")
	defer os.Setenv("DISPLAY", old)

	h := NewXvfbHarness(XvfbPolicyAuto)
	if err := h.Start(); err != nil {
		t.Fatalf("Start: unexpected error: %v", err)
	}
	// Close when no process was started — no-op.
	if err := h.Close(); err != nil {
		t.Errorf("Close: unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// ParseDisplayNumber
// ---------------------------------------------------------------------------

func TestParseDisplayNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  int
		err   bool
	}{
		{":99", 99, false},
		{":0", 0, false},
		{":1", 1, false},
		{":99.0", 99, false},
		{":99.1", 99, false},
		{"localhost:99", 99, false},
		{"localhost:99.0", 99, false},
		{"host.example.com:42", 42, false},
		{":", 0, true},
		{"", 0, true},
		{"not-a-display", 0, true},
		{":abc", 0, true},
	}

	for _, tt := range tests {
		got, err := ParseDisplayNumber(tt.input)
		if tt.err {
			if err == nil {
				t.Errorf("ParseDisplayNumber(%q): expected error, got %d", tt.input, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseDisplayNumber(%q): unexpected error: %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseDisplayNumber(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

// ---------------------------------------------------------------------------
// ErrXvfbUnavailable sentinel
// ---------------------------------------------------------------------------

func TestErrXvfbUnavailableSentinel(t *testing.T) {
	t.Parallel()

	if ErrXvfbUnavailable.Error() != "testkit: xvfb binary not found on PATH" {
		t.Errorf("ErrXvfbUnavailable: unexpected message: %q", ErrXvfbUnavailable.Error())
	}
}

func TestErrDisplayUnavailableSentinel(t *testing.T) {
	t.Parallel()

	if ErrDisplayUnavailable.Error() != "testkit: no DISPLAY set and policy does not allow Xvfb fallback" {
		t.Errorf("ErrDisplayUnavailable: unexpected message: %q", ErrDisplayUnavailable.Error())
	}
}
