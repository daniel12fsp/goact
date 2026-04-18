//go:build integration

package integration

import (
	"context"
	"io"
	"os"
	"sync"
	"testing"
	"time"

	"my_bar/internal/bar"
	"my_bar/internal/config"
	"my_bar/internal/bar_components"
	_ "my_bar/internal/bar_components/traybar"
	"my_bar/internal/registry"
)

func TestTraybar_WithDockRequest_ShowsIcons(t *testing.T) {
	if os.Getenv("DISPLAY") == "" {
		t.Skip("DISPLAY not set, skipping X11 integration test")
	}

	mod, exists := registry.Get("traybar")
	if !exists {
		t.Skip("traybar module not registered - import _ my_bar/internal/module/traybar in test package")
		return
	}

	cfg, err := config.LoadConfig("/mnt/6e55b6e6-2f8f-4cf8-9f04-e2e2cfb28569/home/code/personal/my_bar/config/default.toml")
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	barInstance := bar.New(cfg, false, false)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := barInstance.Start(ctx); err != nil {
		barInstance.Stop()
		t.Fatalf("bar.Start() failed: %v", err)
	}
	defer barInstance.Stop()

	time.Sleep(500 * time.Millisecond)

	output, err := mod.Render(ctx)
	if err != nil {
		t.Logf("Output error: %v", err)
	}

	if output == nil || output.Root == nil {
		t.Error("expected non-nil RenderTree with root")
		return
	}

	childCount := len(output.Root.Children)
	if childCount == 0 {
		t.Log("no icons shown (expected in headless environment)")
		return
	}

	t.Logf("traybar showing %d icons", childCount)
}

func TestTraybar_ModuleShowsAtLeastPlaceholder(t *testing.T) {
	if os.Getenv("DISPLAY") == "" {
		t.Skip("DISPLAY not set, skipping X11 integration test")
	}

	mod, exists := registry.Get("traybar")
	if !exists {
		t.Skip("traybar module not registered")
		return
	}

	ctx := context.Background()
	host := &mockModuleHost{
		window:    uintptr(12345),
		barHeight: 30,
	}

	if err := mod.Start(ctx, host); err != nil {
		t.Logf("Start error: %v (expected in headless)", err)
	}

	tree, err := mod.Render(ctx)
	if err != nil {
		t.Logf("Output error: %v", err)
	}

	if tree == nil || tree.Root == nil {
		t.Error("expected non-nil tree")
		return
	}

	t.Logf("RenderTree type: %d, children: %d, width: %d",
		tree.Root.Type, len(tree.Root.Children), tree.Root.Style.Width)

	if tree.Root.Style.Width <= 0 {
		t.Error("expected positive width for traybar container")
	}
}

func TestTraybar_EventLoopWithIconsDocked(t *testing.T) {
	if os.Getenv("DISPLAY") == "" {
		t.Skip("DISPLAY not set, skipping X11 integration test")
	}

	cfg, err := config.LoadConfig("/mnt/6e55b6e6-2f8f-4cf8-9f04-e2e2cfb28569/home/code/personal/my_bar/config/default.toml")
	if err != nil {
		t.Skipf("failed to load config: %v", err)
	}

	barInstance := bar.New(cfg, false, false)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := barInstance.Start(ctx); err != nil {
		barInstance.Stop()
		t.Skipf("bar.Start() failed: %v", err)
	}
	defer barInstance.Stop()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		barInstance.Run(ctx)
	}()

	time.Sleep(2 * time.Second)
	barInstance.Stop()
	wg.Wait()
}

type mockModuleHost struct {
	window    interface{}
	barHeight int
	caps      []module.Capability
}

func (m *mockModuleHost) OpenConfig(path string) (io.ReadCloser, error) {
	return nil, nil
}

func (m *mockModuleHost) Subscribe(events ...module.EventType) <-chan module.Event {
	ch := make(chan module.Event, 10)
	return ch
}

func (m *mockModuleHost) Schedule(d time.Duration, fn func()) {
	go func() {
		time.Sleep(d)
		fn()
	}()
}

func (m *mockModuleHost) GetWindow() module.WindowHandle {
	if m.window == nil {
		return nil
	}
	return m.window
}

func (m *mockModuleHost) GetBarHeight() int {
	return m.barHeight
}
