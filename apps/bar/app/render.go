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
	workspace  *Workspace
	cpu        *CPU
	ram        *RAM
	disk       *Disk
	battery    *Battery
	volume     *Volume
	microphone *Microphone
	datetime   *DateTime
	traybar    *TrayBar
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
		workspace:  NewWorkspace(cfg.WMService, DefaultWorkspacePollInterval),
		cpu:        NewCPU(cfg.CPUService, DefaultCPUPollInterval),
		ram:        NewRAM(cfg.RAMService, DefaultRAMPollInterval),
		disk:       NewDisk(cfg.DiskService, mp, DefaultDiskPollInterval),
		battery:    NewBattery(cfg.BatteryService, DefaultBatteryPollInterval),
		volume:     NewVolume(cfg.VolumeService, DefaultVolumePollInterval),
		microphone: NewMicrophone(cfg.MicService, DefaultMicPollInterval),
		datetime:   NewDateTime(cfg.ClockService, DefaultClockTickInterval),
		traybar:    NewTrayBar(cfg.TrayService),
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
	b.cpu.text = text
	b.ram.text = text
	b.disk.text = text
	b.battery.text = text
	b.volume.text = text
	b.microphone.text = text
	b.datetime.text = text
	b.traybar.text = text
}

// DefaultSize returns "100%" x "36px".
func (b *Bar) DefaultSize() (string, string) { return "100%", "36px" }

// WindowPlacement returns PlaceBarBottomLeft to dock at screen bottom.
func (b *Bar) WindowPlacement() core.WindowPlacement { return core.PlaceBarBottomLeft }

// NodeIdentity returns the instance key for event routing.
func (b *Bar) NodeIdentity() string { return "bar" }

// HandleEvent dispatches click and scroll actions to registered UI handlers.
func (b *Bar) HandleEvent(evt core.Event) {
	if evt.Type != core.EventClick {
		return
	}
	// Scroll actions arrive as string action IDs directly.
	if action, ok := evt.Data.(string); ok {
		if fn := ui.LookupHandler(action); fn != nil {
			fn()
		}
		return
	}
	// Click actions arrive as ActionEventData with the action ID in the Action field.
	if actionData, ok := evt.Data.(core.ActionEventData); ok {
		if fn := ui.LookupHandler(string(actionData.Action)); fn != nil {
			fn()
		}
		return
	}
}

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
		b.workspace, b.cpu, b.ram, b.disk, b.battery,
		b.volume, b.microphone, b.datetime, b.traybar,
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
		b.traybar, b.datetime, b.microphone, b.volume, b.battery,
		b.disk, b.ram, b.cpu, b.workspace,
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
	metricsArgs := []any{ui.AlignItems(flex.AlignItemsCenter), ui.Gap(segmentGap)}
	for _, r := range []*ui.Node{
		b.cpu.Render(),
		b.ram.Render(),
		b.disk.Render(),
		b.battery.Render(),
		b.volume.Render(),
		b.microphone.Render(),
		b.datetime.Render(),
	} {
		if r != nil {
			metricsArgs = append(metricsArgs, r)
		}
	}
	metricsRow := ui.Row(metricsArgs...)

	// Right zone: metrics row followed by traybar.
	rightChildren := []any{ui.AlignItems(flex.AlignItemsCenter), ui.Gap(segmentGap)}
	if metricsRow != nil {
		rightChildren = append(rightChildren, metricsRow)
	}
	if tr := b.traybar.Render(); tr != nil {
		rightChildren = append(rightChildren, tr)
	}
	rightRow := ui.Row(rightChildren...)

	return ui.Row(
		ui.WithStyle(barStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifySpaceBetween),
		ui.Gap(0),
		b.workspace.Render(),
		rightRow,
	)
}

// Component accessors for testing.
func (b *Bar) Workspace() *Workspace   { return b.workspace }
func (b *Bar) CPU() *CPU               { return b.cpu }
func (b *Bar) RAM() *RAM               { return b.ram }
func (b *Bar) Disk() *Disk             { return b.disk }
func (b *Bar) Battery() *Battery       { return b.battery }
func (b *Bar) Volume() *Volume         { return b.volume }
func (b *Bar) Microphone() *Microphone { return b.microphone }
func (b *Bar) DateTime() *DateTime     { return b.datetime }
func (b *Bar) TrayBar() *TrayBar       { return b.traybar }
