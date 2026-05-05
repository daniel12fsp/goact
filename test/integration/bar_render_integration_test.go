//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"bar"
	baricons "bar/icons"
	"ui_toolkit_root/apps/apputil"
)

func TestBar_FrameworkRuntime_X11_StartsAndRenders(t *testing.T) {
	apputil.EnsureDisplayBackendsRegistered()

	cfg := integrationRuntimeConfig()
	b := bar.New(cfg, false, false)

	ctx, cancel := context.WithTimeout(context.Background(), 750*time.Millisecond)
	defer cancel()

	if err := b.Start(ctx); err != nil {
		t.Fatalf("bar.Start() failed: %v", err)
	}
	defer b.Stop()

	rt, err := apputil.NewFrameworkRuntime(b, baricons.NewImageProvider(), apputil.RuntimeConfig{BackendTarget: "x11"})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	if err := rt.Run(ctx); err != nil {
		t.Fatalf("framework runtime Run: %v", err)
	}
}

func TestBar_StartStop_CleanLifecycle(t *testing.T) {
	cfg := integrationRuntimeConfig()

	b := bar.New(cfg, false, false)

	ctx := context.Background()

	err := b.Start(ctx)
	if err != nil {
		t.Fatalf("Bar.Start() failed: %v", err)
	}

	err = b.Stop()
	if err != nil {
		t.Errorf("Bar.Stop() failed: %v", err)
	}
}
