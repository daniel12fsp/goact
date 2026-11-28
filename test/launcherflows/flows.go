//go:build integration

// Package launcherflows exercises Search Tower through native display-server input.
package launcherflows

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jezek/xgb/xproto"
	"search_tower/tabs"
	display "toolkit/displayer"
	"toolkit/render"
	"toolkit/ui"
	"toolkit/ui/components"
)

// Driver supplies only native input; it must not dispatch framework actions.
type Driver struct {
	Backend      string
	NewBackend   func() display.Backend
	Key          func(t *testing.T, window uint32, key string)
	AssertClosed func(t *testing.T, window uint32)
}

type snapshot struct {
	Sequence          int
	Query, Tab, First string
	Status            string
	Count             int
	Window            uint32
	Closed            bool
	FixtureNanos      int64
}

type session struct {
	t       *testing.T
	driver  Driver
	dir     string
	cmd     *exec.Cmd
	done    chan error
	output  bytes.Buffer
	state   snapshot
	samples []time.Duration
}

// Run uses a fresh subprocess for each dataset, including real shutdown.
func Run(t *testing.T, driver Driver, scenario string) {
	t.Helper()
	if os.Getenv("GOACT_FLOW_WORKER") == t.Name() {
		worker(t, driver)
		return
	}
	for _, size := range []int{20} {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			started := time.Now()
			s := start(t, driver, size, scenario)
			switch scenario {
			case "filter", "cached", "refreshed":
				s.filter()
			case "escape":
				s.exit("Escape", false)
			case "tab":
				s.tab(size)
			case "enter":
				s.typeQuery("zebra")
				s.expect("zebra", "desktop", 1, "zebra desktop")
				s.exit("Return", true)
			default:
				t.Fatalf("unknown scenario %q", scenario)
			}
			switch scenario {
			case "filter", "tab", "cached", "refreshed":
				s.exit("Escape", false)
			}
			s.metrics(started)
		})
	}
}

func start(t *testing.T, driver Driver, size int, scenario string) *session {
	t.Helper()
	dir := t.TempDir()
	executable, err := os.Executable()
	must(t, err)
	s := &session{t: t, driver: driver, dir: dir, done: make(chan error, 1)}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	s.cmd = exec.CommandContext(ctx, executable, "-test.run=^"+strings.Split(t.Name(), "/")[0]+"$", "-test.timeout=50s")
	// Worker matches the top-level name, not the parent's dataset subtest.
	s.cmd.Env = append(os.Environ(), "GOACT_FLOW_WORKER="+strings.Split(t.Name(), "/")[0], "GOACT_FLOW_DIR="+dir, "GOACT_FLOW_SIZE="+strconv.Itoa(size), "GOACT_FLOW_SCENARIO="+scenario)
	s.cmd.Stdout, s.cmd.Stderr = &s.output, &s.output
	started := time.Now()
	must(t, s.cmd.Start())
	go func() { s.done <- s.cmd.Wait() }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-s.done:
			if err != nil {
				t.Logf("worker cleanup: %v: %s", err, s.output.String())
			}
		case <-time.After(3 * time.Second):
			t.Error("worker cleanup timed out")
		}
	})
	s.wait(func(state snapshot) bool { return state.Sequence > 0 })
	s.expect("", "desktop", size, "")
	s.expectBackgroundStatus(scenario)
	fixture := time.Duration(s.state.FixtureNanos)
	t.Logf("backend=%s entries_per_mode=%d fixture_generation=%s startup_excluding_fixture=%s", driver.Backend, size, fixture, time.Since(started)-fixture)
	return s
}

func (s *session) wait(ready func(snapshot) bool) {
	s.t.Helper()
	deadline := time.Now().Add(40 * time.Second)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(filepath.Join(s.dir, "state.json"))
		if err == nil {
			var state snapshot
			must(s.t, json.Unmarshal(data, &state))
			if ready(state) {
				s.state = state
				return
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			must(s.t, err)
		}
		select {
		case err := <-s.done:
			s.done <- err
			s.t.Fatalf("worker exited before expected state: %v: %s", err, s.output.String())
		default:
		}
		time.Sleep(time.Millisecond)
	}
	s.t.Fatalf("native launcher readiness timed out; last state=%+v", s.state)
}

func (s *session) key(key string) {
	s.t.Helper()
	sequence := s.state.Sequence
	started := time.Now()
	s.driver.Key(s.t, s.state.Window, key)
	s.wait(func(state snapshot) bool { return state.Sequence > sequence })
	elapsed := time.Since(started)
	s.samples = append(s.samples, elapsed)
	s.t.Logf("backend=%s key=%s input_to_render_ack=%s", s.driver.Backend, key, elapsed)
}

func (s *session) expect(query, tab string, count int, first string) {
	s.t.Helper()
	state := s.state
	if state.Query != query || state.Tab != tab || state.Count != count || (first != "" && state.First != first) {
		s.t.Fatalf("state=%+v; want query=%q tab=%s count=%d first=%q", state, query, tab, count, first)
	}
}

func (s *session) typeQuery(query string) {
	s.t.Helper()
	started := time.Now()
	for _, key := range query {
		s.key(string(key))
	}
	s.t.Logf("backend=%s query=%q complete_query=%s", s.driver.Backend, query, time.Since(started))
}

func (s *session) filter() {
	s.typeQuery("zebra")
	s.expect("zebra", "desktop", 1, "zebra desktop")
	s.key("x")
	s.expect("zebrax", "desktop", 0, "")
	s.key("BackSpace")
	s.expect("zebra", "desktop", 1, "zebra desktop")
}

func (s *session) tab(size int) {
	s.key("Tab")
	s.expect("", "path", size, "")
	s.typeQuery("zebra")
	s.expect("zebra", "path", 1, "zebra-path")
	// Mode changes preserve the query, but must use the other source's results.
	s.key("Tab")
	s.expect("zebra", "desktop", 1, "zebra desktop")
}

func (s *session) exit(key string, launched bool) {
	s.t.Helper()
	started := time.Now()
	s.driver.Key(s.t, s.state.Window, key)
	s.wait(func(state snapshot) bool { return state.Closed })
	select {
	case err := <-s.done:
		must(s.t, err)
		// Leave a result for cleanup, which always reaps the worker.
		s.done <- nil
	case <-time.After(3 * time.Second):
		s.t.Fatal("launcher did not exit after closing its surface")
	}
	elapsed := time.Since(started)
	if s.driver.AssertClosed != nil {
		s.driver.AssertClosed(s.t, s.state.Window)
	}
	s.t.Logf("backend=%s key=%s input_to_exit=%s", s.driver.Backend, key, elapsed)
	data, err := os.ReadFile(filepath.Join(s.dir, "launched"))
	if launched {
		must(s.t, err)
		if string(data) != "desktop\n" {
			s.t.Fatalf("command invocations=%q, want exactly one desktop invocation", data)
		}
		info, statErr := os.Stat(filepath.Join(s.dir, "launched"))
		must(s.t, statErr)
		s.t.Logf("backend=%s enter_to_launch_marker=%s", s.driver.Backend, info.ModTime().Sub(started))
	} else if !errors.Is(err, os.ErrNotExist) {
		s.t.Fatalf("unexpected launch: %q, %v", data, err)
	}
}

func (s *session) metrics(started time.Time) {
	s.t.Helper()
	s.t.Logf("backend=%s scenario_total=%s", s.driver.Backend, time.Since(started))
	if len(s.samples) == 0 {
		return
	}
	sort.Slice(s.samples, func(i, j int) bool { return s.samples[i] < s.samples[j] })
	n := len(s.samples)
	s.t.Logf("backend=%s samples=%d median=%s p95=%s max=%s (native injection, filtering, rendering, IPC; not compositor presentation)", s.driver.Backend, n, s.samples[n/2], s.samples[(95*n+99)/100-1], s.samples[n-1])
}

// observedBackend adds read-only reporting after the actual native key handler.
type observedBackend struct {
	display.Backend
	surface display.BarSurface
	after   func()
}

func (b *observedBackend) CreateBar(opts display.BarOptions) (display.BarSurface, error) {
	if b.Name() == "wayland" {
		opts.MonitorID = "HEADLESS-1"
	}
	surface, err := b.Backend.CreateBar(opts)
	b.surface = surface
	return surface, err
}
func (b *observedBackend) SetKeyHandler(handler func(uint32) error) {
	b.Backend.SetKeyHandler(func(key uint32) error {
		if err := handler(key); err != nil {
			return err
		}
		b.after()
		return nil
	})
}

func worker(t *testing.T, driver Driver) {
	t.Helper()
	dir := os.Getenv("GOACT_FLOW_DIR")
	size, err := strconv.Atoi(os.Getenv("GOACT_FLOW_SIZE"))
	must(t, err)
	fixtureStart := time.Now()
	sources := fixtures(t, dir, size)
	fixtureDuration := time.Since(fixtureStart)
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	rt := workerRuntime(t, ctx, dir, sources, cancel)
	must(t, rt.Start(ctx))
	var backend display.Backend
	if driver.NewBackend != nil {
		backend = driver.NewBackend()
	} else {
		backend, err = display.NewBackend(driver.Backend)
		must(t, err)
	}
	observed := &observedBackend{Backend: backend}
	fonts, err := render.NewFontManager("DejaVu Sans Mono")
	must(t, err)
	images := workerImages(ctx, rt)
	defer images.Stop()
	canvas, err := render.NewCanvasRendererWithImages(fonts, images)
	must(t, err)
	framework, err := ui.NewFrameworkRuntime(rt, ui.FrameworkDeps{Backend: observed, FontManager: fonts, CanvasRender: canvas})
	must(t, err)
	defer func() { must(t, framework.Close()); must(t, rt.Stop()) }()
	must(t, framework.RenderFrame(ctx))
	registrar := &queryRegistrar{ComponentRegistrar: framework}
	rt.RegisterComponents(registrar)
	awaitWorkerRefresh(t, ctx, rt, framework)
	if registrar.query == nil {
		t.Fatal("query component not registered")
	}
	state := snapshot{FixtureNanos: int64(fixtureDuration)}
	// X11 surfaces expose the protocol window ID; Wayland has no numeric window.
	if window, ok := observed.surface.GetWindow().(interface{ X11Window() xproto.Window }); ok {
		state.Window = uint32(window.X11Window())
	}
	report := func() {
		state.Sequence++
		component := registrar.query.GetState()
		state.Query, _ = component.Value.(string)
		state.Count = component.Extra["itemCount"].(int)
		state.Tab = rt.Controller().ActiveTabID()
		state.Status = rt.Controller().UISearchStatus().Label
		state.First = ""
		if state.Count == 1 {
			state.First = rt.Controller().Items(state.Query)[0].Label
		}
		save(t, dir, state)
	}
	observed.after = func() {
		if ctx.Err() != nil {
			return
		}
		must(t, framework.RenderFrame(ctx))
		report()
	}
	must(t, observed.surface.Show())
	report()
	err = backend.ProcessEvents(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("native event loop: %v", err)
	}
	must(t, framework.Close())
	state.Closed = true
	save(t, dir, state)
}

type queryRegistrar struct {
	components.ComponentRegistrar
	query components.StateComponent
}

func (r *queryRegistrar) Register(id string, component components.StateComponent) {
	r.ComponentRegistrar.Register(id, component)
	if id == "search-query" {
		r.query = component
	}
}

func save(t *testing.T, dir string, state snapshot) {
	t.Helper()
	data, err := json.Marshal(state)
	must(t, err)
	must(t, os.WriteFile(filepath.Join(dir, "state.tmp"), data, 0o600))
	must(t, os.Rename(filepath.Join(dir, "state.tmp"), filepath.Join(dir, "state.json")))
}

func fixtures(t *testing.T, dir string, size int) map[string]tabs.TabSource {
	t.Helper()
	started := time.Now()
	bin := filepath.Join(dir, "bin")
	must(t, os.Mkdir(bin, 0o700))
	target := filepath.Join(dir, "command")
	must(t, os.WriteFile(target, []byte("#!/bin/sh\nprintf '%s\\n' \"$1\" >> \"$GOACT_FLOW_DIR/launched\"\n"), 0o700))
	entries := make([]tabs.DesktopEntry, 0, size)
	for i := 0; i < size; i++ {
		name := fmt.Sprintf("utility%06d", i)
		label := name + " desktop"
		if i == 0 {
			name = "zebra-path"
			label = "zebra desktop"
		}
		bank := filepath.Join(dir, fmt.Sprintf("bank-%d", i/30000))
		if i%30000 == 0 {
			must(t, os.WriteFile(bank, nil, 0o700))
		}
		must(t, os.Link(bank, filepath.Join(bin, name)))
		entries = append(entries, tabs.DesktopEntry{Name: label, Exec: fmt.Sprintf("%s desktop %d", target, i)})
	}
	launch := func(command string) error {
		parts := strings.Fields(command)
		// Execute the harmless fixture, never a host application.
		err := exec.Command(parts[0], parts[1:]...).Run()
		if err != nil {
			t.Errorf("launch fixture %q: %v", command, err)
		}
		return err
	}
	t.Setenv("PATH", bin)
	sources := map[string]tabs.TabSource{"desktop": tabs.NewDesktopTabSource(entries, launch), "path": tabs.NewPathTabSource(launch)}
	t.Logf("fixture_generation=%s entries_per_mode=%d", time.Since(started), size)
	return sources
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
