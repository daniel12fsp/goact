package x11

import (
	"testing"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

func TestProtocolConstants(t *testing.T) {
	tests := []struct {
		name     string
		constant string
		expected string
	}{
		{"SystemTrayFormat", SystemTraySelectionFormat, "_NET_SYSTEM_TRAY_S%d"},
		{"OpcodeAtom", AtomNetSystemTrayOpcode, "_NET_SYSTEM_TRAY_OPCODE"},
		{"MessageDataAtom", AtomNetSystemTrayMessageData, "_NET_SYSTEM_TRAY_MESSAGE_DATA"},
		{"ManagerAtom", AtomManager, "MANAGER"},
		{"XEmbedAtom", AtomXEmbed, "_XEMBED"},
		{"XEmbedInfoAtom", AtomXEmbedInfo, "_XEMBED_INFO"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.constant != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, tt.constant)
			}
		})
	}
}

func TestOpcodeConstants(t *testing.T) {
	if OpcodeRequestDock != 0 {
		t.Errorf("expected OpcodeRequestDock = 0, got %d", OpcodeRequestDock)
	}
	if OpcodeBeginMessage != 1 {
		t.Errorf("expected OpcodeBeginMessage = 1, got %d", OpcodeBeginMessage)
	}
	if OpcodeCancelMessage != 2 {
		t.Errorf("expected OpcodeCancelMessage = 2, got %d", OpcodeCancelMessage)
	}
}

func TestXEmbedConstants(t *testing.T) {
	if XEmbedEmbeddedNotify != 0 {
		t.Errorf("expected XEmbedEmbeddedNotify = 0, got %d", XEmbedEmbeddedNotify)
	}
	if XEmbedWindowActivate != 1 {
		t.Errorf("expected XEmbedWindowActivate = 1, got %d", XEmbedWindowActivate)
	}
	if XEmbedWindowDeactivate != 2 {
		t.Errorf("expected XEmbedWindowDeactivate = 2, got %d", XEmbedWindowDeactivate)
	}
}

func TestDefaultValues(t *testing.T) {
	if DefaultIconSize != 24 {
		t.Errorf("expected DefaultIconSize = 24, got %d", DefaultIconSize)
	}
	if DefaultSpacing != 4 {
		t.Errorf("expected DefaultSpacing = 4, got %d", DefaultSpacing)
	}
}

func TestNewTrayIcon(t *testing.T) {
	window := xproto.Window(12345)
	icon := NewTrayIcon(window)

	if icon.Window != window {
		t.Errorf("expected Window %d, got %d", window, icon.Window)
	}
	if icon.State != IconStateDocking {
		t.Errorf("expected State IconStateDocking, got %d", icon.State)
	}
	if icon.Width != DefaultIconSize {
		t.Errorf("expected Width %d, got %d", DefaultIconSize, icon.Width)
	}
	if icon.Height != DefaultIconSize {
		t.Errorf("expected Height %d, got %d", DefaultIconSize, icon.Height)
	}
}

func TestTrayIcon_SetEmbedded(t *testing.T) {
	icon := NewTrayIcon(1)
	if icon.IsEmbedded() {
		t.Error("new icon should not be embedded")
	}

	icon.SetEmbedded()
	if !icon.IsEmbedded() {
		t.Error("icon should be embedded after SetEmbedded()")
	}
}

func TestTrayIcon_SetRemoved(t *testing.T) {
	icon := NewTrayIcon(1)
	icon.SetEmbedded()
	if !icon.IsEmbedded() {
		t.Error("icon should be embedded")
	}

	icon.SetRemoved()
	if icon.IsEmbedded() {
		t.Error("icon should not be embedded after SetRemoved()")
	}
}

func TestTrayIcon_IsVisible(t *testing.T) {
	tests := []struct {
		name     string
		state    IconState
		expected bool
	}{
		{"Docking", IconStateDocking, true},
		{"Embedded", IconStateEmbedded, true},
		{"Removed", IconStateRemoved, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			icon := NewTrayIcon(1)
			icon.State = tt.state
			if icon.IsVisible() != tt.expected {
				t.Errorf("expected IsVisible %t, got %t", tt.expected, icon.IsVisible())
			}
		})
	}
}

func TestIconList_Sort(t *testing.T) {
	icons := IconList{
		{Window: 3, Priority: 30},
		{Window: 1, Priority: 10},
		{Window: 2, Priority: 20},
	}

	for i := 0; i < len(icons); i++ {
		for j := i + 1; j < len(icons); j++ {
			if icons.Less(j, i) {
				icons.Swap(i, j)
			}
		}
	}

	if icons[0].Priority != 10 {
		t.Errorf("expected first icon priority 10, got %d", icons[0].Priority)
	}
	if icons[1].Priority != 20 {
		t.Errorf("expected second icon priority 20, got %d", icons[1].Priority)
	}
	if icons[2].Priority != 30 {
		t.Errorf("expected third icon priority 30, got %d", icons[2].Priority)
	}
}

func TestTrayHost_WindowExists_ZeroWindow(t *testing.T) {
	host := &TrayHost{}

	// window 0 should always return false (even with nil conn)
	if host.windowExists(0) {
		t.Error("windowExists(0) should return false")
	}
}

func TestTrayHost_WindowExists_RealWindow(t *testing.T) {
	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Skip("X11 display not available")
	}
	defer conn.Close()

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		t.Fatal("no screens found")
	}
	screen := setup.Roots[0]

	// Create a real window and verify windowExists reports it correctly.
	window, err := xproto.NewWindowId(conn)
	if err != nil {
		t.Fatalf("failed to create window id: %v", err)
	}

	err = xproto.CreateWindowChecked(conn, screen.RootDepth, window, screen.Root,
		0, 0, 100, 100, 0, xproto.WindowClassInputOutput, screen.RootVisual, 0, nil).Check()
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}
	defer xproto.DestroyWindow(conn, window)

	host := &TrayHost{conn: conn, screen: &screen}

	if !host.windowExists(window) {
		t.Error("windowExists() should return true for valid window")
	}

	// After destruction, window should not exist
	xproto.DestroyWindow(conn, window)
	conn.Sync()

	if host.windowExists(window) {
		t.Error("windowExists() should return false after window is destroyed")
	}
}

func TestErrors(t *testing.T) {
	errors := []struct {
		name string
		err  error
	}{
		{"NoX11Connection", ErrNoX11Connection},
		{"SelectionFailed", ErrSelectionFailed},
		{"AlreadyOwned", ErrAlreadyOwned},
	}

	for _, tt := range errors {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err == nil {
				t.Errorf("%s error should not be nil", tt.name)
			}
			if tt.err.Error() == "" {
				t.Errorf("%s error should have message", tt.name)
			}
		})
	}
}

func TestNextDeadDockState_WindowMissing(t *testing.T) {
	nextAttempts, shouldAttemptDock, shouldLogDeadDock, recovered := nextDeadDockState(0, false)

	if nextAttempts != 1 {
		t.Fatalf("expected nextAttempts=1, got %d", nextAttempts)
	}
	if shouldAttemptDock {
		t.Fatal("expected shouldAttemptDock=false when window is missing")
	}
	if !shouldLogDeadDock {
		t.Fatal("expected shouldLogDeadDock=true on early missing-window attempts")
	}
	if recovered {
		t.Fatal("expected recovered=false when window is missing")
	}
}

func TestNextDeadDockState_WindowMissingAfterSuppressThreshold(t *testing.T) {
	nextAttempts, shouldAttemptDock, shouldLogDeadDock, recovered := nextDeadDockState(deadDockSuppressAfter, false)

	if nextAttempts != deadDockSuppressAfter+1 {
		t.Fatalf("expected nextAttempts=%d, got %d", deadDockSuppressAfter+1, nextAttempts)
	}
	if shouldAttemptDock {
		t.Fatal("expected shouldAttemptDock=false when window is still missing")
	}
	if shouldLogDeadDock {
		t.Fatal("expected shouldLogDeadDock=false after suppression threshold")
	}
	if recovered {
		t.Fatal("expected recovered=false when window is missing")
	}
}

func TestNextDeadDockState_WindowRecovered(t *testing.T) {
	nextAttempts, shouldAttemptDock, shouldLogDeadDock, recovered := nextDeadDockState(5, true)

	if nextAttempts != 0 {
		t.Fatalf("expected nextAttempts reset to 0, got %d", nextAttempts)
	}
	if !shouldAttemptDock {
		t.Fatal("expected shouldAttemptDock=true when window exists")
	}
	if shouldLogDeadDock {
		t.Fatal("expected shouldLogDeadDock=false when window exists")
	}
	if !recovered {
		t.Fatal("expected recovered=true when window exists after failures")
	}
}

func TestHandleEvent_DestroyNotifyUndocksTrackedIcon(t *testing.T) {
	h := &TrayHost{}
	h.icons = []*TrayIcon{NewTrayIcon(100)}

	h.HandleEvent(xproto.DestroyNotifyEvent{Window: 100})

	if len(h.icons) != 0 {
		t.Fatalf("expected icon to be removed, got %d icons", len(h.icons))
	}
}

func TestHandleEvent_UnmapNotifyDoesNotUndockTrackedIcon(t *testing.T) {
	h := &TrayHost{}
	h.icons = []*TrayIcon{NewTrayIcon(200)}

	h.HandleEvent(xproto.UnmapNotifyEvent{Window: 200})

	if len(h.icons) != 1 {
		t.Fatalf("expected tracked icon to remain after UnmapNotify, got %d icons", len(h.icons))
	}
}
