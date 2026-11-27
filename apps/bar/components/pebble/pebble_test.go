package pebble

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	module "bar/components"
)

type testSource struct {
	updates chan []Device
	stopped chan struct{}
}

func (s *testSource) Watch(ctx context.Context, publish func([]Device, error)) {
	defer close(s.stopped)
	for {
		select {
		case <-ctx.Done():
			return
		case devices := <-s.updates:
			publish(devices, nil)
		}
	}
}

func tree(t *testing.T, m *Module) *module.Node {
	t.Helper()
	rendered, err := m.Render(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return rendered.Root
}

func TestConnectionColors(t *testing.T) {
	for _, kind := range []string{"mouse", "keyboard"} {
		connected := statusIcon(kind, status{Connected: true})
		disconnected := statusIcon(kind, status{})
		if got := *connected.Style.Color; got != (module.Color{R: 158, G: 206, B: 106, A: 255}) {
			t.Errorf("%s connected: expected green, got %+v", kind, got)
		}
		if got := *disconnected.Style.Color; got != (module.Color{R: 255, G: 138, B: 138, A: 255}) {
			t.Errorf("%s disconnected: expected red, got %+v", kind, got)
		}
	}
}

func TestIndependentConnections(t *testing.T) {
	m := New(nil, Config{})
	if !strings.Contains(tree(t, m).Tooltip, "Checking") {
		t.Fatal("missing initial status")
	}
	devices := []Device{
		{Name: "Logitech Pebble", Icon: "input-mouse", Connected: true, Battery: 72},
		{Name: "Pebble Keys 2 K380s", Icon: "input-keyboard", Battery: -1},
	}
	m.update(devices, nil)
	root := tree(t, m)
	if !strings.Contains(root.Tooltip, "72% battery") || !strings.Contains(root.Tooltip, "K380s: Disconnected") {
		t.Fatal(root.Tooltip)
	}
	if *root.Children[0].Style.Color == *root.Children[1].Style.Color {
		t.Fatal("independent statuses have same color")
	}
	devices[0].Connected = false
	devices[1].Connected = true
	m.update(devices, nil)
	root = tree(t, m)
	if !strings.Contains(root.Tooltip, "Logitech Pebble: Disconnected") || !strings.Contains(root.Tooltip, "K380s: Connected") || strings.Contains(root.Tooltip, "battery") {
		t.Fatal(root.Tooltip)
	}
	devices[0].Connected = true
	m.update(devices, nil)
	root = tree(t, m)
	if *root.Children[0].Style.Color != *root.Children[1].Style.Color {
		t.Fatal("reconnection not rendered")
	}
}

func TestUnavailableAndReadOnly(t *testing.T) {
	m := New(nil, Config{})
	m.update(nil, fmt.Errorf("test bus unavailable"))
	root := tree(t, m)
	if strings.Contains(root.Tooltip, "Connected") || !strings.Contains(root.Tooltip, "unavailable") {
		t.Fatal(root.Tooltip)
	}
	if m.HandleEvent(context.Background(), module.UIEvent{}) {
		t.Fatal("read-only module consumed event")
	}
}

func TestDeviceSelection(t *testing.T) {
	devices := []Device{
		{Address: "AA:BB", Name: "custom mouse", Connected: true, Battery: -1},
		{Address: "CC:DD", Name: "M350", Battery: -1},
		{Address: "EE:FF", Name: "Pebble", Icon: "input-mouse", Battery: -1},
	}
	if got := selectDevice(devices, "aa:bb", "mouse"); !got.Connected || got.Name != "custom mouse" {
		t.Fatal(got)
	}
	if got := selectDevice(devices, "", "mouse"); !strings.Contains(got.Detail, "Multiple") {
		t.Fatal(got)
	}
	if got := selectDevice(devices, "missing", "mouse"); got.Detail != "Not found" {
		t.Fatal(got)
	}
	for _, tc := range []struct {
		name, icon, kind string
		want             bool
	}{
		{"K380", "", "keyboard", true}, {"Pebble Keys 2", "", "keyboard", true},
		{"Pebble", "input-keyboard", "mouse", false}, {"Pebble Keys 2", "", "mouse", false},
		{"Other mouse", "input-mouse", "mouse", false}, {"Other keyboard", "input-keyboard", "keyboard", false},
	} {
		if got := matchesDevice(Device{Name: tc.name, Icon: tc.icon}, "", tc.kind); got != tc.want {
			t.Errorf("%+v: %v", tc, got)
		}
	}
}

func TestLifecycleAndPerBarIsolation(t *testing.T) {
	source := &testSource{updates: make(chan []Device), stopped: make(chan struct{})}
	m := New(source, Config{})
	other := New(nil, Config{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer func() { requireNoError(t, m.Stop()) }()
	requireNoError(t, m.Start(ctx, nil))
	requireNoError(t, m.Start(ctx, nil))
	source.updates <- []Device{{Name: "M350", Connected: true, Battery: -1}}
	deadline := time.After(time.Second)
	for !strings.Contains(tree(t, m).Tooltip, "M350: Connected") {
		select {
		case <-deadline:
			t.Fatal("no background update")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	if !strings.Contains(tree(t, other).Tooltip, "Checking") {
		t.Fatal("bar instances share state")
	}
	if err := m.Stop(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-source.stopped:
	default:
		t.Fatal("Stop did not join watcher")
	}
	if err := m.Stop(); err != nil {
		t.Fatal(err)
	}
}

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDefinition(t *testing.T) {
	t.Setenv("GOACT_PEBBLE_MOUSE_ADDRESS", "AA")
	t.Setenv("GOACT_PEBBLE_KEYBOARD_ADDRESS", "BB")
	def := Def{}
	created := def.NewComponent().(*Module)
	if def.ComponentName() != "pebble" || created.config.MouseAddress != "AA" || created.config.KeyboardAddress != "BB" {
		t.Fatal("definition configuration")
	}
}
