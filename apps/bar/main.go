package main

import (
	"fmt"
	"os"
	"time"

	app "toolkit/apps/bar/app"
	appservices "toolkit/apps/bar/app/services"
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

	framework.Main(app.New(app.Config{
		WMService:      services.NewSysWM(),
		CPUService:     services.NewSysCPU(),
		RAMService:     services.NewSysRAM(),
		DiskService:    services.NewSysDisk(),
		BatteryService: services.NewSysBattery(),
		VolumeService:  services.NewSysVolume(),
		MicService:     services.NewSysMic(),
		ClockService:   &sysClockService{clock: sysClock{}, layout: "Mon 01(Jan)/02 03:04:05 PM"},
		TrayService:    trayBarSvc,
		TrayHost:       traySvc,
		MonitorService: monitorSvc,
	}))
}
