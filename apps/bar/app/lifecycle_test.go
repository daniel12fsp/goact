package app_test

import (
	"context"
	"testing"

	barapp "toolkit/apps/bar/app"
)

func TestBar_ImplementsMountedLifecycle(t *testing.T) {
	bar := barapp.NewBar(barapp.BarConfig{
		CPUService:     &fakeCPUService{},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{},
		MicService:     &fakeMicService{},
		ClockService:   &fakeClockService{},
		WMService:      &fakeWMService{},
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var mounted interface {
		Mount(context.Context) error
		Unmount() error
	} = bar

	if err := mounted.Mount(ctx); err != nil {
		t.Fatalf("Mount returned error: %v", err)
	}
	if err := mounted.Unmount(); err != nil {
		t.Fatalf("Unmount returned error: %v", err)
	}
}
