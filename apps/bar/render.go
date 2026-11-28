package bar

import (
	module "bar/components"
	"bar/components/battery"
	"bar/components/cpu"
	"bar/components/datetime"
	"bar/components/disk"
	"bar/components/microphone"
	"bar/components/pebble"
	"bar/components/ram"
	"bar/components/traybar"
	"bar/components/volume"
	"bar/components/workspace"
	dsl "toolkit/dsl"
	"toolkit/ui/components"
)

var traybarForceTake bool = true

// MonitorInfo holds information about a physical display monitor.
type MonitorInfo struct {
	ID      string
	Name    string
	X       int
	Y       int
	Width   int
	Height  int
	Primary bool
	Scale   float64
}

var monitorInfos []MonitorInfo

// SetMonitorInfos sets the available monitor information.
func SetMonitorInfos(monitors []MonitorInfo) {
	monitorInfos = monitors
}

func showTrayOnMonitor(monitorID string, primary bool) bool {
	return monitorID != "" && supportsTray() && (primary || trayMonitorVisibility() == "all")
}

// SetTraybarForceTake sets whether the traybar should forcibly take ownership.
func SetTraybarForceTake(force bool) {
	traybarForceTake = force
}

// RenderRoot returns the full DSL element tree for the default monitor.
func RenderRoot() dsl.Element {
	root, _ := render(nil)
	return root
}

// RenderRootForMonitor returns the DSL element tree for a specific monitor.
func RenderRootForMonitor(monitorID string) dsl.Element {
	var monitor *MonitorInfo
	for _, m := range monitorInfos {
		if m.ID == monitorID {
			monitor = &m
			break
		}
	}
	if monitor == nil {
		monitor = &MonitorInfo{ID: monitorID}
	}
	root, _ := render(monitor)
	return root
}

func render(monitor *MonitorInfo) (dsl.Element, []string) {
	return renderWithComponents(monitor, nil)
}

func renderWithComponents(monitor *MonitorInfo, instances map[string]module.Component) (dsl.Element, []string) {
	component := func(def components.ComponentDef, props map[string]any) dsl.Element {
		props["fallbackTooltip"] = def.ComponentName()
		props["centerTextInk"] = true
		if def.ComponentName() != "workspace" {
			props["style"] = map[string]any{
				"background":   "#262736ff",
				"borderColor":  "#3b3e53ff",
				"borderWidth":  1,
				"borderRadius": 7,
				"padding":      [4]int{2, 8, 2, 8},
			}
		}
		if instance := instances[def.ComponentName()]; instance != nil {
			return dsl.Module(def.ComponentName(), props, instance)
		}
		return dsl.Component(def, props)
	}
	isPrimary := false
	monitorID := ""
	monitorX := 0
	monitorY := 0
	monitorWidth := 1920

	if monitor != nil {
		isPrimary = monitor.Primary
		monitorID = monitor.ID
		monitorX = monitor.X
		monitorY = monitor.Y
		monitorWidth = monitor.Width
	} else if len(monitorInfos) > 0 {
		for _, m := range monitorInfos {
			if m.Primary {
				monitorID = m.ID
				isPrimary = true
				monitorX = m.X
				monitorY = m.Y
				monitorWidth = m.Width
				break
			}
		}
		if monitorID == "" {
			monitorID = monitorInfos[0].ID
			isPrimary = monitorInfos[0].Primary
			monitorX = monitorInfos[0].X
			monitorY = monitorInfos[0].Y
			monitorWidth = monitorInfos[0].Width
		}
	}

	trayEnabled := showTrayOnMonitor(monitorID, isPrimary)
	order := []string{"workspace", "cpu", "ram", "disk", "battery", "pebble", "volume", "microphone", "datetime"}
	if trayEnabled {
		order = append(order, "traybar")
	}

	centerComponents := []dsl.Element{
		component(cpu.CPU, map[string]any{"interval": "60s"}),
		component(ram.RAM, map[string]any{"interval": "2s"}),
		component(disk.Disk, map[string]any{"interval": "30s"}),
		component(battery.Battery, map[string]any{"interval": "30s"}),
		component(pebble.Def{}, map[string]any{}),
		component(volume.Volume, map[string]any{"interval": "2s"}),
		component(microphone.Microphone, map[string]any{"interval": "2s"}),
		component(datetime.Datetime, map[string]any{"interval": "1s"}),
	}

	if trayEnabled {
		centerComponents = append(centerComponents, component(traybar.Traybar, map[string]any{"interval": "1s"}))
	}

	root := dsl.Window(map[string]any{
		"title":        "ui_toolkit",
		"width":        monitorWidth,
		"height":       32,
		"monitorID":    monitorID,
		"monitorX":     monitorX,
		"monitorY":     monitorY,
		"monitorWidth": monitorWidth,
		"style": map[string]any{
			"position":    "bottom",
			"font":        "FiraCode Nerd Font",
			"maxUpdateHz": 30,
			"background":  "#00000000",
		},
	},
		dsl.Flex(map[string]any{
			"direction": "row", "justify": "space-between", "align": "center",
			"style": map[string]any{
				"background": "#00000000",
				"width":      monitorWidth - 40,
				"margin":     [4]int{2, 12, 2, 12}, "padding": [4]int{0, 8, 0, 8},
			},
		},
			component(workspace.Workspace, map[string]any{"interval": "1s"}),
			dsl.Flex(map[string]any{"direction": "row", "justify": "flex-start", "align": "center", "gap": 8}, centerComponents...),
		),
	)

	return root, order
}
