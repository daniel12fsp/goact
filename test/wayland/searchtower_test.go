//go:build integration && wayland && !x11 && cgo

package wayland_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	searchtower "search_tower"
	"search_tower/tabs"
	display "toolkit/displayer"
	pngdisplay "toolkit/displayer/png"
	"toolkit/displayer/wayland"
	"toolkit/render"
	"toolkit/ui"
	"toolkit/ui/components"
)

// Observe the surface through the public backend interface, without changing
// application code or replacing native input/rendering with automation calls.
type launcherBackend struct {
	display.Backend
	surface       display.BarSurface
	deliveredKeys int
}

func (b *launcherBackend) CreateBar(opts display.BarOptions) (display.BarSurface, error) {
	if b.Name() == "wayland" {
		opts.MonitorID = "HEADLESS-1"
	}
	surface, err := b.Backend.CreateBar(opts)
	b.surface = surface
	return surface, err
}

func (b *launcherBackend) SetKeyHandler(handler func(uint32) error) {
	b.Backend.SetKeyHandler(func(key uint32) error {
		if err := handler(key); err != nil {
			return err
		}
		b.deliveredKeys++
		return nil
	})
}

type launcherRegistrar struct {
	components.ComponentRegistrar
	query components.StateComponent
}

func (r *launcherRegistrar) Register(id string, component components.StateComponent) {
	r.ComponentRegistrar.Register(id, component)
	if id == "search-query" {
		r.query = component
	}
}

// Deliberately non-square, so native presentation also exercises contain-fit.
type launcherIconResolver struct{}

func (launcherIconResolver) Resolve(_, _ string, _ int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{R: 69, G: 151, B: 218, A: 255}), image.Point{}, draw.Src)
	return img
}

type launcherStep struct {
	name, key, query, tab string
	keysym                uint32
	count, highlighted    int
}

func TestSearchTowerNativeFeatureParity(t *testing.T) {
	if os.Getenv("GOACT_HEADLESS_SWAY") != "1" {
		t.Skip("run with python3 test/wayland/run.py")
	}
	steps := []launcherStep{
		{name: "initial", tab: "desktop", count: 14},
		{name: "filter", key: "f", keysym: 'f', query: "f", tab: "desktop", count: 1},
		{name: "backspace", key: "BackSpace", keysym: components.KeySymBackSpace, tab: "desktop", count: 14},
		{name: "navigate", key: "Down", keysym: components.KeySymArrowDown, tab: "desktop", count: 14, highlighted: 1},
		{name: "select", key: "Return", keysym: components.KeySymEnter, tab: "desktop", count: 14, highlighted: 1},
		{name: "next-tab", key: "Tab", keysym: components.KeySymTab, tab: "path", count: 1},
		{name: "path-filter", key: "g", keysym: 'g', query: "g", tab: "path", count: 1},
		{name: "escape-clears-query", key: "Escape", keysym: components.KeySymEscape, tab: "path", count: 1},
		{name: "previous-tab", key: "ISO_Left_Tab", keysym: components.KeySymISOLeftTab, tab: "desktop", count: 14},
	}
	for i := 1; i < 14; i++ {
		steps = append(steps, launcherStep{name: fmt.Sprintf("scroll-%d", i), key: "Down", keysym: components.KeySymArrowDown, tab: "desktop", count: 14, highlighted: i})
	}
	for i := 1; i <= 11; i++ {
		count := 0
		if i <= 4 {
			count = 1 // Screensaver settings contains at most four s characters.
		}
		if i == 1 {
			count = 2 // Firefox's Web Browser generic name also contains s.
		}
		steps = append(steps, launcherStep{name: fmt.Sprintf("repeated-query-%d", i), key: "s", keysym: 's', query: strings.Repeat("s", i), tab: "desktop", count: count})
	}
	steps = append(steps, launcherStep{name: "literal-percent", key: "percent", keysym: '%', query: strings.Repeat("s", 11) + "%", tab: "desktop"})
	bin := t.TempDir()
	check(t, os.WriteFile(filepath.Join(bin, "goact-test-command"), []byte("#!/bin/sh\n"), 0o700))
	t.Setenv("UI_TOOLKIT_PNG_OUTPUT", filepath.Join(t.TempDir(), "reference.png"))
	setLauncherBackdrop(t, "#263f58")
	t.Cleanup(func() { setLauncherBackdrop(t, "#000000") })
	native := runLauncherScenario(t, wayland.NewBackend(), bin, steps, true)
	reference := runLauncherScenario(t, pngdisplay.NewPNGBackend(), bin, steps, false)
	for i, step := range steps {
		if native[i] != reference[i] {
			t.Errorf("%s: native Wayland frame differs from shared renderer", step.name)
		}
	}
}

func runLauncherScenario(t *testing.T, backend display.Backend, bin string, steps []launcherStep, native bool) [][32]byte {
	t.Helper()
	var launched []string
	launch := func(command string) error { launched = append(launched, command); return nil }
	// Isolate PATH scanning, but restore the tool search path before invoking wtype.
	path := os.Getenv("PATH")
	t.Setenv("PATH", bin)
	pathSource := tabs.NewPathTabSource(launch)
	t.Setenv("PATH", path)
	config := searchtower.Config{DefaultTab: "desktop", Tabs: []searchtower.Tab{
		{ID: "desktop", Type: searchtower.TabTypeDesktop},
		{ID: "path", Type: searchtower.TabTypePath},
	}}
	entries := []tabs.DesktopEntry{
		{Name: "Firefox", GenericName: "Web Browser", Exec: "firefox"}, {Name: "Terminal", Exec: "terminal"},
	}
	for i := 0; i < 12; i++ {
		entries = append(entries, tabs.DesktopEntry{Name: fmt.Sprintf("Utility %02d", i), Exec: fmt.Sprintf("utility-%d", i)})
	}
	entries[2] = tabs.DesktopEntry{Name: "Screensaver", Exec: "screensaver", GenericName: "Screensaver", Comment: "Screensaver settings", Categories: []string{"Settings", "DesktopSettings"}, Keywords: []string{"screensaver"}}
	rt := searchtower.NewRuntime(config, nil, map[string]tabs.TabSource{
		"desktop": tabs.NewDesktopTabSource(entries, launch),
		"path":    pathSource,
	})
	ctx := context.Background()
	check(t, rt.Start(ctx))
	defer func() { check(t, rt.Stop()) }()
	fonts, err := render.NewFontManager("DejaVu Sans Mono")
	check(t, err)
	canvas, err := render.NewCanvasRendererWithImages(fonts, searchtower.NewIconProvider(launcherIconResolver{}))
	check(t, err)
	observed := &launcherBackend{Backend: backend}
	framework, err := ui.NewFrameworkRuntime(rt, ui.FrameworkDeps{Backend: observed, FontManager: fonts, CanvasRender: canvas})
	check(t, err)
	defer func() { check(t, framework.Close()) }()
	check(t, framework.RenderFrame(ctx))
	registrar := &launcherRegistrar{ComponentRegistrar: framework}
	rt.RegisterComponents(registrar)
	if registrar.query == nil {
		t.Fatal("SearchTower state component must be registered")
	}
	check(t, observed.surface.Show())
	if native {
		pump(t, backend, 150*time.Millisecond)
	}
	frames := make([][32]byte, 0, len(steps))
	for _, step := range steps {
		if step.key != "" {
			if native {
				typeLauncherKey(t, observed, step.key)
			} else {
				check(t, framework.HandleKey(step.keysym))
			}
		}
		check(t, framework.RenderFrame(ctx))
		state := registrar.query.GetState()
		if state.Value != step.query || state.Extra["itemCount"] != step.count || state.Extra["highlighted"] != step.highlighted || rt.Controller().ActiveTabID() != step.tab {
			t.Fatalf("%s/%s: state=%+v tab=%s; want query=%q count=%d highlight=%d tab=%s", backend.Name(), step.name, state, rt.Controller().ActiveTabID(), step.query, step.count, step.highlighted, step.tab)
		}
		frame, err := framework.CaptureScreenshot(ctx)
		check(t, err)
		var data bytes.Buffer
		check(t, png.Encode(&data, frame))
		frames = append(frames, sha256.Sum256(data.Bytes()))
		if native {
			pump(t, backend, 100*time.Millisecond)
			assertLauncherPresentation(t, frame)
		}
	}
	if len(launched) != 1 || launched[0] != "terminal" {
		t.Fatalf("%s: selected commands = %v, want terminal", backend.Name(), launched)
	}
	history := rt.Controller().History()
	if len(history) != 1 || history[0].Exec != "terminal" || history[0].Count != 1 {
		t.Fatalf("%s: selection history = %+v", backend.Name(), history)
	}
	return frames
}

func setLauncherBackdrop(t *testing.T, hex string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "swaymsg", "-r", "output HEADLESS-1 bg \""+hex+"\" solid_color").CombinedOutput()
	if err != nil {
		t.Fatalf("set launcher backdrop: %v: %s", err, output)
	}
}

func assertLauncherPresentation(t *testing.T, frame image.Image) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "grim", "-o", "HEADLESS-1", "-t", "png", "-").Output()
	check(t, err)
	screen, err := png.Decode(bytes.NewReader(data))
	check(t, err)
	size := frame.Bounds().Size()
	// The frame now contains transparent corners. Compare the actual output
	// with source-over compositing on the known desktop, not raw frame RGB.
	expected := image.NewRGBA(frame.Bounds())
	draw.Draw(expected, expected.Bounds(), image.NewUniform(color.RGBA{R: 38, G: 63, B: 88, A: 255}), image.Point{}, draw.Src)
	draw.Draw(expected, expected.Bounds(), frame, frame.Bounds().Min, draw.Over)
	// Layer-shell centers around the output midpoint. Dividing the difference
	// rounds the opposite way for odd window sizes (e.g. the 455px launcher).
	x, y := screen.Bounds().Dx()/2-size.X/2, screen.Bounds().Dy()/2-size.Y/2
	for row := 0; row < size.Y; row++ {
		for col := 0; col < size.X; col++ {
			_, _, _, alpha := frame.At(col, row).RGBA()
			tolerance := uint32(0)
			if alpha > 0 && alpha < 65535 {
				tolerance = 257 // Allow one 8-bit rounding step only on blended edges.
			}
			if !presentedColorsEqual(expected.At(col, row), screen.At(x+col, y+row), tolerance) {
				t.Fatalf("native screencopy differs from composed launcher at %d,%d", col, row)
			}
		}
	}
}

func presentedColorsEqual(want, got color.Color, tolerance uint32) bool {
	wr, wg, wb, _ := want.RGBA()
	gr, gg, gb, _ := got.RGBA()
	for _, pair := range [][2]uint32{{wr, gr}, {wg, gg}, {wb, gb}} {
		if max(pair[0], pair[1])-min(pair[0], pair[1]) > tolerance {
			return false
		}
	}
	return true
}

func typeLauncherKey(t *testing.T, backend *launcherBackend, key string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "wtype", "-s", "100", "-k", key)
	before := backend.deliveredKeys
	check(t, command.Start())
	for backend.deliveredKeys == before && ctx.Err() == nil {
		poll, stop := context.WithTimeout(ctx, 20*time.Millisecond)
		err := backend.ProcessEvents(poll)
		stop()
		if err != nil && !errors.Is(err, context.DeadlineExceeded) {
			check(t, err)
		}
	}
	check(t, command.Wait())
	if backend.deliveredKeys == before {
		t.Fatalf("native key %s was not delivered", key)
	}
}
