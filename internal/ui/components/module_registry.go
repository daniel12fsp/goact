package components

type moduleComponentFactory func(
	props map[string]any,
	moduleOutputs map[string]*RenderTree,
	getModule func(string) RuntimeComponent,
	text string,
) Component

var moduleComponentFactories = map[string]moduleComponentFactory{
	"workspace": func(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, text string) Component {
		return NewWorkspaceComponent(props, moduleOutputs, getModule, text)
	},
	"cpu": func(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, text string) Component {
		return NewCPUComponent(props, moduleOutputs, getModule, text)
	},
	"ram": func(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, text string) Component {
		return NewRAMComponent(props, moduleOutputs, getModule, text)
	},
	"disk": func(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, text string) Component {
		return NewDiskComponent(props, moduleOutputs, getModule, text)
	},
	"battery": func(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, text string) Component {
		return NewBatteryComponent(props, moduleOutputs, getModule, text)
	},
	"volume": func(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, text string) Component {
		return NewVolumeComponent(props, moduleOutputs, getModule, text)
	},
	"microphone": func(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, text string) Component {
		return NewMicrophoneComponent(props, moduleOutputs, getModule, text)
	},
	"datetime": func(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, text string) Component {
		return NewDatetimeComponent(props, moduleOutputs, getModule, text)
	},
	"traybar": func(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, text string) Component {
		return NewTraybarComponent(props, moduleOutputs, getModule, text)
	},
	"space": func(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, text string) Component {
		return NewSpaceComponent(props, moduleOutputs, getModule, text)
	},
}

func GetModuleComponent(kind string, props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, text string) Component {
	factory, ok := moduleComponentFactories[kind]
	if !ok {
		panic("ui: unknown componentKind: " + kind)
	}
	return factory(props, moduleOutputs, getModule, text)
}
