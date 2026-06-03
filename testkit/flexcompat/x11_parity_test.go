package flexcompat

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// CheckX11Env tests
// ---------------------------------------------------------------------------

func TestCheckX11Env_ReturnsErrorWhenNoDisplay(t *testing.T) {
	// Save and clear DISPLAY for this test.
	oldDisplay := os.Getenv("DISPLAY")
	os.Unsetenv("DISPLAY")
	defer os.Setenv("DISPLAY", oldDisplay)

	// We can't safely filter out Xvfb from PATH via env manipulation, so we rely on the fact
	// that when no DISPLAY is set and Xvfb is not on PATH, the function
	// must return ErrNoDisplay.
	result := CheckX11Env()

	// If Xvfb happens to be on PATH, the function returns nil.
	// Otherwise, it must return ErrNoDisplay.
	if result == nil {
		t.Log("CheckX11Env returned nil — Xvfb is available on this system")
		return
	}
	if !errors.Is(result, ErrNoDisplay) {
		t.Errorf("CheckX11Env = %v, want %v or nil", result, ErrNoDisplay)
	}
}

func TestCheckX11Env_SucceedsWithDisplay(t *testing.T) {
	oldDisplay := os.Getenv("DISPLAY")
	_ = os.Setenv("DISPLAY", ":99")
	defer os.Setenv("DISPLAY", oldDisplay)

	if err := CheckX11Env(); err != nil {
		t.Errorf("CheckX11Env with DISPLAY set: unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// RunX11Parity — nil fixture
// ---------------------------------------------------------------------------

func TestRunX11Parity_NilFixture(t *testing.T) {
	err := RunX11Parity(nil, nil)
	if err == nil {
		t.Fatal("expected error for nil fixture, got nil")
	}
	if !strings.Contains(err.Error(), "fixture entry is nil") {
		t.Errorf("error message missing fixture-nil hint: %v", err)
	}
}

// ---------------------------------------------------------------------------
// RunX11Parity — known-failure skipped
// ---------------------------------------------------------------------------

func TestRunX11Parity_KnownFailureSkipped(t *testing.T) {
	fx := &FixtureEntry{
		ID:        "kf-skip-test",
		Source:    "local:t",
		Status:    StatusKnownFailure,
		Viewport:  Viewport{Width: 100, Height: 100},
		Tree:      json.RawMessage(`{}`),
		X11Parity: false,
		KnownFailure: &KnownFailure{
			Reason:           "Skip parity",
			ExpectedBrowser:  "works",
			CurrentToolkit:   "broken",
			AffectedBehavior: "layout",
			RemovalCondition: "fix it",
		},
	}

	// Must return nil regardless of X11 availability.
	err := RunX11Parity(fx, nil)
	if err != nil {
		t.Errorf("known-failure fixture should skip parity, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// RunX11Parity — supported fixture without x11Parity
// ---------------------------------------------------------------------------

func TestRunX11Parity_SupportedMissingX11Parity(t *testing.T) {
	fx := &FixtureEntry{
		ID:            "no-x11-parity",
		Source:        "local:t",
		Status:        StatusSupported,
		Viewport:      Viewport{Width: 100, Height: 100},
		Tree:          json.RawMessage(`{"kind":"rect"}`),
		ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 50, Height: 50}},
		GoldenPath:    "t.png",
		X11Parity:     false,
	}

	err := RunX11Parity(fx, nil)
	if err == nil {
		t.Fatal("expected error for supported fixture without x11Parity, got nil")
	}
	if !strings.Contains(err.Error(), "x11Parity=true") {
		t.Errorf("error should mention x11Parity=true, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// RunX11Parity — X11 unavailable
// ---------------------------------------------------------------------------

func TestRunX11Parity_FailsWhenX11Unavailable(t *testing.T) {
	oldDisplay := os.Getenv("DISPLAY")
	os.Unsetenv("DISPLAY")
	defer os.Setenv("DISPLAY", oldDisplay)

	fx := &FixtureEntry{
		ID:            "x11-unavailable-test",
		Source:        "local:t",
		Status:        StatusSupported,
		Viewport:      Viewport{Width: 100, Height: 100},
		Tree:          json.RawMessage(`{"kind":"rect"}`),
		ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 50, Height: 50}},
		GoldenPath:    "t.png",
		X11Parity:     true,
	}

	err := RunX11Parity(fx, nil)
	// If Xvfb is available on PATH, the function returns nil.
	if err == nil {
		t.Log("X11 env available — skipping X11-unavailable assertion")
		return
	}
	if !strings.Contains(err.Error(), "no X11 display available") {
		t.Errorf("error should mention X11 unavailability: %v", err)
	}
}

// ---------------------------------------------------------------------------
// RunX11Parity — with fake capture callback
// ---------------------------------------------------------------------------

func TestRunX11Parity_FakeCaptureMatchingPixels(t *testing.T) {
	oldDisplay := os.Getenv("DISPLAY")
	_ = os.Setenv("DISPLAY", ":99")
	defer os.Setenv("DISPLAY", oldDisplay)

	fx := &FixtureEntry{
		ID:            "fake-match",
		Source:        "local:t",
		Status:        StatusSupported,
		Viewport:      Viewport{Width: 4, Height: 4},
		Tree:          json.RawMessage(`{"kind":"rect","style":{"background":"rgba(128,0,0,255)"}}`),
		ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 4, Height: 4}},
		GoldenPath:    "t.png",
		X11Parity:     true,
	}

	// Fake X11 capture returns the exact same pixels the headless
	// renderer will produce, so parity passes.
	fakeCapture := func(width, height int) ([]byte, error) {
		// Return a buffer matching the headless result: 4x4 RGBA.
		// The rect fixture will render a 4x4 red rect.
		pixels := make([]byte, width*height*4)
		for i := 0; i < len(pixels); i += 4 {
			pixels[i+0] = 128
			pixels[i+1] = 0
			pixels[i+2] = 0
			pixels[i+3] = 255
		}
		return pixels, nil
	}

	err := RunX11Parity(fx, fakeCapture)
	if err != nil {
		t.Errorf("expected matching pixels to pass parity, got: %v", err)
	}
}

func TestRunX11Parity_FakeCaptureMismatchFails(t *testing.T) {
	oldDisplay := os.Getenv("DISPLAY")
	_ = os.Setenv("DISPLAY", ":99")
	defer os.Setenv("DISPLAY", oldDisplay)

	fx := &FixtureEntry{
		ID:            "fake-mismatch",
		Source:        "local:t",
		Status:        StatusSupported,
		Viewport:      Viewport{Width: 2, Height: 2},
		Tree:          json.RawMessage(`{"kind":"rect","style":{"background":"rgba(0,0,255,255)"}}`),
		ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 2, Height: 2}},
		GoldenPath:    "t.png",
		X11Parity:     true,
	}

	// Fake X11 capture returns all-white pixels which differ from
	// the headless blue rect, so parity must fail.
	fakeCapture := func(width, height int) ([]byte, error) {
		pixels := make([]byte, width*height*4)
		for i := range pixels {
			pixels[i] = 255 // all white
		}
		return pixels, nil
	}

	err := RunX11Parity(fx, fakeCapture)
	if err == nil {
		t.Fatal("expected parity error for mismatched pixels, got nil")
	}
	if !strings.Contains(err.Error(), "x11 parity") {
		t.Errorf("error should mention x11 parity, got: %v", err)
	}
	if !strings.Contains(err.Error(), "pixel") {
		t.Errorf("error should mention specific pixel, got: %v", err)
	}
}

func TestRunX11Parity_FakeCaptureSizeMismatchFails(t *testing.T) {
	oldDisplay := os.Getenv("DISPLAY")
	_ = os.Setenv("DISPLAY", ":99")
	defer os.Setenv("DISPLAY", oldDisplay)

	fx := &FixtureEntry{
		ID:            "size-mismatch",
		Source:        "local:t",
		Status:        StatusSupported,
		Viewport:      Viewport{Width: 2, Height: 2},
		Tree:          json.RawMessage(`{"kind":"rect"}`),
		ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 2, Height: 2}},
		GoldenPath:    "t.png",
		X11Parity:     true,
	}

	// Fake X11 capture returns pixels of wrong size.
	fakeCapture := func(width, height int) ([]byte, error) {
		return make([]byte, width*height*2), nil // wrong size!
	}

	err := RunX11Parity(fx, fakeCapture)
	if err == nil {
		t.Fatal("expected parity error for size mismatch, got nil")
	}
	if !strings.Contains(err.Error(), "pixel buffer length") {
		t.Errorf("error should mention buffer length, got: %v", err)
	}
}

func TestRunX11Parity_FakeCaptureErrorPropagates(t *testing.T) {
	oldDisplay := os.Getenv("DISPLAY")
	_ = os.Setenv("DISPLAY", ":99")
	defer os.Setenv("DISPLAY", oldDisplay)

	fx := &FixtureEntry{
		ID:            "capture-error",
		Source:        "local:t",
		Status:        StatusSupported,
		Viewport:      Viewport{Width: 2, Height: 2},
		Tree:          json.RawMessage(`{"kind":"rect"}`),
		ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 2, Height: 2}},
		GoldenPath:    "t.png",
		X11Parity:     true,
	}

	// Fake capture returns an error.
	fakeCapture := func(width, height int) ([]byte, error) {
		return nil, errors.New("capture failed")
	}

	err := RunX11Parity(fx, fakeCapture)
	if err == nil {
		t.Fatal("expected error for failing capture callback, got nil")
	}
	if !strings.Contains(err.Error(), "capture X11 pixels") {
		t.Errorf("error should mention capture failure, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// RunX11Parity — build tree error propagation
// ---------------------------------------------------------------------------

func TestRunX11Parity_InvalidTreeFails(t *testing.T) {
	oldDisplay := os.Getenv("DISPLAY")
	_ = os.Setenv("DISPLAY", ":99")
	defer os.Setenv("DISPLAY", oldDisplay)

	fx := &FixtureEntry{
		ID:            "bad-tree",
		Source:        "local:t",
		Status:        StatusSupported,
		Viewport:      Viewport{Width: 100, Height: 100},
		Tree:          json.RawMessage(`{invalid`),
		ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 50, Height: 50}},
		GoldenPath:    "t.png",
		X11Parity:     true,
	}

	err := RunX11Parity(fx, nil)
	if err == nil {
		t.Fatal("expected error for invalid tree, got nil")
	}
	if !strings.Contains(err.Error(), "build tree") {
		t.Errorf("error should mention build tree failure, got: %v", err)
	}
}

func TestRunX11Parity_UnknownKindFails(t *testing.T) {
	oldDisplay := os.Getenv("DISPLAY")
	_ = os.Setenv("DISPLAY", ":99")
	defer os.Setenv("DISPLAY", oldDisplay)

	fx := &FixtureEntry{
		ID:            "unknown-kind",
		Source:        "local:t",
		Status:        StatusSupported,
		Viewport:      Viewport{Width: 100, Height: 100},
		Tree:          json.RawMessage(`{"kind":"bogus"}`),
		ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 50, Height: 50}},
		GoldenPath:    "t.png",
		X11Parity:     true,
	}

	err := RunX11Parity(fx, nil)
	if err == nil {
		t.Fatal("expected error for unknown node kind, got nil")
	}
	if !strings.Contains(err.Error(), "build tree") {
		t.Errorf("error should mention build tree, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// ErrNoDisplay sentinel
// ---------------------------------------------------------------------------

func TestErrNoDisplaySentinel(t *testing.T) {
	if ErrNoDisplay.Error() != "flexcompat: no X11 display available (set DISPLAY or install Xvfb)" {
		t.Errorf("ErrNoDisplay message mismatch: %q", ErrNoDisplay.Error())
	}
}

// ---------------------------------------------------------------------------
// Integration: canonical fixtures have x11Parity=true
// ---------------------------------------------------------------------------

func TestX11Parity_CanonicalFixturesHaveX11Parity(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	canonicalIDs := []string{
		"canonical-two-column",
		"canonical-4x4-grid",
		"canonical-horizontal-center",
		"canonical-vertical-center",
		"canonical-both-axis-center",
		"canonical-order",
		"canonical-baseline",
	}

	byID := make(map[string]FixtureEntry)
	for _, fx := range m.Fixtures {
		byID[fx.ID] = fx
	}

	for _, id := range canonicalIDs {
		fx, ok := byID[id]
		if !ok {
			t.Errorf("missing canonical fixture %q in manifest", id)
			continue
		}
		if !fx.X11Parity {
			t.Errorf("canonical fixture %q must have x11Parity=true", id)
		}
		if fx.Status != StatusSupported {
			t.Errorf("canonical fixture %q must be supported, got %q", id, fx.Status)
		}
	}
}

func TestX11Parity_KnownFailuresDoNotHaveParity(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	for _, fx := range m.Fixtures {
		if fx.Status != StatusKnownFailure {
			continue
		}
		if fx.X11Parity {
			t.Errorf("known-failure fixture %q must not have x11Parity=true", fx.ID)
		}
	}
}
