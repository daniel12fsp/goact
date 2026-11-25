//go:build wayland && !x11 && cgo

package wayland

import (
	"bytes"
	"context"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"
	display "toolkit/displayer"
)

func TestNativeTransport(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	binary := filepath.Join(t.TempDir(), "wayland-server")
	compile := exec.CommandContext(ctx, "cc", "-std=c11", "-Wall", "-Wextra", "-Werror", "tests/server.c", "layer-shell.c", "xdg-shell.c", "-lwayland-server", "-o", binary)
	if out, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("compile server: %v\n%s", err, out)
	}
	pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	child := os.NewFile(uintptr(pair[1]), "wayland-server")

	var output bytes.Buffer
	server := exec.CommandContext(ctx, binary)
	server.ExtraFiles = []*os.File{child}
	server.Stdout = &output
	server.Stderr = &output
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	if err := child.Close(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WAYLAND_SOCKET", strconv.Itoa(pair[0]))
	b := NewBackend().(*backend)
	defer func() {
		if err := b.Close(); err != nil {
			t.Error(err)
		}
		if err := server.Wait(); err != nil {
			t.Errorf("server: %v\n%s", err, &output)
		}
	}()
	if err := b.Init(nil); err != nil {
		t.Fatal(err)
	}
	for _, opts := range []display.BarOptions{{Width: 2, Height: 2, Transparent: true}, {Width: 0, Height: 2, WindowRole: display.WindowRoleBar, Position: display.PositionBottom}, {Width: 2, Height: 2, WindowRole: display.WindowRoleBar, Position: display.PositionTop}} {
		result, err := b.CreateBar(opts)
		if err != nil {
			t.Fatal(err)
		}
		s := result.(*surface)
		if !s.native.configured() || s.native.closed() {
			t.Fatal("initial configure")
		}
		if s.GetWidth() == 0 || s.GetHeight() != 2 {
			t.Fatal("configured size")
		}
		if err := s.native.inputRegion([]image.Rectangle{image.Rect(0, 0, 1, 1)}); err != nil {
			t.Fatal(err)
		}
		if err := s.Update(image.NewRGBA(image.Rect(0, 0, s.GetWidth(), 2)), nil, nil, nil); err != nil {
			t.Fatal(err)
		}
		if err := s.Show(); err != nil {
			t.Fatal(err)
		}
		tick(t, b)
		tick(t, b)
		if s.dirty {
			t.Fatal("not presented")
		}
		checkNativeTooltip(t, b, s)
		checkNativePopup(t, b, s)
		if err := s.Hide(); err != nil {
			t.Fatal(err)
		}
		tick(t, b)
		if err := s.Show(); err != nil {
			t.Fatal(err)
		}
		for range 4 {
			tick(t, b)
		}
		if !s.native.configured() {
			t.Fatal("remap configure")
		}
		if err := s.SetSize(3, 3); err != nil {
			t.Fatal(err)
		}
		tick(t, b)
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
	// Explicit output selection must survive the Go/cgo boundary. With width
	// negotiated by the server, each output has a distinct configured width.
	for _, tc := range []struct {
		name  string
		width int
	}{{"DP-1", 2560}, {"HDMI-A-1", 1920}} {
		s, err := b.CreateBar(display.BarOptions{MonitorID: tc.name, Height: 2, WindowRole: display.WindowRoleBar, Position: display.PositionTop})
		if err != nil {
			t.Fatal(err)
		}
		if s.GetWidth() != tc.width {
			t.Fatalf("output %s: width %d, want %d", tc.name, s.GetWidth(), tc.width)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := b.CreateBar(display.BarOptions{MonitorID: "missing", Height: 2}); err == nil {
		t.Fatal("unknown output silently accepted")
	}
	// Exercise native validation errors without requiring allocation failures.
	result, err := b.CreateBar(display.BarOptions{Width: 1, Height: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := result.(*surface).native.present([]byte{0}, 1, 1); err == nil {
		t.Fatal("invalid SHM length accepted")
	}
	if err := b.conn.step(); err == nil {
		t.Fatal("native failure not propagated")
	}
}

func TestNativeConnectFailure(t *testing.T) {
	t.Setenv("WAYLAND_SOCKET", "")
	t.Setenv("WAYLAND_DISPLAY", filepath.Join(t.TempDir(), "missing"))
	if err := NewBackend().Init(nil); err == nil {
		t.Fatal("connected to missing display")
	}
}

// Keep the harness outside the cgo translation units: it accesses private C
// callbacks without exposing test-only entry points in the production bridge.
func TestNativeBridge(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	binary := filepath.Join(t.TempDir(), "native-test")
	compile := exec.CommandContext(ctx, "cc", "-std=c11", "-Wall", "-Wextra", "-Werror", "tests/native.c", "layer-shell.c", "xdg-shell.c", "-lwayland-client", "-lxkbcommon", "-o", binary)
	if out, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("compile native harness: %v\n%s", err, out)
	}
	if out, err := exec.CommandContext(ctx, binary).CombinedOutput(); err != nil {
		t.Fatalf("native harness: %v\n%s", err, out)
	}
}
