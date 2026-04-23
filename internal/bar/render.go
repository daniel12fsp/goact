package bar

import (
	"my_bar/internal/bar/components/battery"
	"my_bar/internal/bar/components/cpu"
	"my_bar/internal/bar/components/datetime"
	"my_bar/internal/bar/components/disk"
	"my_bar/internal/bar/components/microphone"
	"my_bar/internal/bar/components/ram"
	"my_bar/internal/bar/components/traybar"
	"my_bar/internal/bar/components/volume"
	"my_bar/internal/bar/components/workspace"
	dsl "my_bar/internal/ui_toolkit/dsl"
	renderpkg "my_bar/internal/ui_toolkit/render"
	uicomponent "my_bar/internal/ui_toolkit/ui/components"
)

var traybarForceTake bool

func SetTraybarForceTake(force bool) {
	traybarForceTake = force
}

type ThemeConfig = renderpkg.ThemeConfig

func DefaultThemeConfig() ThemeConfig {
	return renderpkg.DefaultThemeConfig()
}

func RenderRoot(theme ThemeConfig) dsl.Element {
	root, _ := render(toComponentTheme(theme))
	return root
}

func render(theme *uicomponent.Theme) (dsl.Element, []string) {
	workspaceModule := workspace.New()
	cpuModule := cpu.New()
	ramModule := ram.New()
	diskModule := disk.New()
	batteryModule := battery.New()
	volumeModule := volume.New()
	microphoneModule := microphone.New()
	datetimeModule := datetime.New()
	traybarModule := traybar.New()

	if configurable, ok := traybarModule.(interface{ Configure(interface{}) }); ok {
		configurable.Configure(struct{ forceTake bool }{traybarForceTake})
	}
	order := []string{"workspace", "cpu", "ram", "disk", "battery", "volume", "microphone", "datetime", "traybar"}

	root := dsl.Window(map[string]any{
		"title":  "my_bar",
		"width":  1920,
		"height": 30,
		"style": map[string]any{
			"position":    "bottom",
			"font":        "FiraCode Nerd Font",
			"maxUpdateHz": 30,
		},
	},
		dsl.Flex(map[string]any{"direction": "row", "justify": "space-between", "gap": 0},
			dsl.Module("workspace", map[string]any{"interval": "1s", "theme": theme}, workspaceModule),
			dsl.Flex(map[string]any{"direction": "row", "justify": "flex-start", "gap": 3},
				dsl.Module("cpu", map[string]any{"interval": "60s", "theme": theme}, cpuModule),
				dsl.Module("ram", map[string]any{"interval": "2s", "theme": theme}, ramModule),
				dsl.Module("disk", map[string]any{"interval": "30s", "theme": theme}, diskModule),
				dsl.Module("battery", map[string]any{"interval": "30s", "theme": theme}, batteryModule),
				dsl.Module("volume", map[string]any{"interval": "2s", "theme": theme}, volumeModule),
				dsl.Module("microphone", map[string]any{"interval": "2s", "theme": theme}, microphoneModule),
				dsl.Module("datetime", map[string]any{"interval": "1s", "theme": theme}, datetimeModule),
				dsl.Module("traybar", map[string]any{"interval": "1s", "theme": theme}, traybarModule),
			),
		),
	)

	return root, order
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
