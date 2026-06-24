package app_test

import (
	"context"
	"testing"

	barapp "toolkit/apps/bar/app"
	"toolkit/ui"
)

func TestAppImplementsMountedLifecycle(t *testing.T) {
	bar := newTestBar(t, barapp.Config{
		WMService: &fakeWMService{},
	})

	ctx, cancel := context.WithCancel(context.Background())

	var mounted ui.MountedComponent = bar
	if err := mounted.Mount(ctx); err != nil {
		t.Fatalf("Mount returned error: %v", err)
	}
	cancel()
	if err := mounted.Unmount(); err != nil {
		t.Fatalf("Unmount returned error: %v", err)
	}
}

func TestBar_AppIsMountedComponent(t *testing.T) {
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{},
		MicService:     &fakeMicService{},
		ClockService:   &fakeClockService{},
		WMService:      &fakeWMService{},
	})

	var mounted ui.MountedComponent = bar
	ctx, cancel := context.WithCancel(context.Background())
	err := mounted.Mount(ctx)
	cancel()
	if err != nil {
		t.Errorf("App Mount returned error: %v", err)
	}
	_ = mounted.Unmount()
}
