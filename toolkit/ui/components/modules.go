package components

import (
	"context"
)

// ModuleComponent wraps a moduleBase to provide a generic module UI component.
type ModuleComponent struct{ moduleBase }

// WorkspaceComponent is an alias for ModuleComponent used for workspace modules.
type WorkspaceComponent = ModuleComponent

// CPUComponent is an alias for ModuleComponent representing a CPU module.
type CPUComponent = ModuleComponent

// RAMComponent is an alias for ModuleComponent representing a RAM module.
type RAMComponent = ModuleComponent

// DiskComponent is an alias for ModuleComponent representing a disk module.
type DiskComponent = ModuleComponent

// BatteryComponent is an alias for ModuleComponent representing a battery module.
type BatteryComponent = ModuleComponent

// VolumeComponent is an alias for ModuleComponent representing a volume module.
type VolumeComponent = ModuleComponent

// MicrophoneComponent is an alias for ModuleComponent representing a microphone module.
type MicrophoneComponent = ModuleComponent

// DatetimeComponent is an alias for ModuleComponent representing a datetime module.
type DatetimeComponent = ModuleComponent

// TraybarComponent is an alias for ModuleComponent representing a traybar module.
type TraybarComponent = ModuleComponent

// SpaceComponent is an alias for ModuleComponent representing a spacer module.
type SpaceComponent = ModuleComponent

// NewModuleComponent creates a new ModuleComponent with the given properties.
func NewModuleComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *ModuleComponent {
	name := resolveModuleName(props, "module")
	return &ModuleComponent{moduleBase: newModuleBase(name, text, props, moduleOutputs, getModule, module)}
}

// NewWorkspaceComponent creates a new workspace component.
func NewWorkspaceComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *WorkspaceComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

// NewCPUComponent creates a new CPU component.
func NewCPUComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *CPUComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

// NewRAMComponent creates a new RAM component.
func NewRAMComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *RAMComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

// NewDiskComponent creates a new disk component.
func NewDiskComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *DiskComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

// NewBatteryComponent creates a new battery component.
func NewBatteryComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *BatteryComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

// NewVolumeComponent creates a new volume component.
func NewVolumeComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *VolumeComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

// NewMicrophoneComponent creates a new microphone component.
func NewMicrophoneComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *MicrophoneComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

// NewDatetimeComponent creates a new datetime component.
func NewDatetimeComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *DatetimeComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

// NewTraybarComponent creates a new traybar component.
func NewTraybarComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *TraybarComponent {
	return NewModuleComponent(props, moduleOutputs, getModule, module, text)
}

// NewSpaceComponent creates a new spacer component.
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

// Render renders the module by delegating to moduleBase.
func (c *ModuleComponent) Render(ctx context.Context) (*RenderTree, error) {
	return c.moduleBase.Render(ctx)
}
