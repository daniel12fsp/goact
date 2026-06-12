package app

import (
	"context"
	"errors"
	"sync"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/font"
	"toolkit/ui"
)

// Bar is the signal-driven status bar application.
//
// Layout: left zone (workspace) | center zone (metrics + traybar in fixed order).
// Components manage their own goroutines and signals.
// Render reads component Render trees and builds the flex layout.
type Bar struct {
	mu         sync.Mutex
	mounted    bool
	Workspace  *Workspace
	CPU        *CPU
	RAM        *RAM
	Disk       *Disk
	Battery    *Battery
	Volume     *Volume
	Microphone *Microphone
	DateTime   *DateTime
	TrayBar    *TrayBar
}

// BarConfig holds service implementations and optional overrides.
type BarConfig struct {
	WMService      WMService
	CPUService     CPUService
	RAMService     RAMService
	DiskService    DiskService
	BatteryService BatteryService
	VolumeService  VolumeService
	MicService     MicService
	ClockService   ClockService
	TrayService    TrayService

	DiskMountPoint string
}

// NewBar creates a Bar with the given service implementations.
func NewBar(cfg BarConfig) *Bar {
	mp := cfg.DiskMountPoint
	if mp == "" {
		mp = DefaultDiskMountPoint
	}
	bar := &Bar{
		Workspace:  NewWorkspace(cfg.WMService, DefaultWorkspacePollInterval),
		CPU:        NewCPU(cfg.CPUService, DefaultCPUPollInterval),
		RAM:        NewRAM(cfg.RAMService, DefaultRAMPollInterval),
		Disk:       NewDisk(cfg.DiskService, mp, DefaultDiskPollInterval),
		Battery:    NewBattery(cfg.BatteryService, DefaultBatteryPollInterval),
		Volume:     NewVolume(cfg.VolumeService, DefaultVolumePollInterval),
		Microphone: NewMicrophone(cfg.MicService, DefaultMicPollInterval),
		DateTime:   NewDateTime(cfg.ClockService, DefaultClockTickInterval),
		TrayBar:    NewTrayBar(cfg.TrayService),
	}
	bar.setTextMeasurer(defaultTextMeasurer)
	return bar
}

// SetFontProvider receives the framework-owned font provider so bar content
// measurement uses the same font metrics as rendering.
func (b *Bar) SetFontProvider(provider font.Provider) {
	b.setTextMeasurer(newBarTextMeasurer(provider))
}

func (b *Bar) setTextMeasurer(text textMeasurer) {
	b.CPU.text = text
	b.RAM.text = text
	b.Disk.text = text
	b.Battery.text = text
	b.Volume.text = text
	b.Microphone.text = text
	b.DateTime.text = text
	b.TrayBar.text = text
}

// DefaultSize returns "100%" x "36px".
func (b *Bar) DefaultSize() (string, string) { return "100%", "36px" }

// WindowPlacement returns PlaceBarBottomLeft to dock at screen bottom.
func (b *Bar) WindowPlacement() core.WindowPlacement { return core.PlaceBarBottomLeft }

// NodeIdentity returns the instance key for event routing.
func (b *Bar) NodeIdentity() string { return "bar" }

// Mount starts child component poll loops.
func (b *Bar) Mount(ctx context.Context) error {
	b.mu.Lock()
	if b.mounted {
		b.mu.Unlock()
		return nil
	}
	b.mounted = true
	b.mu.Unlock()

	children := []ui.MountedComponent{
		b.Workspace, b.CPU, b.RAM, b.Disk, b.Battery,
		b.Volume, b.Microphone, b.DateTime, b.TrayBar,
	}
	mounted := make([]ui.MountedComponent, 0, len(children))
	for _, child := range children {
		if child == nil {
			continue
		}
		if err := child.Mount(ctx); err != nil {
			var rollbackErr error
			for i := len(mounted) - 1; i >= 0; i-- {
				if childErr := mounted[i].Unmount(); childErr != nil {
					rollbackErr = errors.Join(rollbackErr, childErr)
				}
			}
			b.mu.Lock()
			b.mounted = false
			b.mu.Unlock()
			return errors.Join(err, rollbackErr)
		}
		mounted = append(mounted, child)
	}
	return nil
}

// Unmount stops child component poll loops.
func (b *Bar) Unmount() error {
	b.mu.Lock()
	if !b.mounted {
		b.mu.Unlock()
		return nil
	}
	b.mounted = false
	b.mu.Unlock()

	children := []ui.MountedComponent{
		b.TrayBar, b.DateTime, b.Microphone, b.Volume, b.Battery,
		b.Disk, b.RAM, b.CPU, b.Workspace,
	}
	var err error
	for _, child := range children {
		if child == nil {
			continue
		}
		if childErr := child.Unmount(); childErr != nil {
			err = childErr
		}
	}
	return err
}

// Close releases resources.
func (b *Bar) Close() error { return b.Unmount() }

// Render returns the current render tree.
// Layout: space-between Row with workspace on left, metrics + traybar on right.
func (b *Bar) Render(vp flex.Rect) *ui.Node {
	// Metrics zone: all metric segments packed together.
	metricsOpts := []ui.Option{ui.AlignItems(flex.AlignItemsCenter), ui.Gap(segmentGap)}
	var metricsChildren []ui.NodeChild
	for _, r := range []*ui.Node{
		b.CPU.Render(),
		b.RAM.Render(),
		b.Disk.Render(),
		b.Battery.Render(),
		b.Volume.Render(),
		b.Microphone.Render(),
		b.DateTime.Render(),
	} {
		if r != nil {
			metricsChildren = append(metricsChildren, r)
		}
	}
	metricsRow := ui.Row(metricsOpts, metricsChildren...)

	// Right zone: metrics row followed by traybar.
	rightOpts := []ui.Option{ui.AlignItems(flex.AlignItemsCenter), ui.Gap(segmentGap)}
	var rightChildren []ui.NodeChild
	if metricsRow != nil {
		rightChildren = append(rightChildren, metricsRow)
	}
	if tr := b.TrayBar.Render(); tr != nil {
		rightChildren = append(rightChildren, tr)
	}
	rightRow := ui.Row(rightOpts, rightChildren...)

	return ui.Row([]ui.Option{
		ui.WithStyle(barStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifySpaceBetween),
		ui.Gap(0),
	},
		b.Workspace.Render(),
		rightRow,
	)
}
