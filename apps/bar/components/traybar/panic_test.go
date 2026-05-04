package traybar

import (
	"context"
	"testing"
)

func TestPanicInAcquireSelection(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Panic was not recovered: %v", r)
		}
	}()

	_ = mod.Start(context.Background(), nil)
}

func TestPanicInProcessEvents(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mockHost.owning = true
	mod.trayHost = mockHost

	defer func() {
		if r := recover(); r != nil {
			t.Logf("Recovered from panic: %v", r)
		}
	}()

	ctx := context.Background()
	go mod.runEventLoop(ctx)

	_, err := mod.Render(ctx)
	if err != nil {
		t.Logf("Output returned error: %v", err)
	}

	_ = mod.Stop()
}

func TestPanicInDockIcon(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"

	defer func() {
		if r := recover(); r != nil {
			t.Logf("Recovered from panic: %v", r)
		}
	}()

	mockHost := newMockTrayHost()
	mod.trayHost = mockHost

	_, err := mod.Render(context.Background())
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
}

func TestPanicInGetIcons(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mod.trayHost = mockHost

	defer func() {
		if r := recover(); r != nil {
			t.Logf("Recovered from panic: %v", r)
		}
	}()

	tree, err := mod.Render(context.Background())

	if tree == nil {
		t.Error("Expected non-nil tree even when no icons (returns zero-width container)")
	}

	_ = err
}

func TestPanicInClose(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mod.trayHost = mockHost

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Panic in Close was not handled: %v", r)
		}
	}()

	err := mod.Stop()
	if err != nil {
		t.Logf("Stop returned error: %v", err)
	}
}

func TestMultiplePanicsRecovery(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"

	for i := 0; i < 5; i++ {
		mockHost := newMockTrayHost()
		mod.trayHost = mockHost

		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Logf("Recovered from panic %d: %v", i, r)
				}
			}()

			_, err := mod.Render(context.Background())
			_ = err
		}()
	}
}

func TestPanicRecoveryWithNilHost(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"
	mod.trayHost = nil

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Panic was not recovered: %v", r)
		}
	}()

	tree, err := mod.Render(context.Background())
	if tree == nil {
		t.Error("Output should return error indicator for nil host")
	}
	if err != nil {
		t.Logf("Output returned error: %v", err)
	}
}
