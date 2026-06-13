package main

import (
	"fmt"
	"os"
	"time"

	barapp "toolkit/apps/bar/app"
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

type sysClock struct{}

func (sysClock) Now() time.Time                  { return time.Now() }
func (sysClock) Since(t time.Time) time.Duration { return time.Since(t) }

type sysClockService struct {
	clock  sysClock
	layout string
}

func (s *sysClockService) Now() string { return s.clock.Now().Format(s.layout) }

func main() {
	cpuSvc := services.NewSysCPU()
	volSvc := services.NewSysVolume()
	ramSvc := services.NewSysRAM()
	diskSvc := services.NewSysDisk()
	battSvc := services.NewSysBattery()
	micSvc := services.NewSysMic()
	wmSvc := services.NewSysWM()
	clkSvc := &sysClockService{clock: sysClock{}, layout: "2006-01-02 15:04:05"}

	diagnostics := hasFlag("--diagnostics")
	traySvc := newTrayService()
	if ds, ok := traySvc.(interface{ SetDiagnostics(bool) }); ok {
		ds.SetDiagnostics(diagnostics)
	}

	var trayBarSvc appservices.TrayService
	if ts, ok := traySvc.(appservices.TrayService); ok {
		trayBarSvc = ts
	}

	bar := barapp.NewBar(barapp.BarConfig{
		WMService:      wmSvc,
		CPUService:     cpuSvc,
		RAMService:     ramSvc,
		DiskService:    diskSvc,
		BatteryService: battSvc,
		VolumeService:  volSvc,
		MicService:     micSvc,
		ClockService:   clkSvc,
		TrayService:    trayBarSvc,
		TrayHost:       traySvc,
	})

	if err := framework.Launch(bar, framework.LaunchOpts{
		Diagnostics: diagnostics,
		AssetDir:    "apps/bar/assets/icons",
	}); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func hasFlag(name string) bool {
	for _, a := range os.Args[1:] {
		if a == name {
			return true
		}
	}
	return false
}
