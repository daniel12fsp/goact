//go:build !nox11

package tray

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/BurntSushi/xgb/xproto"
)

func TestGetTrayAtomWithoutConnectionReturnsError(t *testing.T) {
	h := NewHost(16, 0, 36)

	_, err := h.getTrayAtom()
	if !errors.Is(err, ErrNoX11Connection) {
		t.Fatalf("getTrayAtom error = %v, want ErrNoX11Connection", err)
	}
}

func TestHandleSelectionClearUsesCachedAtomWithoutConnection(t *testing.T) {
	h := NewHost(16, 0, 36)
	h.trayAtom = xproto.Atom(123)
	h.owning = true

	h.handleSelectionClear(xproto.SelectionClearEvent{Selection: xproto.Atom(123)})

	if h.owning {
		t.Fatal("owning = true, want false after matching SelectionClear")
	}
}

func TestHandleSelectionClearIgnoresOtherSelectionWithoutConnection(t *testing.T) {
	h := NewHost(16, 0, 36)
	h.trayAtom = xproto.Atom(123)
	h.owning = true

	h.handleSelectionClear(xproto.SelectionClearEvent{Selection: xproto.Atom(456)})

	if !h.owning {
		t.Fatal("owning = false, want true after non-matching SelectionClear")
	}
}

func TestStoppedHostHandlersIgnoreX11EventsWithoutConnection(t *testing.T) {
	h := NewHost(16, 0, 36)
	h.trayAtom = xproto.Atom(123)
	h.atoms = map[string]xproto.Atom{AtomNetSystemTrayOpcode: xproto.Atom(456)}
	h.ownerWindow = xproto.Window(10)
	h.barWindow = xproto.Window(20)
	h.icons = iconList{newTrayIcon(xproto.Window(30), "icon")}

	h.handleEvent(xproto.ClientMessageEvent{Type: xproto.Atom(456), Window: xproto.Window(10)})
	h.handleEvent(xproto.ConfigureRequestEvent{Window: xproto.Window(30)})
	h.handleEvent(xproto.ReparentNotifyEvent{Window: xproto.Window(30), Parent: xproto.Window(99)})
	h.handleEvent(xproto.DestroyNotifyEvent{Window: xproto.Window(30)})
	h.handleEvent(xproto.SelectionClearEvent{Selection: xproto.Atom(123)})
}

func TestDockIconIgnoredWithoutConnection(t *testing.T) {
	h := NewHost(16, 0, 36)
	h.started = true
	h.owning = true
	h.barWindow = xproto.Window(20)

	h.dockIcon(xproto.Window(30))

	if len(h.icons) != 0 {
		t.Fatalf("icons len = %d, want 0", len(h.icons))
	}
}

func TestDiagnosticErrorPrintedWhenEnabled(t *testing.T) {
	h := NewHost(16, 0, 36)
	var buf bytes.Buffer
	h.SetDiagnosticWriter(&buf)

	h.emitDiagnosticErrorLocked("tray_test_error", errors.New("boom"), "window=%d", 42)

	out := buf.String()
	if !strings.Contains(out, "operation=tray_test_error") {
		t.Fatalf("diagnostic missing operation: %q", out)
	}
	if !strings.Contains(out, "severity=error") {
		t.Fatalf("diagnostic missing severity: %q", out)
	}
	if !strings.Contains(out, "error=\"boom\"") {
		t.Fatalf("diagnostic missing error: %q", out)
	}
}

func TestDiagnosticErrorSilentWhenDisabled(t *testing.T) {
	h := NewHost(16, 0, 36)
	var buf bytes.Buffer
	h.SetDiagnosticWriter(&buf)
	h.SetDiagnosticWriter(nil)

	h.emitDiagnosticErrorLocked("tray_test_error", errors.New("boom"), "window=%d", 42)

	if out := buf.String(); out != "" {
		t.Fatalf("diagnostic output = %q, want empty", out)
	}
}

func TestCheckDeadDockInitializesMap(t *testing.T) {
	h := NewHost(16, 0, 36)
	h.deadDock = nil

	if h.checkDeadDock(xproto.Window(30)) {
		t.Fatal("checkDeadDock = true without connection, want false")
	}
	if h.deadDock[xproto.Window(30)] != 1 {
		t.Fatalf("deadDock attempts = %d, want 1", h.deadDock[xproto.Window(30)])
	}
}

func TestRecoverExistingIconsInactiveDiagnostic(t *testing.T) {
	h := NewHost(16, 0, 36)
	var buf bytes.Buffer
	h.SetDiagnosticWriter(&buf)

	h.recoverExistingIconsLocked()

	out := buf.String()
	if !strings.Contains(out, "operation=tray_recovery_skip") {
		t.Fatalf("diagnostic missing recovery skip: %q", out)
	}
}

func TestStartResetsRestartStateBeforeX11Connect(t *testing.T) {
	h := NewHost(16, 0, 36)
	h.icons = iconList{newTrayIcon(xproto.Window(30), "stale")}
	h.deadDock[xproto.Window(31)] = 2
	h.started = true

	if err := h.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if len(h.icons) != 0 {
		t.Fatalf("icons len after Stop = %d, want 0", len(h.icons))
	}
	if h.deadDock != nil {
		t.Fatalf("deadDock after Stop = %#v, want nil", h.deadDock)
	}
}

func TestPixelCaptureErrorLogsOncePerIcon(t *testing.T) {
	h := NewHost(16, 0, 36)
	var buf bytes.Buffer
	h.SetDiagnosticWriter(&buf)
	icon := newTrayIcon(xproto.Window(30), "demo")

	h.emitPixelCaptureErrorLocked(icon, "tray_item_pixels_get_image", errors.New("boom"), "window=%d", icon.window)
	h.emitPixelCaptureErrorLocked(icon, "tray_item_pixels_get_image", errors.New("boom"), "window=%d", icon.window)

	out := buf.String()
	if got := strings.Count(out, "operation=tray_item_pixels_get_image"); got != 1 {
		t.Fatalf("pixel capture diagnostics = %d, want 1; output=%q", got, out)
	}
	if icon.pixelCaptureFailures != 2 {
		t.Fatalf("pixel capture failures = %d, want 2", icon.pixelCaptureFailures)
	}
}

// ── Benchmarks ──

func BenchmarkConvertToRGBA_Depth24(b *testing.B) {
	raw := make([]byte, 256*4) // 16x16 icon at 4bpp
	b.ResetTimer()
	for b.Loop() {
		convertToRGBA(raw, 24, 16, 16)
	}
}

func BenchmarkConvertToRGBA_Depth32(b *testing.B) {
	raw := make([]byte, 256*4)
	b.ResetTimer()
	for b.Loop() {
		convertToRGBA(raw, 32, 16, 16)
	}
}

func BenchmarkIconListFindIndex(b *testing.B) {
	list := iconList{
		newTrayIcon(xproto.Window(1), "a"),
		newTrayIcon(xproto.Window(2), "b"),
		newTrayIcon(xproto.Window(3), "c"),
		newTrayIcon(xproto.Window(4), "d"),
		newTrayIcon(xproto.Window(5), "e"),
	}
	b.ResetTimer()
	for b.Loop() {
		list.findIndex(xproto.Window(5))
	}
}

func TestConvertToRGBAUsesFourByteStrideForDepth24(t *testing.T) {
	raw := []byte{
		1, 2, 3, 0,
		4, 5, 6, 0,
	}

	got := convertToRGBA(raw, 24, 2, 1)
	want := []byte{
		3, 2, 1, 255,
		6, 5, 4, 255,
	}
	if len(got) != len(want) {
		t.Fatalf("rgba len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rgba[%d] = %d, want %d; rgba=%v", i, got[i], want[i], got)
		}
	}
}
