package app

import (
	"context"
	"io"
	"os"
	"sync"
	"time"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"

	"toolkit/apps/bar/app/services"
	"toolkit/apps/bar/calendar"
)

// App is the signal-driven status bar application.
//
// Layout: left zone (workspace) | center zone (metrics + traybar in fixed order).
// RunPollers starts shared poll goroutines grouped by interval.
// Render reads component Render trees and builds the flex layout.
//
// App implements core.MultiSurfaceApp: one bar window per connected monitor.
// The TrayBar only renders on the primary monitor.
type App struct {
	Workspace     *Workspace
	CPU           *CPU
	RAM           *RAM
	Disk          *Disk
	Battery       *Battery
	Notifications *Notifications
	Volume        *Volume
	Microphone    *Microphone
	DateTime      *DateTime
	TrayBar       *TrayBar

	// Service handles used by RunPollers.
	wmSvc           services.WMService
	cpuSvc          services.CPUService
	ramSvc          services.RAMService
	diskSvc         services.DiskService
	batterySvc      services.BatteryService
	notificationSvc services.NotificationService
	volumeSvc       services.VolumeService
	micSvc          services.MicService
	clockSvc        services.ClockService
	traySvc         services.TrayService
	calendarSvc     services.CalendarService
	notifier        services.Notifier

	trayHost       TrayHost
	monitorService services.MonitorService
	cachedMonitors []services.MonitorInfo

	// firedReminders dedups reminder notifications per occurrence identity.
	firedReminders map[string]struct{}
	diskMountPoint string

	appCtx context.Context

	calendarSyncMu      sync.Mutex
	calendarSyncCancel  context.CancelFunc
	calendarSyncDone    chan struct{}
	calendarForceSyncCh chan struct{}
	calendarSyncLogPath string

	// datepicker is the in-process calendar popup surface.
	datepicker     *datepickerPopup
	datepickerOpen bool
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
	WMService           services.WMService
	CPUService          services.CPUService
	RAMService          services.RAMService
	DiskService         services.DiskService
	BatteryService      services.BatteryService
	NotificationService services.NotificationService
	VolumeService       services.VolumeService
	MicService          services.MicService
	ClockService        services.ClockService
	TrayService         services.TrayService
	MonitorService      services.MonitorService

	// CalendarService enables iCal/ICS sync and the status dot. Optional.
	CalendarService services.CalendarService
	// Notifier pushes event-reminder notifications (e.g. D-Bus). Optional.
	Notifier services.Notifier

	// CalendarSyncLogPath receives append-only calendar sync audit logs.
	// Empty uses /tmp/calendar_sync.log.
	CalendarSyncLogPath string

	// TrayHost manages the system tray lifecycle (Start/Stop).
	// When nil, no tray host is available.
	TrayHost interface {
		Start(windowID uintptr) error
		Stop() error
	}

	DiskMountPoint string
}

// DefaultDiskMountPoint is the default mount point to monitor.
const DefaultDiskMountPoint = "/"

// DefaultConfig returns an empty bar app configuration. Command packages should
// inject real platform services explicitly.
func DefaultConfig() Config { return Config{} }

// New creates a bar app with the given service implementations.
func New(cfg Config) (*App, error) {
	mp := cfg.DiskMountPoint
	if mp == "" {
		mp = DefaultDiskMountPoint
	}
	calendarLogPath := cfg.CalendarSyncLogPath
	if calendarLogPath == "" {
		calendarLogPath = defaultCalendarSyncLogPath
	}
	app := &App{
		Workspace:           NewWorkspace(cfg.WMService),
		CPU:                 NewCPU(),
		RAM:                 NewRAM(),
		Disk:                NewDisk(),
		Battery:             NewBattery(),
		Notifications:       NewNotifications(cfg.NotificationService),
		Volume:              NewVolume(cfg.VolumeService),
		Microphone:          NewMicrophone(cfg.MicService),
		DateTime:            NewDateTime(),
		TrayBar:             NewTrayBar(cfg.TrayService),
		wmSvc:               cfg.WMService,
		cpuSvc:              cfg.CPUService,
		ramSvc:              cfg.RAMService,
		diskSvc:             cfg.DiskService,
		batterySvc:          cfg.BatteryService,
		notificationSvc:     cfg.NotificationService,
		volumeSvc:           cfg.VolumeService,
		micSvc:              cfg.MicService,
		clockSvc:            cfg.ClockService,
		traySvc:             cfg.TrayService,
		calendarSvc:         cfg.CalendarService,
		notifier:            cfg.Notifier,
		trayHost:            cfg.TrayHost,
		monitorService:      cfg.MonitorService,
		diskMountPoint:      mp,
		calendarSyncLogPath: calendarLogPath,
		datepicker:          newDatepickerPopup(time.Time{}, nil),
	}

	// Wire DateTime open callback after app is fully constructed.
	app.DateTime.onOpen = func(monitorID string) { app.openDatePicker(monitorID) }

	// Wire calendar sync into the datetime segment + popup when a service is present.
	if app.calendarSvc != nil {
		app.DateTime.EnableCalendarStatus(app.calendarSvc.Status())
		app.datepicker.occurrences = func() []calendar.Occurrence { return app.calendarSvc.Occurrences() }
		app.datepicker.lastSync = func() time.Time { return app.calendarSvc.LastSync() }
		app.datepicker.forceSync = func() { app.forceSyncCalendar() }
		app.datepicker.setLocation(app.calendarSvc.Location())
		app.firedReminders = make(map[string]struct{})
	}

	// Seed initial values.
	app.seed()

	// Seed cached monitors from service.
	if app.monitorService != nil {
		ms, err := app.monitorService.Monitors()
		if err != nil {
			core.EmitError("monitor seed", err)
		}
		app.cachedMonitors = ms
	}
	// Wire the popup close handler after construction so it can clear the
	// surface and stop the appear tween.
	app.datepicker.onClose = func() { app.closeDatePicker() }

	return app, nil
}

// seed performs initial service fetches for components that need them.
func (b *App) seed() {
	// CPU: two initial fetches to seed the delta so Render shows a real value.
	if b.cpuSvc != nil {
		usage, err := b.cpuSvc.CPU()
		b.CPU.Update(usage, err != nil)
		if err == nil {
			usage2, err2 := b.cpuSvc.CPU()
			b.CPU.Update(usage2, err2 != nil)
		}
	}

	// RAM: initial fetch.
	if b.ramSvc != nil {
		used, total, pct, err := b.ramSvc.RAM()
		if err == nil {
			b.RAM.UsedGB.Set(used)
			b.RAM.TotalGB.Set(total)
			b.RAM.Percentage.Set(pct)
			b.RAM.HasMetrics.Set(true)
		}
		b.RAM.Err.Set(err != nil)
	}

	// Disk: initial fetch.
	if b.diskSvc != nil {
		used, total, pct, err := b.diskSvc.Disk(b.diskMountPoint)
		if err == nil {
			b.Disk.UsedGB.Set(used)
			b.Disk.TotalGB.Set(total)
			b.Disk.Percentage.Set(pct)
			b.Disk.HasMetrics.Set(true)
		}
		b.Disk.Err.Set(err != nil)
	}

	// Battery: initial fetch.
	if b.batterySvc != nil {
		capacity, status, err := b.batterySvc.Battery()
		if err == nil {
			b.Battery.Capacity.Set(capacity)
			b.Battery.Status.Set(status)
			b.Battery.HasInfo.Set(status != "")
		}
		b.Battery.Err.Set(err != nil)
	}

	// Notifications: initial fetch.
	if b.notificationSvc != nil {
		total, critical, err := b.notificationSvc.Count()
		b.Notifications.Update(total, critical, err != nil)
	}

	// Volume: initial fetch.
	if b.volumeSvc != nil {
		level, muted, err := b.volumeSvc.Volume()
		if err == nil {
			b.Volume.Level.Set(level)
			b.Volume.Muted.Set(muted)
		}
		b.Volume.Err.Set(err != nil)
	}

	// Mic: initial fetch.
	if b.micSvc != nil {
		level, muted, err := b.micSvc.Mic()
		if err == nil {
			b.Microphone.Level.Set(level)
			b.Microphone.Muted.Set(muted)
		}
		b.Microphone.Err.Set(err != nil)
	}

	// DateTime: initial fetch.
	if b.clockSvc != nil {
		b.DateTime.Time.Set(b.clockSvc.Now())
	}
}

// Mount starts all poll goroutines. Called by the framework on launch.
func (b *App) Mount(ctx context.Context) error {
	b.appCtx = ctx
	b.runPollers(ctx)
	return nil
}

// Unmount stops app-owned background jobs. Framework cancellation also stops
// poll goroutines, but Close may run before that cancellation in launch paths.
func (b *App) Unmount() error {
	b.stopCalendarSyncWorker()
	return nil
}

// runPollers starts grouped poll goroutines.
func (b *App) runPollers(ctx context.Context) {
	// ── 1s: workspace + clock + calendar reminders ──
	go pollEvery(ctx, 1*time.Second, func() {
		b.pollWorkspace()
		if b.clockSvc != nil {
			b.DateTime.Time.Set(b.clockSvc.Now())
		}
		if b.calendarSvc != nil {
			b.checkReminders(time.Now())
		}
	})

	// ── calendar: one serial background worker; initial sync, then every 5 minutes ──
	if b.calendarSvc != nil {
		b.startCalendarSyncWorker(ctx)
		go b.runCalendarAnimation(ctx)
	}

	// ── 2s: volume + mic + tray ──
	go pollEvery(ctx, 2*time.Second, func() {
		if b.volumeSvc != nil {
			level, muted, err := b.volumeSvc.Volume()
			signal.Batch(func() {
				b.Volume.Level.Set(level)
				b.Volume.Muted.Set(muted)
				b.Volume.Err.Set(err != nil)
			})
		}
		if b.micSvc != nil {
			level, muted, err := b.micSvc.Mic()
			signal.Batch(func() {
				b.Microphone.Level.Set(level)
				b.Microphone.Muted.Set(muted)
				b.Microphone.Err.Set(err != nil)
			})
		}
		if b.traySvc != nil {
			signal.Batch(func() {
				b.TrayBar.State.Set(b.traySvc.State())
				b.TrayBar.Count.Set(b.traySvc.Count())
			})
		}
		if b.notificationSvc != nil {
			total, critical, err := b.notificationSvc.Count()
			b.Notifications.Update(total, critical, err != nil)
		}
	})

	// ── 30s: cpu + ram + disk + battery ──
	go pollEvery(ctx, 30*time.Second, func() {
		if b.cpuSvc != nil {
			usage, err := b.cpuSvc.CPU()
			b.CPU.Update(usage, err != nil)
		}
		if b.ramSvc != nil {
			used, total, pct, err := b.ramSvc.RAM()
			signal.Batch(func() {
				if err == nil {
					b.RAM.UsedGB.Set(used)
					b.RAM.TotalGB.Set(total)
					b.RAM.Percentage.Set(pct)
					b.RAM.HasMetrics.Set(true)
				}
				b.RAM.Err.Set(err != nil)
			})
		}
		if b.diskSvc != nil {
			used, total, pct, err := b.diskSvc.Disk(b.diskMountPoint)
			signal.Batch(func() {
				if err == nil {
					b.Disk.UsedGB.Set(used)
					b.Disk.TotalGB.Set(total)
					b.Disk.Percentage.Set(pct)
					b.Disk.HasMetrics.Set(true)
				}
				b.Disk.Err.Set(err != nil)
			})
		}
		if b.batterySvc != nil {
			capacity, status, err := b.batterySvc.Battery()
			signal.Batch(func() {
				if err == nil {
					b.Battery.Capacity.Set(capacity)
					b.Battery.Status.Set(status)
					b.Battery.HasInfo.Set(status != "")
				}
				b.Battery.Err.Set(err != nil)
			})
		}
	})
}

// calendarSyncInterval is the background calendar refresh cadence.
const calendarSyncInterval = 5 * time.Minute

// calendarAnimInterval drives the imminent-event marquee/blink at ~60fps.
const calendarAnimInterval = 16 * time.Millisecond

// syncCalendars runs one sync pass and reflects the outcome into the datetime
// segment's status dot. Safe to call from a goroutine.
func (b *App) syncCalendars() calendar.SyncOutcome {
	if b.calendarSvc == nil {
		return calendar.SyncOutcome{}
	}
	out := b.calendarSvc.Sync()
	if out.Err != nil {
		core.EmitError("calendar sync", out.Err)
	}
	if b.DateTime.Status != nil {
		b.DateTime.Status.Set(b.calendarSvc.Status())
	}
	b.checkReminders(time.Now())
	return out
}

// forceSyncCalendar requests an out-of-band sync (popup button). The calendar
// worker serializes forced and periodic syncs so CalendarService.Sync has one
// caller at a time.
func (b *App) forceSyncCalendar() {
	b.calendarSyncMu.Lock()
	ch := b.calendarForceSyncCh
	b.calendarSyncMu.Unlock()
	if ch == nil {
		return
	}
	select {
	case ch <- struct{}{}:
	default:
	}
}

// checkReminders evaluates upcoming events against the clock: it sets the
// imminent list (for blink/marquee) and fires one notification per newly-due
// occurrence. Pure reminder timing lives in the calendar package; this only
// owns notification dedup.
func (b *App) checkReminders(now time.Time) {
	if b.calendarSvc == nil {
		return
	}
	occs := b.calendarSvc.Occurrences()
	due := calendar.DueReminders(occs, now, b.calendarSvc.LeadFor)

	imminent := make([]calendar.Occurrence, 0, len(due))
	for _, d := range due {
		imminent = append(imminent, d.Occurrence)
	}
	b.DateTime.SetImminent(imminent)

	if b.firedReminders == nil {
		b.firedReminders = make(map[string]struct{})
	}
	for _, d := range due {
		key := d.Occurrence.Event.UID + "|" + d.Occurrence.Start.UTC().Format(time.RFC3339)
		if _, ok := b.firedReminders[key]; ok {
			continue
		}
		b.firedReminders[key] = struct{}{}
		b.fireReminder(d)
	}
}

func (b *App) fireReminder(d calendar.DueReminder) {
	if b.notifier == nil {
		return
	}
	body := d.Occurrence.Event.Start.Format("15:04")
	if loc := d.Occurrence.Event.Location; loc != "" {
		body += " · " + loc
	}
	if err := b.notifier.Notify(d.Occurrence.Event.Summary, body); err != nil {
		core.EmitError("calendar reminder notify", err)
	}
}

// runCalendarAnimation advances the datetime animation counter at ~60fps, but
// only while an event is imminent, so the idle bar pays no re-render cost.
func (b *App) runCalendarAnimation(ctx context.Context) {
	ticker := time.NewTicker(calendarAnimInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if b.DateTime.HasImminent() {
				b.DateTime.Tick()
			}
		}
	}
}

func (b *App) pollWorkspace() {
	if b.wmSvc == nil {
		return
	}
	ws, err := b.wmSvc.GetWorkspaces()
	if err != nil {
		signal.Batch(func() {
			b.Workspace.Err.Set(true)
			b.Workspace.ErrTransient.Set(isTransientWMError(err))
		})
		return
	}
	signal.Batch(func() {
		b.Workspace.Err.Set(false)
		b.Workspace.ErrTransient.Set(false)
		if sameWorkspaceInfos(b.Workspace.workspaces, ws) {
			return
		}
		b.Workspace.workspaces = ws
		b.Workspace.Dirty.Set(b.Workspace.Dirty.Get() + 1)
	})
}

func sameWorkspaceInfos(a, b []services.WorkspaceInfo) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// pollEvery runs fn on each tick of a time.Ticker with the given interval.
// Returns when ctx is cancelled.
func pollEvery(ctx context.Context, interval time.Duration, fn func()) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fn()
		}
	}
}

// DefaultSize returns "100%" x "36px".
func (b *App) DefaultSize() (string, string) { return "100%", "36px" }

// AssetDir returns the bar icon directory.
func (b *App) AssetDir() string { return "apps/bar/assets/icons" }

// WindowPlacement returns PlaceBarBottomLeft to dock at screen bottom.
func (b *App) WindowPlacement() core.WindowPlacement { return core.PlaceBarBottomLeft }

// NodeIdentity returns the instance key for event routing.
func (b *App) NodeIdentity() string { return "bar" }

// Close releases resources including calendar background sync and the tray host.
func (b *App) Close() error {
	b.stopCalendarSyncWorker()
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

// SurfaceIDs returns the IDs of connected monitors, plus the datepicker
// popup id while it is open.
func (b *App) SurfaceIDs() []string {
	if b.monitorService == nil {
		ids := []string{"default"}
		if b.datepickerOpen {
			ids = append(ids, datepickerSurfaceID)
		}
		return ids
	}
	// Refresh cached monitors from onChange channel.
	b.drainMonitorChanges()

	ids := make([]string, 0, len(b.cachedMonitors)+1)
	for _, m := range b.cachedMonitors {
		ids = append(ids, m.ID)
	}
	if b.datepickerOpen {
		ids = append(ids, datepickerSurfaceID)
	}
	return ids
}

// RenderSurface returns the bar render tree for a single monitor, or the
// datepicker popup tree for the datepicker surface.
func (b *App) RenderSurface(id string, vp flex.Rect) *ui.Node {
	if id == datepickerSurfaceID {
		return b.datepicker.Render(vp)
	}
	m := b.monitorByID(id)
	primary := m != nil && m.Primary
	return b.renderBar(id, primary)
}

// SurfacePlacement returns PlaceBarBottomLeft for bar surfaces and
// PlaceFloatingBottomRight for the datepicker popup.
func (b *App) SurfacePlacement(id string) core.WindowPlacement {
	if id == datepickerSurfaceID {
		return core.PlaceFloatingBottomRight
	}
	return core.PlaceBarBottomLeft
}

// SurfaceSize returns "100%" x "36px" for bar surfaces and the popup
// dimensions for the datepicker surface. The popup height includes slide slack
// so the appear animation never clips the rounded shell.
func (b *App) SurfaceSize(id string) (string, string) {
	if id == datepickerSurfaceID {
		return "728px", "548px"
	}
	return "100%", "36px"
}

// SurfaceGeometry returns the monitor's position and dimensions, or the
// popup's anchored monitor geometry for the datepicker surface.
func (b *App) SurfaceGeometry(id string) (x, y, w, h int) {
	if id == datepickerSurfaceID {
		return b.datepicker.monitorX, b.datepicker.monitorY, b.datepicker.monitorW, b.datepicker.monitorH
	}
	m := b.monitorByID(id)
	if m == nil {
		return 0, 0, 1920, 1080
	}
	return m.X, m.Y, m.W, m.H
}

// SurfaceCloseOnOutsideClick enables outside-click close for the datepicker
// popup surface only. Bar surfaces must stay open.
func (b *App) SurfaceCloseOnOutsideClick(id string) bool {
	return id == datepickerSurfaceID
}

// ── internal ──

// renderBar builds the bar node tree for a specific monitor.
// monitorID is the RandR output name (empty for single-window fallback).
// isPrimary controls whether the TrayBar is rendered.
func (b *App) renderBar(monitorID string, isPrimary bool) *ui.Node {
	// Set workspace monitor filter.
	b.Workspace.SetMonitorFilter(monitorID)
	b.DateTime.SetMonitorFilter(monitorID)

	// Build right zone: metrics row + traybar (primary only).
	metricsChildren := []ui.NodeChild{
		ui.Child(b.CPU),
	}
	if notifications := b.Notifications.Render(nil); notifications != nil {
		metricsChildren = append(metricsChildren, notifications)
	}
	metricsChildren = append(metricsChildren,
		ui.Child(b.RAM),
		ui.Child(b.Disk),
		ui.Child(b.Battery),
		ui.Child(b.Volume),
		ui.Child(b.Microphone),
		ui.Child(b.DateTime),
	)

	rightChildren := []ui.NodeChild{
		ui.Row([]ui.Option{
			ui.AlignItems(flex.AlignItemsCenter),
			ui.Gap(segmentGap),
		}, metricsChildren...),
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

// openDatePicker toggles the in-process calendar popup anchored to the given
// monitor.
func (b *App) openDatePicker(monitorID string) {
	if b.datepickerOpen {
		b.closeDatePicker()
		return
	}
	if b.datepicker == nil {
		return
	}
	x, y, w, h := 0, 0, 0, 0
	if m := b.monitorByID(monitorID); m != nil {
		x, y, w, h = m.X, m.Y, m.W, m.H
	}
	b.datepicker.SetMonitor(x, y, w, h)
	b.datepickerOpen = true
	ctx := b.appCtx
	if ctx == nil {
		ctx = context.Background()
	}
	b.datepicker.Open(ctx)
}

// closeDatePicker hides the popup surface and stops the appear tween.
func (b *App) closeDatePicker() {
	if b.datepicker != nil {
		b.datepicker.Stop()
	}
	b.datepickerOpen = false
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
