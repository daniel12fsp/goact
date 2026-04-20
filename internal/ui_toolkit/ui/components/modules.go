package components

import (
	"context"
)

type WorkspaceComponent struct{ moduleBase }
type CPUComponent struct{ moduleBase }
type RAMComponent struct{ moduleBase }
type DiskComponent struct{ moduleBase }
type BatteryComponent struct{ moduleBase }
type VolumeComponent struct{ moduleBase }
type MicrophoneComponent struct{ moduleBase }
type DatetimeComponent struct{ moduleBase }
type TraybarComponent struct{ moduleBase }
type SpaceComponent struct{ moduleBase }

func NewWorkspaceComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *WorkspaceComponent {
	return &WorkspaceComponent{moduleBase: newModuleBase(resolveModuleName(props, "workspace"), text, props, moduleOutputs, getModule, module)}
}

func NewCPUComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *CPUComponent {
	return &CPUComponent{moduleBase: newModuleBase(resolveModuleName(props, "cpu"), text, props, moduleOutputs, getModule, module)}
}

func NewRAMComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *RAMComponent {
	return &RAMComponent{moduleBase: newModuleBase(resolveModuleName(props, "ram"), text, props, moduleOutputs, getModule, module)}
}

func NewDiskComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *DiskComponent {
	return &DiskComponent{moduleBase: newModuleBase(resolveModuleName(props, "disk"), text, props, moduleOutputs, getModule, module)}
}

func NewBatteryComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *BatteryComponent {
	return &BatteryComponent{moduleBase: newModuleBase(resolveModuleName(props, "battery"), text, props, moduleOutputs, getModule, module)}
}

func NewVolumeComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *VolumeComponent {
	return &VolumeComponent{moduleBase: newModuleBase(resolveModuleName(props, "volume"), text, props, moduleOutputs, getModule, module)}
}

func NewMicrophoneComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *MicrophoneComponent {
	return &MicrophoneComponent{moduleBase: newModuleBase(resolveModuleName(props, "microphone"), text, props, moduleOutputs, getModule, module)}
}

func NewDatetimeComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *DatetimeComponent {
	return &DatetimeComponent{moduleBase: newModuleBase(resolveModuleName(props, "datetime"), text, props, moduleOutputs, getModule, module)}
}

func NewTraybarComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *TraybarComponent {
	return &TraybarComponent{moduleBase: newModuleBase(resolveModuleName(props, "traybar"), text, props, moduleOutputs, getModule, module)}
}

func NewSpaceComponent(props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, module RuntimeComponent, text string) *SpaceComponent {
	return &SpaceComponent{moduleBase: newModuleBase(resolveModuleName(props, "space"), text, props, moduleOutputs, getModule, module)}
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

func (c *WorkspaceComponent) Render(ctx context.Context) (*RenderTree, error) {
	return c.moduleBase.Render(ctx)
}
func (c *CPUComponent) Render(ctx context.Context) (*RenderTree, error) {
	return c.moduleBase.Render(ctx)
}
func (c *RAMComponent) Render(ctx context.Context) (*RenderTree, error) {
	return c.moduleBase.Render(ctx)
}
func (c *DiskComponent) Render(ctx context.Context) (*RenderTree, error) {
	return c.moduleBase.Render(ctx)
}
func (c *BatteryComponent) Render(ctx context.Context) (*RenderTree, error) {
	return c.moduleBase.Render(ctx)
}
func (c *VolumeComponent) Render(ctx context.Context) (*RenderTree, error) {
	return c.moduleBase.Render(ctx)
}
func (c *MicrophoneComponent) Render(ctx context.Context) (*RenderTree, error) {
	return c.moduleBase.Render(ctx)
}
func (c *DatetimeComponent) Render(ctx context.Context) (*RenderTree, error) {
	return c.moduleBase.Render(ctx)
}
func (c *TraybarComponent) Render(ctx context.Context) (*RenderTree, error) {
	return c.moduleBase.Render(ctx)
}
func (c *SpaceComponent) Render(ctx context.Context) (*RenderTree, error) {
	return c.moduleBase.Render(ctx)
}
