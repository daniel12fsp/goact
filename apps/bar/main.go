package main

import (
	"fmt"
	"os"
	"time"

	barapp "toolkit/apps/bar/app"
	"toolkit/core"
	"toolkit/framework"
	toolkitimage "toolkit/image"
)

type sysClock struct{}

func (sysClock) Now() time.Time                  { return time.Now() }
func (sysClock) Since(t time.Time) time.Duration { return time.Since(t) }

type sysCPUService struct{}

func (sysCPUService) CPU() (float64, error) { return 0, nil }

type sysVolumeService struct{}

func (sysVolumeService) Volume() (float64, bool, error) { return 0, false, nil }

type sysClockService struct {
	clock  core.Clock
	layout string
}

func (s *sysClockService) Now() string { return s.clock.Now().Format(s.layout) }

func main() {
	clk := &sysClock{}
	cpuSvc := &sysCPUService{}
	volSvc := &sysVolumeService{}
	clkSvc := &sysClockService{clock: clk, layout: time.Kitchen}

	bar := barapp.NewBar(cpuSvc, volSvc, clkSvc)

	if err := framework.Launch(bar, framework.LaunchOpts{
		Diagnostics:    hasFlag("--diagnostics"),
		ImageProviders: barImageProviders(),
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

func barImageProviders() map[string]core.PixelImageProvider {
	paths := []string{barapp.IconCPUSource, barapp.IconVolumeMutedSource, barapp.IconVolumeLowSource, barapp.IconVolumeMediumSource, barapp.IconVolumeHighSource}
	provider := toolkitimage.NewSVGProvider()
	out := make(map[string]core.PixelImageProvider, len(paths))
	for _, src := range paths {
		path := "apps/bar/" + src
		if err := provider.Warm(path); err != nil {
			continue
		}
		h, err := provider.Load(path)
		if err != nil {
			continue
		}
		px, err := provider.Get(h)
		if err == nil {
			out[src] = px
		}
	}
	return out
}
