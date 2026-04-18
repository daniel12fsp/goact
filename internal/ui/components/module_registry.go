package components

func GetModuleComponent(kind string, props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, text string) Component {
	switch kind {
	case "workspace":
		return NewWorkspaceComponent(props, moduleOutputs, getModule, text)
	case "cpu":
		return NewCPUComponent(props, moduleOutputs, getModule, text)
	case "ram":
		return NewRAMComponent(props, moduleOutputs, getModule, text)
	case "disk":
		return NewDiskComponent(props, moduleOutputs, getModule, text)
	case "battery":
		return NewBatteryComponent(props, moduleOutputs, getModule, text)
	case "volume":
		return NewVolumeComponent(props, moduleOutputs, getModule, text)
	case "microphone":
		return NewMicrophoneComponent(props, moduleOutputs, getModule, text)
	case "datetime":
		return NewDatetimeComponent(props, moduleOutputs, getModule, text)
	case "traybar":
		return NewTraybarComponent(props, moduleOutputs, getModule, text)
	case "space":
		return NewSpaceComponent(props, moduleOutputs, getModule, text)
	default:
		panic("ui: unknown componentKind: " + kind)
	}
}
