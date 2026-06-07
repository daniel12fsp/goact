package main

import (
	"fmt"
	"os"
	"time"

	barapp "toolkit/apps/bar/app"
	"toolkit/framework"
	toolkitimage "toolkit/image"
)

type sysClock struct{}

func (sysClock) Now() time.Time                  { return time.Now() }
func (sysClock) Since(t time.Time) time.Duration { return time.Since(t) }

type sysClockService struct {
	clock  sysClock
	layout string
}

func (s *sysClockService) Now() string { return s.clock.Now().Format(s.layout) }

func main() {
	cpuSvc := newSysCPUService()
	volSvc := newSysVolumeService()
	ramSvc := newSysRAMService()
	diskSvc := newSysDiskService()
	battSvc := newSysBatteryService()
	micSvc := newSysMicService()
	wmSvc := newSysWMService()
	clkSvc := &sysClockService{clock: sysClock{}, layout: "2006-01-02 15:04:05"}

	imgProvider := toolkitimage.NewSVGAdapter()
	toolkitimage.SetDefaultProvider(imgProvider)
	bar := barapp.NewBar(barapp.BarConfig{
		WMService:      wmSvc,
		CPUService:     cpuSvc,
		RAMService:     ramSvc,
		DiskService:    diskSvc,
		BatteryService: battSvc,
		VolumeService:  volSvc,
		MicService:     micSvc,
		ClockService:   clkSvc,
	})

	if err := framework.Launch(bar, framework.LaunchOpts{
		Diagnostics: hasFlag("--diagnostics"),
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
