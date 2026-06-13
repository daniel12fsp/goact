package app

import (
	"toolkit/core"
	"toolkit/flex"
	"toolkit/ui"

	"toolkit/apps/bar/app/services"
)

// Bar is the signal-driven status bar application.
//
// Layout: left zone (workspace) | center zone (metrics + traybar in fixed order).
// Components manage their own goroutines and signals.
// Render reads component Render trees and builds the flex layout.
type Bar struct {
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

// OnDriverReady starts the tray host with the given window ID.
func (b *Bar) OnDriverReady(windowID uintptr) {
	if b.trayHost != nil && windowID != 0 {
		if err := b.trayHost.Start(windowID); err != nil {
			core.EmitError("tray start", err)
		}
	}
}

// BarConfig holds service implementations and optional overrides.
type BarConfig struct {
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

// NewBar creates a Bar with the given service implementations.
func NewBar(cfg BarConfig) *Bar {
	mp := cfg.DiskMountPoint
	if mp == "" {
		mp = DefaultDiskMountPoint
	}
	return &Bar{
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
	}
}

// DefaultSize returns "100%" x "36px".
func (b *Bar) DefaultSize() (string, string) { return "100%", "36px" }

// WindowPlacement returns PlaceBarBottomLeft to dock at screen bottom.
func (b *Bar) WindowPlacement() core.WindowPlacement { return core.PlaceBarBottomLeft }

// NodeIdentity returns the instance key for event routing.
func (b *Bar) NodeIdentity() string { return "bar" }

// Close releases resources including the tray host.
func (b *Bar) Close() error {
	if b.trayHost != nil {
		if err := b.trayHost.Stop(); err != nil {
			core.EmitError("tray stop", err)
		}
	}
	return nil
}

// Render returns the current render tree.
// Layout: space-between Row with workspace on left, metrics + traybar on right.
func (b *Bar) Render(vp flex.Rect) *ui.Node {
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
