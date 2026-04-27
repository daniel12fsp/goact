package bar

import (
	module "bar/components"
	"bar/components/battery"
	"bar/components/cpu"
	"bar/components/datetime"
	"bar/components/disk"
	"bar/components/microphone"
	"bar/components/ram"
	"bar/components/traybar"
	"bar/components/volume"
	"bar/components/workspace"
	dsl "ui_toolkit/dsl"
	uicomponent "ui_toolkit/ui/components"
)

var traybarForceTake bool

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

func SetMonitorInfos(monitors []MonitorInfo) {
	monitorInfos = monitors
}

type ModuleFactory interface {
	Create(name string) module.Module
}

type ModuleFactoryFunc func(name string) module.Module

func (f ModuleFactoryFunc) Create(name string) module.Module {
	if f == nil {
		return nil
	}
	return f(name)
}

var defaultModuleFactory ModuleFactory = ModuleFactoryFunc(func(name string) module.Module {
	switch name {
	case "workspace":
		return workspace.New()
	case "cpu":
		return cpu.New()
	case "ram":
		return ram.New()
	case "disk":
		return disk.New()
	case "battery":
		return battery.New()
	case "volume":
		return volume.New()
	case "microphone":
		return microphone.New()
	case "datetime":
		return datetime.New()
	case "traybar":
		return traybar.New()
	default:
		return nil
	}
})

func SetTraybarForceTake(force bool) {
	traybarForceTake = force
}

func RenderRoot() dsl.Element {
	root, _ := renderWithFactory(defaultModuleFactory, nil)
	return root
}

func RenderRootForMonitor(monitorID string) dsl.Element {
	monitor := &MonitorInfo{ID: monitorID}
	for _, m := range monitorInfos {
		if m.ID == monitorID {
			monitor = &m
			break
		}
	}
	root, _ := renderWithFactory(defaultModuleFactory, monitor)
	return root
}

func render() (dsl.Element, []string) {
	return renderWithFactory(defaultModuleFactory, nil)
}

func renderWithFactory(factory ModuleFactory, monitor *MonitorInfo) (dsl.Element, []string) {
	moduleFactory := factory
	if moduleFactory == nil {
		moduleFactory = defaultModuleFactory
	}

	isPrimary := false
	monitorID := ""
	monitorX := 0
	monitorY := 0
	monitorWidth := 1920
	_ = monitorY // used in style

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

	workspaceModule := newModule(moduleFactory, "workspace")

	type Configurer interface {
		Configure(cfg interface{}) error
	}
	if configurable, ok := workspaceModule.(Configurer); ok && monitorID != "" {
		defaultCfg := workspace.DefaultConfig()
		defaultCfg.MonitorID = monitorID
		configurable.Configure(defaultCfg)
	}
	cpuModule := newModule(moduleFactory, "cpu")
	ramModule := newModule(moduleFactory, "ram")
	diskModule := newModule(moduleFactory, "disk")
	batteryModule := newModule(moduleFactory, "battery")
	volumeModule := newModule(moduleFactory, "volume")
	microphoneModule := newModule(moduleFactory, "microphone")
	datetimeModule := newModule(moduleFactory, "datetime")

	var traybarModule module.Module
	if isPrimary {
		traybarModule = newModule(moduleFactory, "traybar")
		traybarConfig := struct {
			forceTake bool
			monitorID string
			isPrimary bool
		}{
			forceTake: traybarForceTake,
			monitorID: monitorID,
			isPrimary: true,
		}
		if configurable, ok := traybarModule.(interface{ Configure(interface{}) }); ok {
			configurable.Configure(traybarConfig)
		}
	}

	order := []string{"workspace", "cpu", "ram", "disk", "battery", "volume", "microphone", "datetime"}
	if isPrimary {
		order = append(order, "traybar")
	}

	centerModules := []dsl.Element{
		dsl.Module("cpu", map[string]any{"interval": "60s"}, cpuModule),
		dsl.Module("ram", map[string]any{"interval": "2s"}, ramModule),
		dsl.Module("disk", map[string]any{"interval": "30s"}, diskModule),
		dsl.Module("battery", map[string]any{"interval": "30s"}, batteryModule),
		dsl.Module("volume", map[string]any{"interval": "2s"}, volumeModule),
		dsl.Module("microphone", map[string]any{"interval": "2s"}, microphoneModule),
		dsl.Module("datetime", map[string]any{
			"interval": "1s",
			"style": map[string]any{
				"padding": [4]int{0, 5, 0, 5},
			},
		}, datetimeModule),
	}

	if isPrimary {
		centerModules = append(centerModules, dsl.Module("traybar", map[string]any{"interval": "1s"}, traybarModule))
	}

	root := dsl.Window(map[string]any{
		"title":        "my_bar",
		"width":        monitorWidth,
		"height":       30,
		"monitorID":    monitorID,
		"monitorX":     monitorX,
		"monitorY":     monitorY,
		"monitorWidth": monitorWidth,
		"style": map[string]any{
			"position":    "bottom",
			"font":        "FiraCode Nerd Font",
			"maxUpdateHz": 30,
		},
	},
		dsl.Flex(map[string]any{"direction": "row", "justify": "space-between", "gap": 0},
			dsl.Module("workspace", map[string]any{"interval": "1s"}, workspaceModule),
			dsl.Flex(map[string]any{"direction": "row", "justify": "flex-start", "gap": 0}, centerModules...),
		),
	)

	return root, order
}

func newModule(factory ModuleFactory, name string) module.Module {
	if factory == nil {
		return defaultModuleFactory.Create(name)
	}
	module := factory.Create(name)
	if module != nil {
		return module
	}
	return defaultModuleFactory.Create(name)
}

func toElementSpec(el dsl.Element) uicomponent.ElementSpec {
	out := uicomponent.ElementSpec{
		Type:  el.Type,
		Props: el.Props,
		Text:  el.Text,
	}
	if len(el.Children) > 0 {
		out.Children = make([]uicomponent.ElementSpec, 0, len(el.Children))
		for _, child := range el.Children {
			out.Children = append(out.Children, toElementSpec(child))
		}
	}
	return out
}
