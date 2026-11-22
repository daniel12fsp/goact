//go:build integration && wayland && !x11 && cgo

package wayland_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	bar "bar"
	module "bar/components"
	baricons "bar/icons"
	"toolkit/apputil"
	display "toolkit/displayer"
	"toolkit/displayer/wayland"
	"toolkit/monitor"
)

func TestSwayLifecycle(t *testing.T) {
	if os.Getenv("GOACT_HEADLESS_SWAY") != "1" {
		t.Skip("run with python3 test/wayland/run.py (never target a host compositor)")
	}
	if os.Getenv("DISPLAY") != "" {
		t.Fatal("DISPLAY must be unset")
	}
	runtime := os.Getenv("XDG_RUNTIME_DIR")
	info, err := os.Stat(runtime)
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("runtime must be private (0700): %v, %v", info, err)
	}
	if filepath.Dir(os.Getenv("SWAYSOCK")) != runtime {
		t.Fatal("Sway IPC must be inside private runtime")
	}
	for _, test := range []struct {
		name     string
		role     display.WindowRole
		position display.Position
		width    int
	}{
		{"panel-top", display.WindowRoleBar, display.PositionTop, 0},
		{"panel-bottom", display.WindowRoleBar, display.PositionBottom, 0},
		{"normal-overlay", display.WindowRoleNormal, display.PositionTop, 240},
	} {
		t.Run(test.name, func(t *testing.T) {
			backend := wayland.NewBackend()
			if backend.Name() != "wayland" {
				t.Fatalf("unexpected backend: %s", backend.Name())
			}
			check(t, backend.Init(&display.Config{}))
			t.Cleanup(func() { check(t, backend.Close()) })
			surface, err := backend.CreateBar(display.BarOptions{
				WindowRole: test.role, Position: test.position, Width: test.width, Height: 32,
			})
			check(t, err)
			t.Cleanup(func() { check(t, surface.Close()) })
			width := test.width
			if width == 0 {
				width = 800
			}
			if surface.GetWidth() != width || surface.GetHeight() != 32 {
				t.Fatalf("configure: got %dx%d, want %dx32", surface.GetWidth(), surface.GetHeight(), width)
			}
			frame := image.NewRGBA(image.Rect(0, 0, width, 32))
			draw.Draw(frame, frame.Bounds(), image.NewUniform(color.RGBA{R: 120, G: 60, B: 30, A: 255}), image.Point{}, draw.Src)
			check(t, surface.Update(frame, nil, nil, nil))
			check(t, surface.Show())
			pump(t, backend, 150*time.Millisecond)
			reserved := test.role == display.WindowRoleBar
			assertWorkspace(t, reserved, test.position)
			point := image.Pt(400, 300)
			if reserved {
				point.Y = 16
				if test.position == display.PositionBottom {
					point.Y = 584
				}
			}
			assertPixel(t, point, true)

			if !reserved {
				assertKeyboard(t, backend)
			}
			check(t, surface.SetSize(width, 48))
			check(t, surface.Invalidate())
			pump(t, backend, 100*time.Millisecond)
			if surface.GetWidth() != width || surface.GetHeight() != 48 {
				t.Fatalf("resize: got %dx%d, want %dx48", surface.GetWidth(), surface.GetHeight(), width)
			}
			check(t, surface.SetSize(width, 32))
			pump(t, backend, 100*time.Millisecond)
			check(t, surface.Hide())
			pump(t, backend, 100*time.Millisecond)
			// Sway 1.7 retains the exclusive zone on unmap. Visibility is
			// verified through screencopy, not inferred from workspace geometry.
			assertPixel(t, point, false)
			check(t, surface.Show())
			pump(t, backend, 150*time.Millisecond)
			assertWorkspace(t, reserved, test.position)
			assertPixel(t, point, true)
			t.Run("pointer", func(t *testing.T) { assertPointer(t, backend, point) })
			if !reserved {
				assertKeyboard(t, backend)
			}
			check(t, surface.Close())
			check(t, surface.Close())
			pump(t, backend, 100*time.Millisecond)
			assertWorkspace(t, false, test.position)
			assertPixel(t, point, false)
			check(t, backend.Close())
			check(t, backend.Close())
			check(t, backend.Init(&display.Config{}))
			check(t, backend.Close())
		})
	}
	t.Run("output-binding", assertOutputBinding)
	t.Run("bar-workspace-isolation", assertMonitorWorkspaceNumbers)
}

func assertMonitorWorkspaceNumbers(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	command := "focus output HEADLESS-1; workspace 3; focus output HEADLESS-2; workspace 2"
	if out, err := exec.CommandContext(ctx, "swaymsg", "-r", command).CombinedOutput(); err != nil {
		t.Fatalf("configure monitor workspaces: %v: %s", err, out)
	}
	outputs, err := monitor.GetMonitors()
	check(t, err)
	infos := make([]bar.MonitorInfo, 0, len(outputs))
	for _, output := range outputs {
		infos = append(infos, bar.MonitorInfo{
			ID: output.ID, Name: output.Name, Width: output.Width, Height: output.Height,
			X: output.X, Y: output.Y, Primary: output.Primary, Scale: output.Scale,
		})
	}
	bar.SetMonitorInfos(infos)
	t.Cleanup(func() { bar.SetMonitorInfos(nil) })
	first := bar.NewForMonitor("HEADLESS-1", nil, false, false)
	check(t, first.Start(ctx))
	t.Cleanup(func() { check(t, first.Stop()) })
	firstRuntime, err := apputil.NewFrameworkRuntime(first, baricons.NewImageProvider(), apputil.RuntimeConfig{})
	check(t, err)
	t.Cleanup(func() { check(t, firstRuntime.Close()) })
	assertBarWorkspaceNumber(t, first, "3")

	second := bar.NewForMonitor("HEADLESS-2", nil, false, false)
	check(t, second.Start(ctx))
	t.Cleanup(func() { check(t, second.Stop()) })
	secondRuntime, err := apputil.NewFrameworkRuntime(second, baricons.NewImageProvider(), apputil.RuntimeConfig{})
	check(t, err)
	t.Cleanup(func() { check(t, secondRuntime.Close()) })
	// Exercise the real app lifecycle and repeated rendering after both bars
	// exist: configuring the second must never overwrite the first's output.
	for range 3 {
		assertBarWorkspaceNumber(t, first, "3")
		assertBarWorkspaceNumber(t, second, "2")
	}
}

func assertBarWorkspaceNumber(t *testing.T, instance *bar.Bar, want string) {
	t.Helper()
	tree, err := instance.Render(context.Background())
	check(t, err)
	var labels []string
	var visit func(*module.Node, bool)
	visit = func(node *module.Node, inWorkspace bool) {
		if node == nil {
			return
		}
		inWorkspace = inWorkspace || node.ModuleName == "workspace"
		if inWorkspace && node.Type == module.NodeText {
			labels = append(labels, node.Text)
		}
		for _, child := range node.Children {
			visit(child, inWorkspace)
		}
	}
	visit(tree.Root, false)
	if len(labels) != 1 || labels[0] != want {
		t.Fatalf("rendered workspace labels = %v, want [%s]", labels, want)
	}
}

func assertOutputBinding(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	command := "create_output; output HEADLESS-2 mode 640x480 position 800 0"
	if out, err := exec.CommandContext(ctx, "swaymsg", "-r", command).CombinedOutput(); err != nil {
		t.Fatalf("configure second output: %v: %s", err, out)
	}
	backend := wayland.NewBackend()
	check(t, backend.Init(nil))
	defer func() { check(t, backend.Close()) }()
	for _, tc := range []struct {
		name  string
		width int
	}{{"HEADLESS-1", 800}, {"HEADLESS-2", 640}} {
		surface, err := backend.CreateBar(display.BarOptions{
			MonitorID: tc.name, WindowRole: display.WindowRoleBar,
			Position: display.PositionTop, Height: 32,
		})
		check(t, err)
		if surface.GetWidth() != tc.width {
			t.Fatalf("output %s: width %d, want %d", tc.name, surface.GetWidth(), tc.width)
		}
		frame := image.NewRGBA(image.Rect(0, 0, tc.width, 32))
		check(t, surface.Update(frame, nil, nil, nil))
		check(t, surface.Show())
	}
	pump(t, backend, 150*time.Millisecond)
	var workspaces []struct {
		Output string
		Rect   struct{ Y int }
	}
	swayJSON(t, "get_workspaces", &workspaces)
	for _, ws := range workspaces {
		if ws.Rect.Y != 32 {
			t.Fatalf("output %s: workspace y=%d, want one 32px panel", ws.Output, ws.Rect.Y)
		}
	}
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func pump(t *testing.T, backend display.Backend, duration time.Duration) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()
	if err := backend.ProcessEvents(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("event loop: expected bounded deadline, got %v", err)
	}
}

func swayJSON(t *testing.T, message string, result any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "swaymsg", "-r", "-t", message).CombinedOutput()
	if err != nil {
		t.Fatalf("swaymsg %s: %v: %s", message, err, data)
	}
	check(t, json.Unmarshal(data, result))
}

func assertWorkspace(t *testing.T, reserved bool, position display.Position) {
	t.Helper()
	var workspaces []struct {
		Rect struct{ X, Y, Width, Height int }
	}
	swayJSON(t, "get_workspaces", &workspaces)
	if len(workspaces) != 1 {
		t.Fatalf("expected one workspace, got %d", len(workspaces))
	}
	y, height := 0, 600
	if reserved {
		height -= 32
		if position == display.PositionTop {
			y = 32
		}
	}
	r := workspaces[0].Rect
	if r.X != 0 || r.Y != y || r.Width != 800 || r.Height != height {
		t.Fatalf("workspace rect: %+v, want x=0 y=%d width=800 height=%d", r, y, height)
	}
}

func assertKeyboard(t *testing.T, backend display.Backend) {
	t.Helper()
	var keys []uint32
	backend.SetKeyHandler(func(key uint32) error { keys = append(keys, key); return nil })
	defer backend.SetKeyHandler(nil)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	// Delay lets the new virtual keyboard's capabilities/keymap reach the client.
	cmd := exec.CommandContext(ctx, "wtype", "-s", "200", "-k", "a")
	check(t, cmd.Start())
	pump(t, backend, 500*time.Millisecond)
	check(t, cmd.Wait())
	for _, key := range keys {
		if key == 'a' {
			t.Log("received native virtual-keyboard keysym 'a'")
			return
		}
	}
	t.Fatalf("no 'a' keysym after wtype: %v", keys)
}

func assertPixel(t *testing.T, point image.Point, visible bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "grim", "-o", "HEADLESS-1", "-t", "png", "-").Output()
	check(t, err)
	frame, err := png.Decode(bytes.NewReader(data))
	check(t, err)
	got := color.RGBAModel.Convert(frame.At(point.X, point.Y)).(color.RGBA)
	want := color.RGBA{A: 255}
	if visible {
		want = color.RGBA{R: 120, G: 60, B: 30, A: 255}
	}
	if got != want {
		t.Fatalf("screencopy pixel %v: got %v, want %v (visible=%t)", point, got, want, visible)
	}
}

func assertPointer(t *testing.T, backend display.Backend, point image.Point) {
	t.Helper()
	var seats []struct {
		Name         string
		Capabilities int
	}
	swayJSON(t, "get_seats", &seats)
	if len(seats) != 1 || seats[0].Name != "seat0" {
		t.Fatalf("unexpected seats: %+v", seats)
	}
	if seats[0].Capabilities&1 == 0 {
		t.Skip("headless seat has no pointer capability; Sway IPC cursor commands cannot provide a wl_pointer device")
	}
	var clicks []display.ClickPoint
	backend.SetClickHandler(func(value interface{}) error {
		if click, ok := value.(display.ClickPoint); ok {
			clicks = append(clicks, click)
		}
		return nil
	})
	defer backend.SetClickHandler(nil)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	command := fmt.Sprintf("seat seat0 cursor set %d %d; seat seat0 cursor press button1; seat seat0 cursor release button1", point.X, point.Y)
	data, err := exec.CommandContext(ctx, "swaymsg", "-r", command).CombinedOutput()
	if err != nil {
		t.Fatalf("pointer command: %v: %s", err, data)
	}
	pump(t, backend, 150*time.Millisecond)
	if len(clicks) != 1 || clicks[0].Button != 1 {
		t.Fatalf("expected one left click: %v", clicks)
	}
}
