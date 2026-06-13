package app

import (
	"toolkit/core"
	"toolkit/flex"
	"toolkit/ui"

	"toolkit/apps/bar/app/services"
)

// App is the signal-driven status bar application.
//
// Layout: left zone (workspace) | center zone (metrics + traybar in fixed order).
// Components manage their own goroutines and signals.
// Render reads component Render trees and builds the flex layout.
type App struct {
	Workspace  *Workspace
	CPU        *CPU
	RAM        *RAM
	Disk       *Disk
	Battery    *Battery
	Volume     *Volume
	Microphone *Microphone
	DateTime   *DateTime
	TrayBar    *TrayBar

	trayHost TrayHost
}

// TrayHost is the lifecycle interface for a system tray host.
type TrayHost = interface {
	Start(windowID uintptr) error
	Stop() error
}

// ConfigureLaunch forwards resolved launch configuration to optional app services.
func (b *App) ConfigureLaunch(ctx core.LaunchContext) error {
	if ds, ok := b.trayHost.(interface{ SetDiagnostics(bool) }); ok {
		ds.SetDiagnostics(ctx.Diagnostics)
	}
	return nil
}

// OnDriverReady starts the tray host with the given window ID.
func (b *App) OnDriverReady(windowID uintptr) {
	if b.trayHost != nil && windowID != 0 {
		if err := b.trayHost.Start(windowID); err != nil {
			core.EmitError("tray start", err)
		}
	}
}

// Config holds service implementations and optional overrides.
type Config struct {
	WMService      services.WMService
	CPUService     services.CPUService
	RAMService     services.RAMService
	DiskService    services.DiskService
	BatteryService services.BatteryService
	VolumeService  services.VolumeService
	MicService     services.MicService
	ClockService   services.ClockService
	TrayService    services.TrayService

	// TrayHost manages the system tray lifecycle (Start/Stop).
	// When nil, no tray host is available.
	TrayHost interface {
		Start(windowID uintptr) error
		Stop() error
	}

	DiskMountPoint string
}

// DefaultConfig returns an empty bar app configuration. Command packages should
// inject real platform services explicitly.
func DefaultConfig() Config { return Config{} }

// New creates a bar app with the given service implementations.
func New(cfg Config) (*App, error) {
	mp := cfg.DiskMountPoint
	if mp == "" {
		mp = DefaultDiskMountPoint
	}
	return &App{
		Workspace:  NewWorkspace(cfg.WMService, DefaultWorkspacePollInterval),
		CPU:        NewCPU(cfg.CPUService, DefaultCPUPollInterval),
		RAM:        NewRAM(cfg.RAMService, DefaultRAMPollInterval),
		Disk:       NewDisk(cfg.DiskService, mp, DefaultDiskPollInterval),
		Battery:    NewBattery(cfg.BatteryService, DefaultBatteryPollInterval),
		Volume:     NewVolume(cfg.VolumeService, DefaultVolumePollInterval),
		Microphone: NewMicrophone(cfg.MicService, DefaultMicPollInterval),
		DateTime:   NewDateTime(cfg.ClockService, DefaultClockTickInterval),
		TrayBar:    NewTrayBar(cfg.TrayService),
		trayHost:   cfg.TrayHost,
	}, nil
}

// DefaultSize returns "100%" x "36px".
func (b *App) DefaultSize() (string, string) { return "100%", "36px" }

// AssetDir returns the bar icon directory.
func (b *App) AssetDir() string { return "apps/bar/assets/icons" }

// WindowPlacement returns PlaceBarBottomLeft to dock at screen bottom.
func (b *App) WindowPlacement() core.WindowPlacement { return core.PlaceBarBottomLeft }

// NodeIdentity returns the instance key for event routing.
func (b *App) NodeIdentity() string { return "bar" }

// Close releases resources including the tray host.
func (b *App) Close() error {
	if b.trayHost != nil {
		if err := b.trayHost.Stop(); err != nil {
			core.EmitError("tray stop", err)
		}
	}
	return nil
}

// Render returns the current render tree.
// Layout: space-between Row with workspace on left, metrics + traybar on right.
func (b *App) Render(vp flex.Rect) *ui.Node {
	// Right zone: metrics row followed by traybar.
	rightChildren := []ui.NodeChild{
		ui.Row([]ui.Option{
			ui.AlignItems(flex.AlignItemsCenter),
			ui.Gap(segmentGap),
		},
			ui.Child(b.CPU),
			ui.Child(b.RAM),
			ui.Child(b.Disk),
			ui.Child(b.Battery),
			ui.Child(b.Volume),
			ui.Child(b.Microphone),
			ui.Child(b.DateTime),
		),
	}
	if tr := b.TrayBar.Render(nil); tr != nil {
		rightChildren = append(rightChildren, ui.Child(b.TrayBar))
	}

	return ui.Row([]ui.Option{
		ui.WithStyle(barStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifySpaceBetween),
		ui.Gap(0),
	},
		ui.Child(b.Workspace),
		ui.Row([]ui.Option{
			ui.AlignItems(flex.AlignItemsCenter),
			ui.Gap(segmentGap),
		}, rightChildren...),
	)
}
