package components

import (
	"context"
)

type ModuleComponent struct{ moduleBase }

type WorkspaceComponent = ModuleComponent
type CPUComponent = ModuleComponent
type RAMComponent = ModuleComponent
type DiskComponent = ModuleComponent
type BatteryComponent = ModuleComponent
type VolumeComponent = ModuleComponent
type MicrophoneComponent = ModuleComponent
type DatetimeComponent = ModuleComponent
type TraybarComponent = ModuleComponent
type SpaceComponent = ModuleComponent

func NewModuleComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *ModuleComponent {
	name := resolveModuleName(props, "module")
	return &ModuleComponent{moduleBase: newModuleBase(name, text, props, moduleOutputs, getModule, module)}
}

func NewWorkspaceComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *WorkspaceComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

func NewCPUComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *CPUComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

func NewRAMComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *RAMComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

func NewDiskComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *DiskComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

func NewBatteryComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *BatteryComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

func NewVolumeComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *VolumeComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

func NewMicrophoneComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *MicrophoneComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

func NewDatetimeComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *DatetimeComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

func NewTraybarComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *TraybarComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

func NewSpaceComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *SpaceComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

func resolveModuleName(props map[string]any, defaultName string) string {
	if props == nil {
		return defaultName
	}
	if name, ok := props["name"].(string); ok && name != "" {
		return name
	}
	return defaultName
}

func (c *ModuleComponent) Render(ctx context.Context) (*RenderTree, error) {
	return c.moduleBase.Render(ctx)
}
