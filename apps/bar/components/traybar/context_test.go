package traybar

import (
	"context"
	"testing"
	"time"

	"github.com/jezek/xgb/xproto"
	displayer "ui_toolkit/displayer"
)

func TestStartWithCancelledContext(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := mod.Start(ctx, nil)
	if err != nil {
		t.Logf("Start returned error with cancelled context: %v", err)
	}

	err = mod.Stop()
	if err != nil {
		t.Logf("Stop returned error: %v", err)
	}
}

func TestOutputWithCancelledContext(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	tree, err := mod.Render(ctx)
	if err != nil {
		t.Logf("Output with cancelled context returned error: %v", err)
	}

	if tree == nil {
		t.Error("Output should return valid tree even with cancelled context")
	}
}

func TestStopDuringPendingOutput(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	ctx := context.Background()

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 10; i++ {
			_, err := mod.Render(ctx)
			if err != nil {
				t.Logf("Output %d returned error: %v", i, err)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()

	time.Sleep(50 * time.Millisecond)

	err := mod.Stop()
	if err != nil {
		t.Errorf("Stop returned error: %v", err)
	}

	<-done

	_ = ctx
}

func TestEventLoopCancellation(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()
	mod.trayHost = mockHost

	ctx, cancel := context.WithCancel(context.Background())

	go mod.runEventLoop(ctx)

	time.Sleep(50 * time.Millisecond)

	cancel()

	time.Sleep(50 * time.Millisecond)

	err := mod.Stop()
	if err != nil {
		t.Errorf("Stop returned error: %v", err)
	}
}

func TestContextTimeout(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	tree, err := mod.Render(ctx)
	if err != nil {
		t.Logf("Output with timeout returned error: %v", err)
	}

	if tree == nil {
		t.Error("Output should return valid tree even with timeout context")
	}
}

func TestContextDeadlineExceeded(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-1*time.Second))
	defer cancel()

	tree, err := mod.Render(ctx)
	if err != nil {
		t.Logf("Output with past deadline returned error: %v", err)
	}

	if tree == nil {
		t.Error("Output should return valid tree even with past deadline")
	}
}

func TestMultipleContexts(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	ctx1 := context.Background()
	ctx2, cancel := context.WithCancel(context.Background())

	tree1, err1 := mod.Render(ctx1)
	if err1 != nil {
		t.Errorf("Output ctx1 error: %v", err1)
	}

	cancel()
	tree2, err2 := mod.Render(ctx2)
	if err2 != nil {
		t.Logf("Output ctx2 error: %v", err2)
	}

	if tree1 == nil || tree2 == nil {
		t.Error("Both outputs should return valid trees")
	}
}

func TestConcurrentContextCancellation(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	var results = make(chan error, 5)

	for i := 0; i < 5; i++ {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()

			_, err := mod.Render(ctx)
			results <- err
		}()
	}

	for i := 0; i < 5; i++ {
		err := <-results
		if err != nil {
			t.Logf("Concurrent output %d returned error: %v", i, err)
		}
	}
}
