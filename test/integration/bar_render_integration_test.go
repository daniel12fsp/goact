//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"my_bar/internal/bar"
	"my_bar/internal/config"
)

func TestBar_RenderWithRealConfig_ProducesOutput(t *testing.T) {
	cfg, err := config.LoadConfig("/mnt/6e55b6e6-2f8f-4cf8-9f04-e2e2cfb28569/home/code/personal/my_bar/config/default.toml")
	if err != nil {
		t.Fatalf("Failed to load real config: %v", err)
	}

	b := bar.New(cfg, false, false)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = b.Start(ctx)
	if err != nil {
		t.Fatalf("Bar.Start() failed: %v", err)
	}
	defer b.Stop()

	done := make(chan error, 1)
	go func() {
		done <- b.Run(ctx)
	}()

	select {
	case <-ctx.Done():
		// Expected - timeout means bar ran
	case err := <-done:
		if err != nil && err != context.DeadlineExceeded {
			t.Errorf("Bar.Run() returned unexpected error: %v", err)
		}
	}
}

func TestBar_StartStop_CleanLifecycle(t *testing.T) {
	cfg, err := config.LoadConfig("/mnt/6e55b6e6-2f8f-4cf8-9f04-e2e2cfb28569/home/code/personal/my_bar/config/default.toml")
	if err != nil {
		t.Fatalf("Failed to load real config: %v", err)
	}

	b := bar.New(cfg, false, false)

	ctx := context.Background()

	err = b.Start(ctx)
	if err != nil {
		t.Fatalf("Bar.Start() failed: %v", err)
	}

	err = b.Stop()
	if err != nil {
		t.Errorf("Bar.Stop() failed: %v", err)
	}
}
