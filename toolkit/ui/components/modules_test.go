package components

import (
	"context"
	"testing"
)

type fakeRuntimeModuleForModules struct {
	name string
	rendered *RenderTree
	triggerCalled bool
}

func (m *fakeRuntimeModuleForModules) Render(_ context.Context) (*RenderTree, error) {
	if m.rendered != nil {
		return m.rendered, nil
	}
	return &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: m.name}}, nil
}

func (m *fakeRuntimeModuleForModules) Start(_ context.Context, _ ModuleHost) error { return nil }
func (m *fakeRuntimeModuleForModules) Stop() error                                 { return nil }
func (m *fakeRuntimeModuleForModules) HandleEvent(_ context.Context, _ UIEvent) bool { return false }

func TestNewWorkspaceComponent(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "workspace"}
	c := NewWorkspaceComponent(map[string]any{"name": "workspace"}, nil, nil, mod, "")
	if c == nil {
		t.Fatal("expected component")
	}
}

func TestNewCPUComponent(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "cpu"}
	c := NewCPUComponent(map[string]any{"name": "cpu"}, nil, nil, mod, "CPU: 50%")
	if c == nil {
		t.Fatal("expected component")
	}
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
}

func TestNewRAMComponent(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "ram"}
	c := NewRAMComponent(map[string]any{"name": "ram"}, nil, nil, mod, "RAM: 8GB")
	if c == nil {
		t.Fatal("expected component")
	}
}

func TestNewDiskComponent(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "disk"}
	c := NewDiskComponent(map[string]any{"name": "disk"}, nil, nil, mod, "Disk: 50%")
	if c == nil {
		t.Fatal("expected component")
	}
}

func TestNewBatteryComponent(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "battery"}
	c := NewBatteryComponent(map[string]any{"name": "battery"}, nil, nil, mod, "Battery: 80%")
	if c == nil {
		t.Fatal("expected component")
	}
}

func TestNewVolumeComponent(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "volume"}
	c := NewVolumeComponent(map[string]any{"name": "volume"}, nil, nil, mod, "Volume: 50%")
	if c == nil {
		t.Fatal("expected component")
	}
}

func TestNewMicrophoneComponent(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "microphone"}
	c := NewMicrophoneComponent(map[string]any{"name": "microphone"}, nil, nil, mod, "Mic: on")
	if c == nil {
		t.Fatal("expected component")
	}
}

func TestNewDatetimeComponent(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "datetime"}
	c := NewDatetimeComponent(map[string]any{"name": "datetime"}, nil, nil, mod, "12:00")
	if c == nil {
		t.Fatal("expected component")
	}
}

func TestNewTraybarComponent(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "traybar"}
	c := NewTraybarComponent(map[string]any{"name": "traybar"}, nil, nil, mod, "")
	if c == nil {
		t.Fatal("expected component")
	}
}

func TestNewSpaceComponent(t *testing.T) {
	mod := &fakeRuntimeModuleForModules{name: "space"}
	c := NewSpaceComponent(map[string]any{"name": "space"}, nil, nil, mod, "")
	if c == nil {
		t.Fatal("expected component")
	}
}

func TestResolveModuleName_NilProps(t *testing.T) {
	name := resolveModuleName(nil, "default")
	if name != "default" {
		t.Fatalf("name = %q, want default", name)
	}
}

func TestResolveModuleName_WithName(t *testing.T) {
	name := resolveModuleName(map[string]any{"name": "custom"}, "default")
	if name != "custom" {
		t.Fatalf("name = %q, want custom", name)
	}
}

func TestResolveModuleName_EmptyName(t *testing.T) {
	name := resolveModuleName(map[string]any{"name": ""}, "default")
	if name != "default" {
		t.Fatalf("name = %q, want default", name)
	}
}

func TestResolveModuleName_NameNotString(t *testing.T) {
	name := resolveModuleName(map[string]any{"name": 42}, "default")
	if name != "default" {
		t.Fatalf("name = %q, want default", name)
	}
}
