package traybar

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/jezek/xgb/xproto"
	displayer "toolkit/displayer"
)

func TestGoroutineCleanupOnStop(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	ctx := context.Background()

	goroutinesBefore := runtime.NumGoroutine()

	for i := 0; i < 10; i++ {
		modNew := New().(*Module)
		modNew.trayHost = mockHost

		go modNew.runEventLoop(ctx)
		time.Sleep(10 * time.Millisecond)

		err := modNew.Stop()
		if err != nil {
			t.Errorf("Stop %d returned error: %v", i, err)
		}
	}

	time.Sleep(100 * time.Millisecond)

	goroutinesAfter := runtime.NumGoroutine()

	if goroutinesAfter > goroutinesBefore+5 {
		t.Errorf("Potential goroutine leak: before=%d, after=%d", goroutinesBefore, goroutinesAfter)
	}
}

func TestMemoryLeakWithIconAddRemove(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()

	var m1 runtime.MemStats
	runtime.ReadMemStats(&m1)

	for i := 0; i < 1000; i++ {
		icons := make([]displayer.TrayIcon, 10)
		for j := 0; j < 10; j++ {
			icons[j] = displayer.TrayIcon{
				Window: xproto.Window(uint32(i*10 + j)), // #nosec G115 -- test loop index
				Name:   "App",
				State:  displayer.IconStateEmbedded,
			}
		}
		mockHost.SetIcons(icons)

		_, err := mod.Render(context.Background())
		if err != nil {
			t.Errorf("Output %d error: %v", i, err)
		}

		mod.mu.Lock()
		mod.trayHost = mockHost
		mod.mu.Unlock()

		mockHost.SetIcons([]displayer.TrayIcon{})
	}

	runtime.GC()
	time.Sleep(50 * time.Millisecond)

	var m2 runtime.MemStats
	runtime.ReadMemStats(&m2)

	// #nosec G115 -- memory allocation values from runtime.ReadMemStats are within int64 range
	allocDiff := int64(m2.Alloc) - int64(m1.Alloc)
	if allocDiff > 10*1024*1024 {
		t.Errorf("Potential memory leak: allocated %d bytes", allocDiff)
	}
}

func TestResourceCleanupOnError(t *testing.T) {
	for i := 0; i < 5; i++ {
		mod := New().(*Module)
		mod.config.ShowOnMonitor = "all"
		mod.trayHost = nil

		_, err := mod.Render(context.Background())
		if err != nil {
			t.Errorf("Output on nil host should not error: %v", err)
		}

		err = mod.Stop()
		if err != nil {
			t.Errorf("Stop on nil host should not error: %v", err)
		}
	}
}

func TestConnectionCleanupOnX11Disconnect(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mod.trayHost = mockHost

	for i := 0; i < 5; i++ {
		_, _ = mod.Render(context.Background())

		mod.mu.Lock()
		mod.trayHost = nil
		mod.mu.Unlock()

		_, _ = mod.Render(context.Background())

		mod.mu.Lock()
		mod.trayHost = mockHost
		mod.mu.Unlock()
	}

	err := mod.Stop()
	if err != nil {
		t.Errorf("Stop returned error: %v", err)
	}
}

func TestConcurrentResourceAccess(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()
	mod.trayHost = mockHost

	done := make(chan struct{})

	go func() {
		defer close(done)
		for i := 0; i < 100; i++ {
			icons := []displayer.TrayIcon{
				{Window: xproto.Window(uint32(i)), Name: "App", State: displayer.IconStateEmbedded}, // #nosec G115 -- test loop index
			}
			mockHost.SetIcons(icons)
			time.Sleep(1 * time.Millisecond)
		}
	}()

	for i := 0; i < 100; i++ {
		_, err := mod.Render(context.Background())
		if err != nil {
			t.Errorf("Output %d error: %v", i, err)
		}
		time.Sleep(1 * time.Millisecond)
	}

	<-done
}

func TestRapidStartStopCycles(t *testing.T) {
	for i := 0; i < 20; i++ {
		mod := New().(*Module)
		mod.config.ShowOnMonitor = "all"
		mockHost := newMockTrayHost()

		mod.mu.Lock()
		mod.trayHost = mockHost
		mod.mu.Unlock()

		_, err := mod.Render(context.Background())
		if err != nil {
			t.Errorf("Output %d error: %v", i, err)
		}

		err = mod.Stop()
		if err != nil {
			t.Errorf("Stop %d error: %v", i, err)
		}

		time.Sleep(5 * time.Millisecond)
	}
}
