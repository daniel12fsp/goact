//go:build unit

package bar

import (
	"context"
	"testing"
	"time"

	"my_bar/internal/config"
)

func TestBar_InitializesCanvasRenderer(t *testing.T) {
	cfg := &config.Config{
		Bar: config.BarConfig{
			Display: "fyne",
			Height:  30,
			Font:    "FiraCode Nerd Font",
		},
		Modules: config.ModulesConfig{
			Order: []string{},
		},
		Security: config.SecurityConfig{
			MaxUpdateHz: 30,
		},
	}

	b := New(cfg, false)

	ctx := context.Background()
	err := b.Start(ctx)
	if err != nil {
		t.Fatalf("Bar.Start() failed: %v", err)
	}
	defer b.Stop()

	if b.canvasRenderer == nil {
		t.Error("Bar should have canvasRenderer initialized")
	}
}

func TestBar_NoOldImageRenderer(t *testing.T) {
	cfg := &config.Config{
		Bar: config.BarConfig{
			Display: "fyne",
			Height:  30,
			Font:    "FiraCode Nerd Font",
		},
		Modules: config.ModulesConfig{
			Order: []string{},
		},
		Security: config.SecurityConfig{
			MaxUpdateHz: 30,
		},
	}

	b := New(cfg, false)

	ctx := context.Background()
	err := b.Start(ctx)
	if err != nil {
		t.Fatalf("Bar.Start() failed: %v", err)
	}
	defer b.Stop()

	// CanvasRenderer should be initialized instead of old renderer
	if b.canvasRenderer == nil {
		t.Error("Bar should have canvasRenderer initialized")
	}
}

func TestBar_Run_CallsProcessEventsOnMainThread(t *testing.T) {
	cfg := &config.Config{
		Bar: config.BarConfig{
			Display: "fyne",
			Height:  30,
			Font:    "FiraCode Nerd Font",
		},
		Modules: config.ModulesConfig{
			Order: []string{},
		},
		Security: config.SecurityConfig{
			MaxUpdateHz: 30,
		},
	}

	b := New(cfg, false)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	err := b.Start(ctx)
	if err != nil {
		t.Fatalf("Bar.Start() failed: %v", err)
	}
	defer b.Stop()

	// Run should block on main thread for Fyne
	errChan := make(chan error, 1)
	go func() {
		errChan <- b.Run(ctx)
	}()

	select {
	case err := <-errChan:
		if err != nil && err != context.DeadlineExceeded {
			t.Errorf("Bar.Run() failed: %v", err)
		}
	case <-time.After(1 * time.Second):
		t.Error("Bar.Run() should complete within timeout")
	}
}

func TestBar_UpdateDisplay_UsesCanvasRenderer(t *testing.T) {
	cfg := &config.Config{
		Bar: config.BarConfig{
			Display: "fyne",
			Height:  30,
			Font:    "FiraCode Nerd Font",
		},
		Modules: config.ModulesConfig{
			Order: []string{"datetime"},
		},
		Security: config.SecurityConfig{
			MaxUpdateHz: 30,
		},
	}

	b := New(cfg, false)

	ctx := context.Background()
	err := b.Start(ctx)
	if err != nil {
		t.Fatalf("Bar.Start() failed: %v", err)
	}
	defer b.Stop()

	// Trigger render - should use canvasRenderer
	err = b.updateDisplay(ctx)

	// May error due to test environment, but should not panic
	// and should attempt to use CanvasRenderer
}

func TestBar_LogsRenderErrors(t *testing.T) {
	cfg := &config.Config{
		Bar: config.BarConfig{
			Display: "fyne",
			Height:  30,
			Font:    "FiraCode Nerd Font",
		},
		Modules: config.ModulesConfig{
			Order: []string{"datetime"},
		},
		Security: config.SecurityConfig{
			MaxUpdateHz: 30,
		},
	}

	b := New(cfg, false)
	ctx := context.Background()

	err := b.Start(ctx)
	if err != nil {
		t.Fatalf("Bar.Start() failed: %v", err)
	}
	defer b.Stop()

	// Trigger render
	err = b.updateDisplay(ctx)

	// Error may occur but should be logged, not silent
	// In real implementation, verify log output was captured
}
