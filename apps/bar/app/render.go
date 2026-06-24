package app

import (
	"io"
	"os"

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
//
// App implements core.MultiSurfaceApp: one bar window per connected monitor.
// The TrayBar only renders on the primary monitor.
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

	trayHost       TrayHost
	monitorService services.MonitorService
	cachedMonitors []services.MonitorInfo
}

// TrayHost is the lifecycle interface for a system tray host.
type TrayHost = interface {
	Start(windowID uintptr) error
	Stop() error
}

// ConfigureLaunch forwards resolved launch configuration to optional app services.
func (b *App) ConfigureLaunch(ctx core.LaunchContext) error {
	if ctx.Diagnostics {
		if dw, ok := b.trayHost.(interface{ SetDiagnosticWriter(io.Writer) }); ok {
			dw.SetDiagnosticWriter(os.Stdout)
		}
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
	MonitorService services.MonitorService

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
	app := &App{
		Workspace:      NewWorkspace(cfg.WMService, DefaultWorkspacePollInterval),
		CPU:            NewCPU(cfg.CPUService, DefaultCPUPollInterval),
		RAM:            NewRAM(cfg.RAMService, DefaultRAMPollInterval),
		Disk:           NewDisk(cfg.DiskService, mp, DefaultDiskPollInterval),
		Battery:        NewBattery(cfg.BatteryService, DefaultBatteryPollInterval),
		Volume:         NewVolume(cfg.VolumeService, DefaultVolumePollInterval),
		Microphone:     NewMicrophone(cfg.MicService, DefaultMicPollInterval),
		DateTime:       NewDateTime(cfg.ClockService, DefaultClockTickInterval),
		TrayBar:        NewTrayBar(cfg.TrayService),
		trayHost:       cfg.TrayHost,
		monitorService: cfg.MonitorService,
	}
	// Seed cached monitors from service.
	if app.monitorService != nil {
		ms, err := app.monitorService.Monitors()
		if err != nil {
			core.EmitError("monitor seed", err)
		}
		app.cachedMonitors = ms
	}
	return app, nil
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

// Render returns the current render tree for single-window usage.
// Layout: space-between Row with workspace on left, metrics + traybar on right.
func (b *App) Render(_ flex.Rect) *ui.Node {
	return b.renderBar("", true)
}

// ── core.MultiSurfaceApp implementation ──

// SurfaceIDs returns the IDs of connected monitors.
func (b *App) SurfaceIDs() []string {
	if b.monitorService == nil {
		return []string{"default"}
	}
	// Refresh cached monitors from onChange channel.
	b.drainMonitorChanges()

	ids := make([]string, len(b.cachedMonitors))
	for i, m := range b.cachedMonitors {
		ids[i] = m.ID
	}
	return ids
}

// RenderSurface returns the bar render tree for a single monitor.
func (b *App) RenderSurface(id string, vp flex.Rect) *ui.Node {
	m := b.monitorByID(id)
	primary := m != nil && m.Primary
	return b.renderBar(id, primary)
}

// SurfacePlacement always returns PlaceBarBottomLeft.
func (b *App) SurfacePlacement(id string) core.WindowPlacement {
	return core.PlaceBarBottomLeft
}

// SurfaceSize returns "100%" x "36px" for all surfaces.
func (b *App) SurfaceSize(id string) (string, string) {
	return "100%", "36px"
}

// SurfaceGeometry returns the monitor's position and dimensions.
func (b *App) SurfaceGeometry(id string) (x, y, w, h int) {
	m := b.monitorByID(id)
	if m == nil {
		return 0, 0, 1920, 1080
	}
	return m.X, m.Y, m.W, m.H
}

// ── internal ──

// renderBar builds the bar node tree for a specific monitor.
// monitorID is the RandR output name (empty for single-window fallback).
// isPrimary controls whether the TrayBar is rendered.
func (b *App) renderBar(monitorID string, isPrimary bool) *ui.Node {
	// Set workspace monitor filter.
	b.Workspace.SetMonitorFilter(monitorID)

	// Build right zone: metrics row + traybar (primary only).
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
	if isPrimary {
		if tr := b.TrayBar.Render(nil); tr != nil {
			rightChildren = append(rightChildren, ui.Child(b.TrayBar))
		}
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

// monitorByID returns the cached MonitorInfo for a given ID, or nil.
func (b *App) monitorByID(id string) *services.MonitorInfo {
	for i := range b.cachedMonitors {
		if b.cachedMonitors[i].ID == id {
			return &b.cachedMonitors[i]
		}
	}
	return nil
}

// drainMonitorChanges non-blockingly reads from MonitorService.OnChange
// and refreshes the cached monitor list.
func (b *App) drainMonitorChanges() {
	if b.monitorService == nil {
		return
	}
	ch := b.monitorService.OnChange()
	if ch == nil {
		return
	}
	drained := false
	for {
		select {
		case <-ch:
			drained = true
		default:
			if drained {
				ms, err := b.monitorService.Monitors()
				if err != nil {
					core.EmitError("monitor refresh", err)
				}
				b.cachedMonitors = ms
			}
			return
		}
	}
}
