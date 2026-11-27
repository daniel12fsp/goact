package bar

import (
	"testing"

	dsl "toolkit/dsl"
	"toolkit/runtime"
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

func TestToElementSpecWindow(t *testing.T) {
	el := dsl.Window(map[string]any{"title": "test"})
	spec := runtime.ToElementSpec(el)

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
	spec := runtime.ToElementSpec(el)

	if len(spec.Children) != 2 {
		t.Errorf("expected 2 children, got %d", len(spec.Children))
	}
}

func TestToElementSpecFlex(t *testing.T) {
	el := dsl.Flex(map[string]any{"direction": "row"})
	spec := runtime.ToElementSpec(el)

	if spec.Type != "flex" {
		t.Errorf("expected flex type, got %s", spec.Type)
	}
}

func TestToElementSpecText(t *testing.T) {
	el := dsl.Text("hello")
	spec := runtime.ToElementSpec(el)

	if spec.Type != "text" {
		t.Errorf("expected text type, got %s", spec.Type)
	}
	if spec.Text != "hello" {
		t.Errorf("expected text 'hello', got '%s'", spec.Text)
	}
}

func TestToElementSpecButton(t *testing.T) {
	el := dsl.Button("click me", nil)
	spec := runtime.ToElementSpec(el)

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
	spec := runtime.ToElementSpec(el)

	if len(spec.Children) != 1 {
		t.Fatal("expected 1 flex child")
	}
	if len(spec.Children[0].Children) != 2 {
		t.Errorf("expected 2 nested text children")
	}
}

func TestRenderForMonitor_PrimaryIncludesTraybar(t *testing.T) {
	_, order := render(&MonitorInfo{ID: "eDP-1", Primary: true, Width: 1920, Height: 1080})

	assertPrimaryModuleOrder(t, order)
	if !contains(order, "workspace") {
		t.Error("primary monitor: expected workspace to be present")
	}
}

func TestRenderForMonitor_SecondaryTrayMatchesBackend(t *testing.T) {
	_, order := render(&MonitorInfo{ID: "HDMI-1", Primary: false, Width: 1920, Height: 1080, X: 1920})

	wantTray := trayMonitorVisibility() == "all"
	wantCount := 9
	if wantTray {
		wantCount++
	}
	if len(order) != wantCount {
		t.Errorf("secondary monitor: expected %d modules, got %d", wantCount, len(order))
	}
	if contains(order, "traybar") != wantTray {
		t.Error("secondary monitor: traybar presence does not match backend visibility")
	}
	if !contains(order, "workspace") {
		t.Error("secondary monitor: expected workspace to be present")
	}
}

func TestRenderForMonitor_AllMonitorsHaveCenterModules(t *testing.T) {
	primary := &MonitorInfo{ID: "eDP-1", Primary: true, Width: 1920}
	secondary := &MonitorInfo{ID: "HDMI-1", Primary: false, Width: 1920, X: 1920}

	_, orderPrimary := render(primary)
	_, orderSecondary := render(secondary)

	centerModules := []string{"cpu", "ram", "disk", "battery", "pebble", "volume", "microphone", "datetime"}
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

func TestSetMonitorInfos(t *testing.T) {
	SetMonitorInfos([]MonitorInfo{
		{ID: "DP-1", Name: "DisplayPort", Primary: true, Width: 2560, Height: 1440},
		{ID: "HDMI-1", Name: "HDMI", Primary: false, Width: 1920, Height: 1080, X: 2560},
	})
	if len(monitorInfos) != 2 {
		t.Errorf("expected 2 monitors, got %d", len(monitorInfos))
	}
	if monitorInfos[0].ID != "DP-1" {
		t.Errorf("expected DP-1, got %s", monitorInfos[0].ID)
	}
}

func TestSetTraybarForceTake(t *testing.T) {
	SetTraybarForceTake(false)
	if traybarForceTake {
		t.Error("expected traybarForceTake to be false")
	}
	SetTraybarForceTake(true)
	if !traybarForceTake {
		t.Error("expected traybarForceTake to be true")
	}
}

func TestRenderRootForMonitor_WithMatchingMonitor(t *testing.T) {
	monitorInfos = []MonitorInfo{
		{ID: "eDP-1", Primary: true, Width: 1920, Height: 1080},
		{ID: "HDMI-1", Primary: false, Width: 2560, Height: 1440, X: 1920},
	}

	root := RenderRootForMonitor("HDMI-1")
	if root.Type != elementTypeWindow {
		t.Errorf("expected window type, got %s", root.Type)
	}
	if root.Props["monitorID"] != "HDMI-1" {
		t.Errorf("expected monitorID HDMI-1, got %v", root.Props["monitorID"])
	}
}

func TestRenderRootForMonitor_NoMatchingMonitor(t *testing.T) {
	monitorInfos = []MonitorInfo{
		{ID: "eDP-1", Primary: true, Width: 1920},
	}

	root := RenderRootForMonitor("Nonexistent")
	if root.Type != elementTypeWindow {
		t.Errorf("expected window type, got %s", root.Type)
	}
	if root.Props["monitorID"] != "Nonexistent" {
		t.Errorf("expected monitorID Nonexistent, got %v", root.Props["monitorID"])
	}
}

func TestRender_NilMonitorWithNoMonitorInfos(t *testing.T) {
	monitorInfos = nil
	root, order := render(nil)
	if root.Type != elementTypeWindow {
		t.Errorf("expected window type, got %s", root.Type)
	}
	if len(order) != 9 {
		t.Errorf("expected 9 modules (no traybar without primary), got %d", len(order))
	}
	if contains(order, "traybar") {
		t.Error("expected no traybar when no monitor set")
	}
}

func TestRender_NilMonitorWithNonPrimaryInfos(t *testing.T) {
	monitorInfos = []MonitorInfo{
		{ID: "HDMI-1", Primary: false, Width: 1920},
	}
	root, order := render(nil)
	if root.Type != elementTypeWindow {
		t.Errorf("expected window type, got %s", root.Type)
	}
	if root.Props["monitorID"] != "HDMI-1" {
		t.Errorf("expected monitorID HDMI-1, got %v", root.Props["monitorID"])
	}
	want := 9
	if trayMonitorVisibility() == "all" {
		want++
	}
	if len(order) != want {
		t.Errorf("expected %d modules, got %d", want, len(order))
	}
}

func TestRender_NilMonitorWithPrimaryAndNonPrimary(t *testing.T) {
	monitorInfos = []MonitorInfo{
		{ID: "HDMI-1", Primary: false, Width: 1920, X: 1920},
		{ID: "eDP-1", Primary: true, Width: 1920},
	}
	root, order := render(nil)
	if root.Type != elementTypeWindow {
		t.Errorf("expected window type, got %s", root.Type)
	}
	if root.Props["monitorID"] != "eDP-1" {
		t.Errorf("expected monitorID eDP-1, got %v", root.Props["monitorID"])
	}
	assertPrimaryModuleOrder(t, order)
}

func assertPrimaryModuleOrder(t *testing.T, order []string) {
	t.Helper()
	want := 9
	if supportsTray() {
		want++
	}
	if len(order) != want {
		t.Errorf("primary monitor: got %d modules, want %d", len(order), want)
	}
	if contains(order, "traybar") != supportsTray() {
		t.Error("traybar presence does not match backend tray capability")
	}
}
