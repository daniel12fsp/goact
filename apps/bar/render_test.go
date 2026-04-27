package bar

import (
	"context"
	"testing"

	module "bar/components"
	"ui_toolkit/dsl"
)

const elementTypeWindow = "window"

func TestRenderRoot(t *testing.T) {
	root := RenderRoot()
	if root.Type != elementTypeWindow {
		t.Errorf("expected window type, got %s", root.Type)
	}
}

func TestRenderRootDefaultTheme(t *testing.T) {
	root := RenderRoot()

	if root.Type != elementTypeWindow {
		t.Errorf("expected window type, got %s", root.Type)
	}
}

type testModule struct{}

func (testModule) Start(context.Context, module.ModuleHost) error { return nil }
func (testModule) Stop() error                                    { return nil }
func (testModule) Render(context.Context) (*module.RenderTree, error) {
	return &module.RenderTree{Root: &module.Node{Type: module.NodeContainer}}, nil
}
func (testModule) HandleEvent(context.Context, module.UIEvent) bool { return false }

func TestRenderWithFactory_UsesInjectedModules(t *testing.T) {
	root, order := renderWithFactory(ModuleFactoryFunc(func(name string) module.Module {
		if name == "traybar" {
			return nil
		}
		return testModule{}
	}), nil)

	if root.Type != elementTypeWindow {
		t.Fatalf("expected window type, got %s", root.Type)
	}
	if len(order) != 9 {
		t.Fatalf("expected 9 modules in order, got %d", len(order))
	}

	trayModule := findModuleInstance(root, "traybar")
	if trayModule == nil {
		t.Fatal("expected traybar module instance to fallback to default factory")
	}
}

func findModuleInstance(root dsl.Element, name string) module.Module {
	var out module.Module
	var visit func(dsl.Element)
	visit = func(el dsl.Element) {
		if out != nil {
			return
		}
		if el.Type == "module" {
			if moduleName, _ := el.Props["name"].(string); moduleName == name {
				mod, _ := el.Props[dsl.PropModuleInstance].(module.Module)
				out = mod
				return
			}
		}
		for _, child := range el.Children {
			visit(child)
		}
	}
	visit(root)
	return out
}

func TestToElementSpecWindow(t *testing.T) {
	el := dsl.Window(map[string]any{"title": "test"})
	spec := toElementSpec(el)

	if spec.Type != elementTypeWindow {
		t.Errorf("expected window type, got %s", spec.Type)
	}
	if spec.Props["title"] != "test" {
		t.Errorf("expected title 'test', got %v", spec.Props["title"])
	}
}

func TestToElementSpecWithChildren(t *testing.T) {
	el := dsl.Window(nil,
		dsl.Text("child1"),
		dsl.Text("child2"),
	)
	spec := toElementSpec(el)

	if len(spec.Children) != 2 {
		t.Errorf("expected 2 children, got %d", len(spec.Children))
	}
}

func TestToElementSpecFlex(t *testing.T) {
	el := dsl.Flex(map[string]any{"direction": "row"})
	spec := toElementSpec(el)

	if spec.Type != "flex" {
		t.Errorf("expected flex type, got %s", spec.Type)
	}
}

func TestToElementSpecText(t *testing.T) {
	el := dsl.Text("hello")
	spec := toElementSpec(el)

	if spec.Type != "text" {
		t.Errorf("expected text type, got %s", spec.Type)
	}
	if spec.Text != "hello" {
		t.Errorf("expected text 'hello', got '%s'", spec.Text)
	}
}

func TestToElementSpecButton(t *testing.T) {
	el := dsl.Button("click me", nil)
	spec := toElementSpec(el)

	if spec.Type != "button" {
		t.Errorf("expected button type, got %s", spec.Type)
	}
	if spec.Text != "click me" {
		t.Errorf("expected text 'click me', got '%s'", spec.Text)
	}
}

func TestToElementSpecNested(t *testing.T) {
	el := dsl.Window(nil,
		dsl.Flex(nil,
			dsl.Text("a"),
			dsl.Text("b"),
		),
	)
	spec := toElementSpec(el)

	if len(spec.Children) != 1 {
		t.Fatal("expected 1 flex child")
	}
	if len(spec.Children[0].Children) != 2 {
		t.Errorf("expected 2 nested text children")
	}
}

func TestRenderForMonitor_PrimaryIncludesTraybar(t *testing.T) {
	SetMonitorInfos([]MonitorInfo{
		{ID: "eDP-1", Primary: true, Width: 1920, Height: 1080},
	})
	_, order := renderWithFactory(defaultModuleFactory, &MonitorInfo{ID: "eDP-1", Primary: true, Width: 1920})

	if len(order) != 9 {
		t.Errorf("primary monitor: expected 9 modules, got %d", len(order))
	}
	if !contains(order, "traybar") {
		t.Error("primary monitor: expected traybar to be present")
	}
	if !contains(order, "workspace") {
		t.Error("primary monitor: expected workspace to be present")
	}
}

func TestRenderForMonitor_SecondaryExcludesTraybar(t *testing.T) {
	SetMonitorInfos([]MonitorInfo{
		{ID: "eDP-1", Primary: true, Width: 1920, Height: 1080},
		{ID: "HDMI-1", Primary: false, Width: 1920, Height: 1080, X: 1920},
	})
	_, order := renderWithFactory(defaultModuleFactory, &MonitorInfo{ID: "HDMI-1", Primary: false, Width: 1920, X: 1920})

	if len(order) != 8 {
		t.Errorf("secondary monitor: expected 8 modules, got %d", len(order))
	}
	if contains(order, "traybar") {
		t.Error("secondary monitor: expected traybar to NOT be present")
	}
	if !contains(order, "workspace") {
		t.Error("secondary monitor: expected workspace to be present")
	}
}

func TestRenderForMonitor_AllMonitorsHaveCenterModules(t *testing.T) {
	primary := &MonitorInfo{ID: "eDP-1", Primary: true, Width: 1920}
	secondary := &MonitorInfo{ID: "HDMI-1", Primary: false, Width: 1920, X: 1920}

	_, orderPrimary := renderWithFactory(defaultModuleFactory, primary)
	_, orderSecondary := renderWithFactory(defaultModuleFactory, secondary)

	centerModules := []string{"cpu", "ram", "disk", "battery", "volume", "microphone", "datetime"}
	for _, mod := range centerModules {
		if !contains(orderPrimary, mod) {
			t.Errorf("primary: expected %s to be present", mod)
		}
		if !contains(orderSecondary, mod) {
			t.Errorf("secondary: expected %s to be present", mod)
		}
	}
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
