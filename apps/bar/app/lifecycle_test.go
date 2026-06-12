package app_test

import (
	"context"
	"testing"

	barapp "toolkit/apps/bar/app"
	"toolkit/ui"
)

func TestVolumeImplementsMountedLifecycle(t *testing.T) {
	vol := barapp.NewVolume(&fakeVolumeService{level: 50}, barapp.DefaultVolumePollInterval)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var mounted ui.MountedComponent = vol
	if err := mounted.Mount(ctx); err != nil {
		t.Fatalf("Mount returned error: %v", err)
	}
	if err := mounted.Unmount(); err != nil {
		t.Fatalf("Unmount returned error: %v", err)
	}
}

func TestBar_ComponentsImplementMountedComponent(t *testing.T) {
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

	components := []ui.MountedComponent{
		bar.Workspace, bar.CPU, bar.RAM, bar.Disk, bar.Battery,
		bar.Volume, bar.Microphone, bar.DateTime, bar.TrayBar,
	}

	for _, c := range components {
		if c == nil {
			continue
		}
		ctx, cancel := context.WithCancel(context.Background())
		err := c.Mount(ctx)
		cancel()
		if err != nil {
			t.Errorf("component Mount returned error: %v", err)
		}
		_ = c.Unmount()
	}
}
