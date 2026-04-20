package traybar

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jezek/xgb/xproto"
	"my_bar/internal/ui_toolkit/target/display/tray"
)

func TestConcurrentOutputCalls(t *testing.T) {
	mod := New().(*TraybarModule)
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]*tray.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: tray.IconStateEmbedded},
		{Window: xproto.Window(2), Name: "App2", State: tray.IconStateEmbedded},
		{Window: xproto.Window(3), Name: "App3", State: tray.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	var wg sync.WaitGroup
	var errorCount int64
	var successCount int64

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				tree, err := mod.Render(context.Background())
				if err != nil {
					atomic.AddInt64(&errorCount, 1)
				} else if tree == nil {
					t.Error("Unexpected nil tree")
					atomic.AddInt64(&errorCount, 1)
				} else {
					atomic.AddInt64(&successCount, 1)
				}
			}
		}()
	}

	wg.Wait()

	if errorCount > 0 {
		t.Errorf("Got %d errors during concurrent Output calls", errorCount)
	}

	if successCount != 500 {
		t.Errorf("Expected 500 successful calls, got %d", successCount)
	}
}

func TestConcurrentSetIconSizeWithOutput(t *testing.T) {
	mod := New().(*TraybarModule)
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]*tray.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: tray.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				mod.SetIconSize(16 + (idx % 16))
				tree, err := mod.Render(context.Background())
				if err != nil {
					t.Errorf("Output error: %v", err)
				}
				if tree == nil {
					t.Error("Unexpected nil tree")
				}
			}
		}(i)
	}

	wg.Wait()
}

func TestConcurrentSetSpacingWithOutput(t *testing.T) {
	mod := New().(*TraybarModule)
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]*tray.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: tray.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				mod.SetSpacing(2 + (idx % 8))
				tree, err := mod.Render(context.Background())
				if err != nil {
					t.Errorf("Output error: %v", err)
				}
				if tree == nil {
					t.Error("Unexpected nil tree")
				}
			}
		}(i)
	}

	wg.Wait()
}

func TestStressOutputCalls(t *testing.T) {
	mod := New().(*TraybarModule)
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]*tray.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: tray.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	var wg sync.WaitGroup
	var callCount int64

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_, err := mod.Render(context.Background())
				if err == nil {
					atomic.AddInt64(&callCount, 1)
				}
			}
		}()
	}

	wg.Wait()

	if callCount != 10000 {
		t.Errorf("Expected 10000 successful calls, got %d", callCount)
	}
}

func TestIconListConcurrentAccess(t *testing.T) {
	mod := New().(*TraybarModule)
	mockHost := newMockTrayHost()
	mod.trayHost = mockHost

	var wg sync.WaitGroup

	for i := 0; i < 20; i++ {
		wg.Add(2)

		go func(idx int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				window := xproto.Window(idx*100 + j)
				mockHost.SetIcons([]*tray.TrayIcon{
					{Window: window, Name: "App", State: tray.IconStateEmbedded},
				})
			}
		}(i)

		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_, err := mod.Render(context.Background())
				if err != nil {
					t.Errorf("Output error: %v", err)
				}
			}
		}()
	}

	wg.Wait()
}

func TestConcurrentStartStop(t *testing.T) {
	t.Skip("test directly manipulates internal state causing deadlock - needs refactor")
	mod := New().(*TraybarModule)
	mockHost := newMockTrayHost()

	var wg sync.WaitGroup
	var startCount int64
	var stopCount int64

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				mod.mu.Lock()
				mod.trayHost = mockHost
				mod.mu.Unlock()
				atomic.AddInt64(&startCount, 1)

				_, err := mod.Render(context.Background())
				if err != nil {
					t.Errorf("Output after start: %v", err)
				}

				mod.mu.Lock()
				mod.trayHost = nil
				mod.mu.Unlock()
				atomic.AddInt64(&stopCount, 1)
			}
		}()
	}

	wg.Wait()

	if startCount != 100 || stopCount != 100 {
		t.Errorf("Expected 100 starts and 100 stops, got %d/%d", startCount, stopCount)
	}
}

func TestConcurrentIconModificationWhileOutput(t *testing.T) {
	mod := New().(*TraybarModule)
	mockHost := newMockTrayHost()
	mod.trayHost = mockHost

	var wg sync.WaitGroup

	icons1 := []*tray.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: tray.IconStateEmbedded},
	}
	icons2 := []*tray.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: tray.IconStateEmbedded},
		{Window: xproto.Window(2), Name: "App2", State: tray.IconStateEmbedded},
	}
	icons3 := []*tray.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: tray.IconStateEmbedded},
		{Window: xproto.Window(2), Name: "App2", State: tray.IconStateEmbedded},
		{Window: xproto.Window(3), Name: "App3", State: tray.IconStateEmbedded},
	}

	for i := 0; i < 30; i++ {
		wg.Add(2)

		go func(idx int) {
			defer wg.Done()
			switch idx % 3 {
			case 0:
				mockHost.SetIcons(icons1)
			case 1:
				mockHost.SetIcons(icons2)
			case 2:
				mockHost.SetIcons(icons3)
			}
		}(i)

		go func() {
			defer wg.Done()
			tree, err := mod.Render(context.Background())
			if err != nil {
				t.Errorf("Output error: %v", err)
			}
			if tree == nil || tree.Root == nil {
				t.Error("Unexpected nil tree")
			}
		}()
	}

	wg.Wait()
}
