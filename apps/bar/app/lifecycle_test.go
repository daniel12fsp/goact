package app_test

import (
	"context"
	"testing"

	barapp "toolkit/apps/bar/app"
)

func TestBar_ImplementsMountedLifecycle(t *testing.T) {
	var mounted interface {
		Mount(context.Context) error
		Unmount() error
	} = barapp.NewBar(&fakeCPUService{}, &fakeVolumeService{}, &fakeClockService{})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := mounted.Mount(ctx); err != nil {
		t.Fatalf("Mount returned error: %v", err)
	}
	if err := mounted.Unmount(); err != nil {
		t.Fatalf("Unmount returned error: %v", err)
	}
}
