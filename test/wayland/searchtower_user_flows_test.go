//go:build integration && wayland && !x11 && cgo

package wayland_test

import (
	"bytes"
	"context"
	"image/png"
	"os"
	"os/exec"
	"testing"
	"time"

	"toolkit/displayer/wayland"
	"ui_toolkit_root/test/launcherflows"
)

func TestSearchTowerWaylandCachedStartup(t *testing.T) { runNativeFlow(t, "cached") }

func TestSearchTowerWaylandTypingAfterRefresh(t *testing.T) { runNativeFlow(t, "refreshed") }

func TestSearchTowerWaylandFilter(t *testing.T) { runNativeFlow(t, "filter") }
func TestSearchTowerWaylandEscape(t *testing.T) { runNativeFlow(t, "escape") }
func TestSearchTowerWaylandTab(t *testing.T)    { runNativeFlow(t, "tab") }
func TestSearchTowerWaylandEnter(t *testing.T)  { runNativeFlow(t, "enter") }

func assertLauncherWaylandClosed(t *testing.T, _ uint32) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "grim", "-o", "HEADLESS-1", "-t", "png", "-").Output()
	check(t, err)
	screen, err := png.Decode(bytes.NewReader(data))
	check(t, err)
	// The private compositor starts with a black background. Check the former
	// launcher rectangle through compositor screencopy, not a cached UI frame.
	for y := 100; y < 500; y++ {
		for x := 200; x < 600; x++ {
			r, g, b, _ := screen.At(x, y).RGBA()
			if r != 0 || g != 0 || b != 0 {
				t.Fatalf("launcher remains visible after exit at %d,%d", x, y)
			}
		}
	}
}

func runNativeFlow(t *testing.T, scenario string) {
	t.Helper()
	if os.Getenv("GOACT_HEADLESS_SWAY") != "1" {
		t.Fatal("native user flows require python3 test/wayland/run.py")
	}
	launcherflows.Run(t, launcherflows.Driver{Backend: "wayland", NewBackend: wayland.NewBackend, AssertClosed: assertLauncherWaylandClosed, Key: func(t *testing.T, _ uint32, key string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		output, err := exec.CommandContext(ctx, "wtype", "-s", "100", "-k", key).CombinedOutput()
		if err != nil {
			t.Fatalf("native Wayland key %q: %v: %s", key, err, output)
		}
	}}, scenario)
}
