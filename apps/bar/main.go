package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof" // #nosec G108 -- pprof is behind BAR_PPROF_ADDR env var gate, only for local debugging
	"os"
	"path/filepath"
	"time"

	app "toolkit/apps/bar/app"
	appservices "toolkit/apps/bar/app/services"
	"toolkit/apps/bar/calendar"
	"toolkit/apps/bar/config"
	"toolkit/apps/bar/services"
	"toolkit/framework"
)

// newTrayService returns a platform-specific tray host or nil.
func newTrayService() interface {
	Start(windowID uintptr) error
	Stop() error
} {
	return newX11TrayService()
}

// newMonitorSvc returns a platform-specific monitor service.
func newMonitorSvc() appservices.MonitorService {
	return newMonitorService()
}

type sysClock struct{}

func (sysClock) Now() time.Time                  { return time.Now() }
func (sysClock) Since(t time.Time) time.Duration { return time.Since(t) }

type sysClockService struct {
	clock  sysClock
	layout string
}

func (s *sysClockService) Now() string { return s.clock.Now().Format(s.layout) }

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: bar")
		os.Exit(2)
	}

	// Start pprof HTTP server when BAR_PPROF_ADDR is set.
	if addr := os.Getenv("BAR_PPROF_ADDR"); addr != "" {
		go func() {
			log.Println("bar: pprof enabled")
			srv := &http.Server{
				Addr:        addr,
				ReadTimeout: 5 * time.Second,
			}
			if err := srv.ListenAndServe(); err != nil {
				log.Printf("bar: pprof server: %v", err)
			}
		}()
	}

	traySvc := newTrayService()

	var trayBarSvc appservices.TrayService
	if ts, ok := traySvc.(appservices.TrayService); ok {
		trayBarSvc = ts
	}

	monitorSvc := newMonitorSvc()
	if ms, err := monitorSvc.Monitors(); err == nil {
		for _, m := range ms {
			fmt.Fprintf(os.Stderr, "monitor: id=%q primary=%v size=%dx%d pos=%d,%d\n", m.ID, m.Primary, m.W, m.H, m.X, m.Y)
		}
	}

	calendarSvc := newCalendarService()

	framework.Main(app.New(app.Config{
		WMService:           services.NewSysWM(),
		CPUService:          services.NewSysCPU(),
		RAMService:          services.NewSysRAM(),
		DiskService:         services.NewSysDisk(),
		BatteryService:      services.NewSysBattery(),
		NotificationService: services.NewSysNotification(),
		VolumeService:       services.NewSysVolume(),
		MicService:          services.NewSysMic(),
		ClockService:        &sysClockService{clock: sysClock{}, layout: "Mon 01(Jan)/02 03:04:05 PM"},
		TrayService:         trayBarSvc,
		TrayHost:            traySvc,
		MonitorService:      monitorSvc,
		CalendarService:     calendarSvc,
		Notifier:            services.NewDBusNotifier(),
	}))
}

// newCalendarService loads the calendar config and builds the sync service.
// On any setup error it logs to stderr and returns nil so the bar keeps running
// without the calendar segment.
func newCalendarService() appservices.CalendarService {
	configPath, err := calendarConfigPath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "bar: calendar config path: %v\n", err)
		return nil
	}
	loaded, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bar: calendar config: %v\n", err)
		return nil
	}
	cacheDir := os.Getenv("BAR_CALENDAR_CACHE")
	if cacheDir == "" {
		base, derr := os.UserCacheDir()
		if derr != nil || base == "" {
			fmt.Fprintf(os.Stderr, "bar: calendar cache dir unavailable: %v\n", derr)
			return nil
		}
		cacheDir = filepath.Join(base, "toolkit", "bar", "calendars")
	}
	storage, err := calendar.NewFileStorage(cacheDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bar: calendar storage: %v\n", err)
		return nil
	}
	fullPath, err := calendarFullExportPath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "bar: calendar full export path: %v\n", err)
		return nil
	}
	return services.NewCalendar(loaded.Sources, storage, time.Now, fullPath, loaded.Location)
}

func calendarConfigPath() (string, error) {
	if path := os.Getenv("BAR_CALENDARS_CONFIG"); path != "" {
		return path, nil
	}
	base, err := calendarUserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir for calendar config: %w", err)
	}
	return filepath.Join(base, "bar", "calendars.json"), nil
}

func calendarFullExportPath() (string, error) {
	base, err := calendarUserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir for full calendar export: %w", err)
	}
	return filepath.Join(base, "bar", "full_calendars.json"), nil
}

func calendarUserConfigDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	if base == "" {
		return "", errors.New("empty path")
	}
	return base, nil
}
