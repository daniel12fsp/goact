package pebble

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"

	module "bar/components"
	"bar/components/shared"
	"toolkit/flux"
	"toolkit/log"
)

type status struct {
	Name      string
	Detail    string
	Connected bool
}
type snapshot struct{ Mouse, Keyboard status }

// Module renders independently tracked mouse and keyboard connection states.
type Module struct {
	source Source
	config Config
	store  *flux.Store
	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
}

// New constructs a module with injected monitoring and address configuration.
func New(source Source, cfg Config) *Module {
	if source == nil {
		source = NewBlueZSource()
	}
	initial := snapshot{Mouse: status{Name: "Pebble mouse", Detail: "Checking Bluetooth"}, Keyboard: status{Name: "Pebble keyboard", Detail: "Checking Bluetooth"}}
	store := flux.NewStore(flux.State{Data: map[string]any{"devices": initial}}, func(prev flux.State, action flux.Action) flux.State {
		if next, ok := action.Payload.(snapshot); action.Type == "pebble/update" && ok {
			prev.Data = map[string]any{"devices": next}
		}
		return prev
	})
	return &Module{source: source, config: cfg, store: store}
}

// Start begins background monitoring without blocking bar startup.
func (m *Module) Start(ctx context.Context, _ module.Host) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cancel != nil {
		return nil
	}
	runCtx, cancel := context.WithCancel(ctx)
	m.cancel = cancel
	m.done = make(chan struct{})
	done := m.done
	go func() {
		defer close(done)
		m.source.Watch(runCtx, m.update)
	}()
	return nil
}

// Stop releases the monitor and waits for all background work to finish.
func (m *Module) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cancel != nil {
		m.cancel()
		<-m.done
		m.cancel = nil
	}
	return nil
}

func (m *Module) update(devices []Device, err error) {
	next := snapshot{
		Mouse:    selectDevice(devices, m.config.MouseAddress, "mouse"),
		Keyboard: selectDevice(devices, m.config.KeyboardAddress, "keyboard"),
	}
	if err != nil {
		log.Warn("bar/pebble: Bluetooth monitoring unavailable", "error", err)
		next.Mouse = status{Name: "Pebble mouse", Detail: "Bluetooth unavailable"}
		next.Keyboard = status{Name: "Pebble keyboard", Detail: "Bluetooth unavailable"}
	}
	m.store.Dispatch(flux.Action{Type: "pebble/update", Payload: next})
}

func selectDevice(devices []Device, address, kind string) status {
	result := status{Name: "Pebble " + kind, Detail: "Not found"}
	matches := 0
	for _, device := range devices {
		if !matchesDevice(device, address, kind) {
			continue
		}
		matches++
		result = deviceStatus(device)
	}
	if matches > 1 {
		return status{Name: "Pebble " + kind, Detail: "Multiple matches; configure Bluetooth address"}
	}
	return result
}

func matchesDevice(device Device, address, kind string) bool {
	if address != "" {
		return strings.EqualFold(device.Address, strings.TrimSpace(address))
	}
	name := strings.ToLower(device.Name)
	if kind == "keyboard" {
		return strings.Contains(name, "k380") || (strings.Contains(name, "pebble") && (device.Icon == "input-keyboard" || strings.Contains(name, "keys")))
	}
	return strings.Contains(name, "m350") || (strings.Contains(name, "pebble") && (device.Icon == "input-mouse" || (!strings.Contains(name, "keys") && device.Icon != "input-keyboard")))
}

func deviceStatus(device Device) status {
	detail := "Disconnected"
	if device.Connected {
		detail = "Connected"
		if device.Battery >= 0 && device.Battery <= 100 {
			detail += fmt.Sprintf(" · %d%% battery", device.Battery)
		}
	}
	return status{Name: device.Name, Detail: detail, Connected: device.Connected}
}

// Render returns two independently colored icons with a combined status tooltip.
func (m *Module) Render(context.Context) (*module.RenderTree, error) {
	state, ok := m.store.GetState().Data["devices"].(snapshot)
	if !ok {
		err := fmt.Errorf("bar/pebble: invalid device state")
		log.Error("bar/pebble: render", "error", err)
		return nil, err
	}
	return &module.RenderTree{Root: &module.Node{
		Type:     module.NodeContainer,
		Style:    module.Style{Direction: "row", Align: "center", Gap: 8, Padding: [4]int{0, 5, 0, 5}},
		Tooltip:  fmt.Sprintf("%s: %s\n%s: %s", state.Mouse.Name, state.Mouse.Detail, state.Keyboard.Name, state.Keyboard.Detail),
		Children: []*module.Node{statusIcon("mouse", state.Mouse), statusIcon("keyboard", state.Keyboard)},
	}}, nil
}

func statusIcon(kind string, state status) *module.Node {
	color := "#ff8a8aff"
	if state.Connected {
		color = "#9ece6aff"
	}
	return &module.Node{Type: module.NodeImage, ImageSrc: "pebble-" + kind + ".svg", ImageAlt: kind,
		Style: module.Style{Color: shared.MustColorPtrFromHex(color), Width: 16, Height: 16}}
}

// HandleEvent intentionally leaves this read-only indicator non-interactive.
func (*Module) HandleEvent(context.Context, module.UIEvent) bool { return false }

// Def creates independent per-bar instances of the Pebble module.
type Def struct{}

// ComponentName identifies this module in bar layouts.
func (Def) ComponentName() string { return "pebble" }

// NewComponent reads optional address overrides once at construction.
func (Def) NewComponent() module.Component {
	return New(nil, Config{MouseAddress: os.Getenv("GOACT_PEBBLE_MOUSE_ADDRESS"), KeyboardAddress: os.Getenv("GOACT_PEBBLE_KEYBOARD_ADDRESS")})
}
