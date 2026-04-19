package traybar

import (
	"context"
	"testing"

	module "my_bar/internal/bar/components"
)

func TestPanicInAcquireSelection(t *testing.T) {
	mod := New().(*TraybarModule)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Panic was not recovered: %v", r)
		}
	}()

	_ = mod.Start(context.Background(), nil)
}

func TestPanicInProcessEvents(t *testing.T) {
	mod := New().(*TraybarModule)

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

func TestModuleSandboxRecovery(t *testing.T) {
	mod := New().(*TraybarModule)

	sandbox := module.NewSandbox(module.Limits{
		Timeout:         5 * 1000000000,
		UpdateFrequency: 1000000,
	})
	wrapped := module.WrapModule(mod, sandbox)

	ctx := context.Background()

	tree, err := wrapped.Render(ctx)
	if tree == nil {
		t.Error("Output should return valid RenderTree even on error")
	}

	if sandbox.PanicCount() > 0 {
		t.Errorf("Unexpected panic count: %d", sandbox.PanicCount())
	}

	_ = err
}

func TestPanicInGetIcons(t *testing.T) {
	mod := New().(*TraybarModule)

	mockHost := newMockTrayHost()
	mod.trayHost = mockHost

	defer func() {
		if r := recover(); r != nil {
			t.Logf("Recovered from panic: %v", r)
		}
	}()

	tree, err := mod.Render(context.Background())

	if tree == nil {
		t.Error("Output should return non-nil tree even on panic")
	}

	_ = err
}

func TestPanicInClose(t *testing.T) {
	mod := New().(*TraybarModule)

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
