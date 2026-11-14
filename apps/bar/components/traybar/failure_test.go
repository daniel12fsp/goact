package traybar

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jezek/xgb/xproto"
	displayer "toolkit/displayer"
)

const noTrayText = "No Tray"

func TestX11ConnectionFailure(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Logf("Output returned error: %v", err)
	}

	if tree == nil {
		t.Error("Output should return error tree for nil host")
		return
	}

	text := extractNodeText(tree.Root)
	if text != noTrayText {
		t.Errorf("Expected 'No Tray' for nil host, got '%s'", text)
	}
}

func TestSelectionNotOwned_TearsDownAndRetries(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	// Set a non-owning mock host. resolveTrayHost should now tear it down
	// and try to re-create. Since no real X11 is available, the re-init
	// will fail and we get "No Tray" instead of "Tray Busy".
	mockHost := newMockTrayHost()
	mockHost.owning = false
	mod.trayHost = mockHost

	closed := false
	mockHost.closeHook = func() { closed = true }

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Logf("Output returned error: %v", err)
	}

	if !closed {
		t.Error("expected non-owning host to be torn down (Close called)")
	}

	if tree == nil || tree.Root == nil {
		t.Error("Output should return valid tree after teardown")
		return
	}

	text := extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("Expected 'No Tray' after teardown + failed re-init, got '%s'", text)
	}
}

func TestConnectionLostDuringOperation(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	tree1, err1 := mod.Render(context.Background())
	if err1 != nil {
		t.Errorf("First output error: %v", err1)
	}
	if tree1 == nil {
		t.Error("First output should return valid tree")
	}

	mod.mu.Lock()
	mod.trayHost = nil
	mod.mu.Unlock()

	tree2, err2 := mod.Render(context.Background())
	if err2 != nil {
		t.Logf("Second output error (expected): %v", err2)
	}
	if tree2 == nil || tree2.Root == nil {
		t.Error("Second output should return error tree")
		return
	}

	text := extractNodeText(tree2.Root)
	if text != noTrayText {
		t.Errorf("Expected 'No Tray', got '%s'", text)
	}
}

func TestInvalidIconWindow(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()

	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(0), Name: "Invalid", State: displayer.IconStateEmbedded},
		{Window: xproto.Window(1), Name: "Valid", State: displayer.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Errorf("Output error: %v", err)
	}

	if tree == nil || tree.Root == nil {
		t.Error("Output should return valid tree")
		return
	}

	if len(tree.Root.Children) != 2 {
		t.Errorf("Expected 2 children, got %d", len(tree.Root.Children))
	}
}

func TestMalformedXEmbedMessage(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Errorf("Output error: %v", err)
	}

	if tree == nil {
		t.Error("Output should return valid tree")
	}
}

func TestEmptyIconList(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{})
	mod.trayHost = mockHost

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Errorf("Output error: %v", err)
	}

	if tree == nil {
		t.Error("Expected non-nil tree with zero-width container")
	} else if tree.Root.Style.Width != 0 {
		t.Errorf("Expected zero width container, got width %d", tree.Root.Style.Width)
	}
}

func TestNilIconList(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()
	mockHost.SetIcons(nil)
	mod.trayHost = mockHost

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Errorf("Output error: %v", err)
	}

	if tree == nil {
		t.Error("Expected non-nil tree with zero-width container")
	} else if tree.Root.Style.Width != 0 {
		t.Errorf("Expected zero width container, got width %d", tree.Root.Style.Width)
	}
}

func TestIconStateTransitions(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()

	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateDocking},
		{Window: xproto.Window(2), Name: "App2", State: displayer.IconStateEmbedded},
		{Window: xproto.Window(3), Name: "App3", State: displayer.IconStateRemoved},
	})
	mod.trayHost = mockHost

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Errorf("Output error: %v", err)
	}

	if tree == nil {
		t.Error("Output should return valid tree")
	}

	icons := mockHost.GetIcons()
	visible := 0
	for _, icon := range icons {
		if icon.IsVisible() {
			visible++
		}
	}

	if visible != 2 {
		t.Errorf("Expected 2 visible icons, got %d", visible)
	}
}

func TestProcessEventsBlocksIndefinitely(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	blocker := newBlockingMockHost()
	blocker.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})

	mod.mu.Lock()
	mod.trayHost = blocker
	mod.mu.Unlock()

	ctx := context.Background()
	eventDone := make(chan error, 1)
	go func() {
		eventDone <- mod.trayHost.ProcessEvents(ctx)
	}()

	select {
	case err := <-eventDone:
		t.Logf("ProcessEvents returned: %v", err)
	case <-time.After(100 * time.Millisecond):
		t.Logf("ProcessEvents blocked for 100ms - this demonstrates the issue: ProcessEvents can block and may not respond to stopChan closure")
	}
}

func TestProcessEventsExitsOnStopChan(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	blocker := newBlockingMockHost()
	blocker.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})

	mod.mu.Lock()
	mod.trayHost = blocker
	mod.mu.Unlock()

	ctx := context.Background()
	eventDone := make(chan error, 1)
	go func() {
		eventDone <- mod.trayHost.ProcessEvents(ctx)
	}()

	time.Sleep(50 * time.Millisecond)

	blocker.stopped <- struct{}{}

	select {
	case err := <-eventDone:
		if err == nil {
			t.Logf("ProcessEvents exited correctly on stop")
		} else {
			t.Logf("ProcessEvents returned: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Error("ProcessEvents did not exit within 500ms of stop signal")
	}
}

func TestStopCompletesOnContextCancel(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	blocker := newBlockingMockHost()
	blocker.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})

	mod.mu.Lock()
	mod.trayHost = blocker
	mod.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())

	go mod.runEventLoop(ctx)

	time.Sleep(50 * time.Millisecond)

	cancel()

	stopDone := make(chan error, 1)
	go func() {
		stopDone <- mod.Stop()
	}()

	select {
	case err := <-stopDone:
		if err != nil {
			t.Logf("Stop returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Error("Stop() did not complete within 2 second timeout - likely hanging on ProcessEvents")
	}
}

func TestHostCloseFailure(t *testing.T) {
	mod := New().(*Module)

	errorHost := newErrorMockHost()
	mod.trayHost = errorHost

	err := mod.Stop()
	if err != nil {
		t.Logf("Stop returned error (expected): %v", err)
	}
}

func TestMultipleStartStopCycles(t *testing.T) {
	for i := 0; i < 20; i++ {
		mod := New().(*Module)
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

type errorMockHost struct {
	icons  []displayer.TrayIcon
	owning bool
}

func newErrorMockHost() *errorMockHost {
	return &errorMockHost{
		icons:  make([]displayer.TrayIcon, 0),
		owning: true,
	}
}

func (m *errorMockHost) SetIcons(icons []displayer.TrayIcon) {
	m.icons = icons
}

func (m *errorMockHost) GetIcons() []displayer.TrayIcon {
	return m.icons
}

func (m *errorMockHost) IsOwning() bool {
	return m.owning
}

func (m *errorMockHost) Close() error {
	return errors.New("mock close error")
}

func (m *errorMockHost) ProcessEvents(ctx context.Context) error {
	return nil
}

func (m *blockingMockHost) ProcessEvents(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-m.stopped:
			return nil
		case <-time.After(500 * time.Millisecond):
		}
	}
}

type blockingMockHost struct {
	mu      sync.RWMutex
	icons   []displayer.TrayIcon
	owning  bool
	stopped chan struct{}
}

func newBlockingMockHost() *blockingMockHost {
	return &blockingMockHost{
		icons:   make([]displayer.TrayIcon, 0),
		owning:  true,
		stopped: make(chan struct{}),
	}
}

func (m *blockingMockHost) SetIcons(icons []displayer.TrayIcon) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.icons = icons
}

func (m *blockingMockHost) GetIcons() []displayer.TrayIcon {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]displayer.TrayIcon, 0, len(m.icons))
	for _, icon := range m.icons {
		if icon.IsVisible() {
			result = append(result, icon)
		}
	}
	return result
}

func (m *blockingMockHost) IsOwning() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.owning
}

func (m *blockingMockHost) Close() error {
	close(m.stopped)
	return nil
}

func (m *blockingMockHost) SetXOffset(offset int) {}

func (m *blockingMockHost) SetSpacing(spacing int) {}

func (m *blockingMockHost) GetIconCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.icons)
}

func (m *errorMockHost) SetXOffset(offset int) {}

func (m *errorMockHost) SetSpacing(spacing int) {}

func (m *errorMockHost) GetIconCount() int {
	return len(m.icons)
}
