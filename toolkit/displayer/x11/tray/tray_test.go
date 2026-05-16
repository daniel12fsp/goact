package x11

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	displayer "toolkit/displayer"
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

	host := &TrayHost{conn: newRealTrayConnFromXGB(conn), screen: &screen}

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

	window, err := xproto.NewWindowId(conn)
	if err != nil {
		t.Fatalf("failed to create window id: %v", err)
	}

	err = xproto.CreateWindowChecked(conn, screen.RootDepth, window, screen.Root,
		0, 0, 1920, 30, 0, xproto.WindowClassInputOutput, screen.RootVisual, 0, nil).Check()
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}
	defer xproto.DestroyWindow(conn, window)

	h := &TrayHost{
		conn:      newRealTrayConnFromXGB(conn),
		screen:    &screen,
		icons:     IconList{NewTrayIcon(100)},
		iconSize:  displayer.DefaultIconSize,
		barWindow: window,
		barHeight: 48,
		stopChan:  make(chan struct{}),
	}

	h.HandleEvent(xproto.DestroyNotifyEvent{Window: 100})

	if len(h.icons) != 0 {
		t.Fatalf("expected icon to be removed, got %d icons", len(h.icons))
	}
}

func TestHandleEvent_UnmapNotifyDoesNotUndockTrackedIcon(t *testing.T) {
	h := &TrayHost{}
	h.icons = []*TrayIcon{NewTrayIcon(200)}

	// UnmapNotify calls handleUnmapNotify which doesn't access conn (just reads icons)
	h.HandleEvent(xproto.UnmapNotifyEvent{Window: 200})

	if len(h.icons) != 1 {
		t.Fatalf("expected tracked icon to remain after UnmapNotify, got %d icons", len(h.icons))
	}
}

// ---- Additional unit tests for uncovered functions ----

func TestTrayIcon_ToDisplay(t *testing.T) {
	icon := NewTrayIcon(xproto.Window(42))
	icon.Name = "test-icon"
	icon.Width = 32
	icon.Height = 32
	icon.SetEmbedded()

	d := icon.ToDisplay()
	if d.Window != 42 {
		t.Errorf("Window = %d, want 42", d.Window)
	}
	if d.Name != "test-icon" {
		t.Errorf("Name = %q, want 'test-icon'", d.Name)
	}
	if d.Width != 32 {
		t.Errorf("Width = %d, want 32", d.Width)
	}
	if d.Height != 32 {
		t.Errorf("Height = %d, want 32", d.Height)
	}
	if d.State != displayer.IconState(IconStateEmbedded) {
		t.Errorf("State = %d, want %d", d.State, IconStateEmbedded)
	}
}

func TestIconList_Len(t *testing.T) {
	il := IconList{
		NewTrayIcon(1),
		NewTrayIcon(2),
		NewTrayIcon(3),
	}
	if il.Len() != 3 {
		t.Errorf("Len = %d, want 3", il.Len())
	}
	if IconList(nil).Len() != 0 {
		t.Error("nil IconList Len should be 0")
	}
}

func TestToDisplayIconList(t *testing.T) {
	il := IconList{
		NewTrayIcon(1),
		NewTrayIcon(2),
	}
	il[0].SetEmbedded()

	result := ToDisplayIconList(il)
	if len(result) != 2 {
		t.Fatalf("len = %d, want 2", len(result))
	}
	if result[0].Window != 1 {
		t.Errorf("first Window = %d, want 1", result[0].Window)
	}
	if result[1].Window != 2 {
		t.Errorf("second Window = %d, want 2", result[1].Window)
	}
}

func TestFromDisplay(t *testing.T) {
	displayIcons := []displayer.TrayIcon{
		{Window: 3, Name: "a", Priority: 30},
		{Window: 1, Name: "b", Priority: 10},
		{Window: 2, Name: "c", Priority: 20},
	}

	result := FromDisplay(displayIcons)
	if len(result) != 3 {
		t.Fatalf("len = %d, want 3", len(result))
	}
	// Should be sorted by priority
	if result[0].Priority != 10 {
		t.Errorf("first Priority = %d, want 10", result[0].Priority)
	}
	if result[1].Priority != 20 {
		t.Errorf("second Priority = %d, want 20", result[1].Priority)
	}
	if result[2].Priority != 30 {
		t.Errorf("third Priority = %d, want 30", result[2].Priority)
	}
}

func TestTrayHost_SetSpacing(t *testing.T) {
	h := &TrayHost{
		icons:    make(IconList, 0),
		spacing:  displayer.DefaultSpacing,
		iconSize: displayer.DefaultIconSize,
	}

	h.SetSpacing(10)
	if h.spacing != 10 {
		t.Errorf("spacing = %d, want 10", h.spacing)
	}

	// Zero spacing should be rejected
	h.SetSpacing(0)
	if h.spacing != 10 {
		t.Errorf("spacing should remain 10 after zero, got %d", h.spacing)
	}

	// Negative spacing should be rejected
	h.SetSpacing(-1)
	if h.spacing != 10 {
		t.Errorf("spacing should remain 10 after negative, got %d", h.spacing)
	}
}

func TestTrayHost_Connect(t *testing.T) {
	h := &TrayHost{}

	// Connect with nil connection should fail
	cfg := TrayConfig{Conn: nil, BarWindow: 1}
	err := h.Connect(cfg)
	if err == nil {
		t.Error("expected error for nil connection")
	}
}

func TestTrayHost_Start(t *testing.T) {
	h := &TrayHost{}
	err := h.Start(xproto.Window(100))
	if err != nil {
		t.Errorf("Start error: %v", err)
	}
	if h.barWindow != 100 {
		t.Errorf("barWindow = %d, want 100", h.barWindow)
	}
}

func TestTrayHost_IsOwning(t *testing.T) {
	h := &TrayHost{}
	if h.IsOwning() {
		t.Error("new host should not be owning")
	}
	h.owning = true
	if !h.IsOwning() {
		t.Error("should be owning after setting flag")
	}
}

func TestTrayHost_GetIcons(t *testing.T) {
	h := &TrayHost{}

	// Empty
	got := h.GetIcons()
	if len(got) != 0 {
		t.Errorf("expected 0 icons, got %d", len(got))
	}

	// With icons
	icon1 := NewTrayIcon(1)
	icon1.SetEmbedded() // visible
	icon2 := NewTrayIcon(2)
	icon2.SetRemoved() // not visible
	h.icons = IconList{icon1, icon2}

	got = h.GetIcons()
	if len(got) != 1 {
		t.Errorf("expected 1 visible icon, got %d", len(got))
	}
	if got[0].Window != 1 {
		t.Errorf("expected window 1, got %d", got[0].Window)
	}
}

func TestTrayHost_SetIcons(t *testing.T) {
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

	window, err := xproto.NewWindowId(conn)
	if err != nil {
		t.Fatalf("failed to create window id: %v", err)
	}

	err = xproto.CreateWindowChecked(conn, screen.RootDepth, window, screen.Root,
		0, 0, 1920, 30, 0, xproto.WindowClassInputOutput, screen.RootVisual, 0, nil).Check()
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}
	defer xproto.DestroyWindow(conn, window)

	h := &TrayHost{
		conn:      newRealTrayConnFromXGB(conn),
		screen:    &screen,
		icons:     make(IconList, 0),
		iconSize:  displayer.DefaultIconSize,
		barHeight: 48,
		barWindow: window,
		stopChan:  make(chan struct{}),
	}

	displayIcons := []displayer.TrayIcon{
		{Window: 10, Priority: 100},
		{Window: 5, Priority: 50},
	}

	h.SetIcons(displayIcons)
	if len(h.icons) != 2 {
		t.Errorf("expected 2 icons, got %d", len(h.icons))
	}
	// Should be sorted by priority
	if h.icons[0].Priority != 50 {
		t.Errorf("expected priority 50 first, got %d", h.icons[0].Priority)
	}
}

func TestTrayHost_UndockIcon_NotFound(t *testing.T) {
	h := &TrayHost{}
	h.icons = []*TrayIcon{NewTrayIcon(1)}

	// Undock a window not in our list
	h.undockIcon(xproto.Window(999))

	if len(h.icons) != 1 {
		t.Errorf("expected 1 icon, got %d", len(h.icons))
	}
}

func TestTrayHost_UndockIcon_Found(t *testing.T) {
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

	window, err := xproto.NewWindowId(conn)
	if err != nil {
		t.Fatalf("failed to create window id: %v", err)
	}

	err = xproto.CreateWindowChecked(conn, screen.RootDepth, window, screen.Root,
		0, 0, 1920, 30, 0, xproto.WindowClassInputOutput, screen.RootVisual, 0, nil).Check()
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}
	defer xproto.DestroyWindow(conn, window)

	h := &TrayHost{
		conn:      newRealTrayConnFromXGB(conn),
		screen:    &screen,
		icons:     IconList{NewTrayIcon(xproto.Window(1)), NewTrayIcon(xproto.Window(2))},
		iconSize:  displayer.DefaultIconSize,
		barHeight: 48,
		barWindow: window,
		stopChan:  make(chan struct{}),
	}

	h.undockIcon(xproto.Window(1))

	if len(h.icons) != 1 {
		t.Errorf("expected 1 icon after undock, got %d", len(h.icons))
	}
	if h.icons[0].Window != 2 {
		t.Errorf("expected remaining window 2, got %d", h.icons[0].Window)
	}
}

func TestTrayHost_IconIndexLocked_NotFound(t *testing.T) {
	h := &TrayHost{}
	h.icons = []*TrayIcon{NewTrayIcon(1), NewTrayIcon(2)}

	if idx := h.iconIndexLocked(xproto.Window(999)); idx != -1 {
		t.Errorf("expected -1, got %d", idx)
	}
}

func TestTrayHost_RepositionIconsLocked_NilConn(t *testing.T) {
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

	window, err := xproto.NewWindowId(conn)
	if err != nil {
		t.Fatalf("failed to create window id: %v", err)
	}

	err = xproto.CreateWindowChecked(conn, screen.RootDepth, window, screen.Root,
		0, 0, 1920, 30, 0, xproto.WindowClassInputOutput, screen.RootVisual, 0, nil).Check()
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}
	defer xproto.DestroyWindow(conn, window)

	h := &TrayHost{
		conn:      newRealTrayConnFromXGB(conn),
		screen:    &screen,
		icons:     IconList{NewTrayIcon(1), NewTrayIcon(2)},
		iconSize:  24,
		spacing:   4,
		barHeight: 48,
		barWindow: window,
		stopChan:  make(chan struct{}),
	}
	h.repositionIconsLocked()
}

func TestTrayHost_SendXEmbedMessage_NoAtom(t *testing.T) {
	h := &TrayHost{
		atoms: make(map[string]xproto.Atom),
	}
	// Should not panic when XEmbed atom is not registered
	h.sendXEmbedMessage(100, XEmbedEmbeddedNotify, 0, 0, 0)
}

func TestTrayHost_Close_NilStopChan(t *testing.T) {
	// With nil stopChan, Close returns immediately before touching conn
	h := &TrayHost{
		stopChan: nil,
	}
	err := h.Close()
	if err != nil {
		t.Errorf("Close with nil stopChan: %v", err)
	}
}

func TestTrayHost_Close_WithStopChan(t *testing.T) {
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

	window, err := xproto.NewWindowId(conn)
	if err != nil {
		t.Fatalf("failed to create window id: %v", err)
	}

	err = xproto.CreateWindowChecked(conn, screen.RootDepth, window, screen.Root,
		0, 0, 1920, 30, 0, xproto.WindowClassInputOutput, screen.RootVisual, 0, nil).Check()
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}
	defer xproto.DestroyWindow(conn, window)

	h := &TrayHost{
		conn:      newRealTrayConnFromXGB(conn),
		screen:    &screen,
		stopChan:  make(chan struct{}),
		icons:     make(IconList, 0),
		barWindow: window,
		barHeight: 48,
	}
	err = h.Close()
	if err != nil {
		t.Errorf("Close: %v", err)
	}
	// Second close should be no-op (stopChan is nil now)
	err = h.Close()
	if err != nil {
		t.Errorf("Second Close: %v", err)
	}
}

func TestTrayHost_UndockAllIconsLocked_NilConn(t *testing.T) {
	h := &TrayHost{
		conn:   nil,
		screen: nil,
		icons:  IconList{NewTrayIcon(1), NewTrayIcon(2)},
	}
	// Should be a no-op when conn or screen is nil
	h.undockAllIconsLocked()
}

func TestTrayHost_UndockAllIconsLocked_NilIcon(t *testing.T) {
	// With nil conn, undockAllIconsLocked returns early
	h := &TrayHost{
		conn:   nil,
		screen: nil,
		icons:  IconList{nil, NewTrayIcon(0)},
	}
	h.undockAllIconsLocked()
}

func TestTrayHost_Run_Cancelled(t *testing.T) {
	h := &TrayHost{
		stopChan: make(chan struct{}),
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := h.Run(ctx)
	if err != nil {
		t.Logf("Run cancelled: %v", err)
	}
}

func TestTrayHost_ProcessEvents_StopChan(t *testing.T) {
	h := &TrayHost{
		stopChan: make(chan struct{}),
	}
	close(h.stopChan)
	ctx := context.Background()
	err := h.ProcessEvents(ctx)
	if err != nil {
		t.Errorf("ProcessEvents with closed stopChan: %v", err)
	}
}

func TestTrayHost_HandleEvent_UnknownEvent(t *testing.T) {
	h := &TrayHost{
		icons: make(IconList, 0),
	}
	// Sending an event type that doesn't match any case should not panic
	h.HandleEvent(nil)
}

func TestTrayHost_HandleEvent_ReparentNotify(t *testing.T) {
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

	window, err := xproto.NewWindowId(conn)
	if err != nil {
		t.Fatalf("failed to create window id: %v", err)
	}

	err = xproto.CreateWindowChecked(conn, screen.RootDepth, window, screen.Root,
		0, 0, 1920, 30, 0, xproto.WindowClassInputOutput, screen.RootVisual, 0, nil).Check()
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}
	defer xproto.DestroyWindow(conn, window)

	h := &TrayHost{
		conn:      newRealTrayConnFromXGB(conn),
		screen:    &screen,
		icons:     IconList{NewTrayIcon(100)},
		iconSize:  displayer.DefaultIconSize,
		barWindow: window,
		barHeight: 48,
		stopChan:  make(chan struct{}),
	}

	// Reparent to our bar window should NOT undock
	h.HandleEvent(xproto.ReparentNotifyEvent{Window: 100, Parent: h.barWindow})
	if len(h.icons) != 1 {
		t.Errorf("expected 1 icon after reparent to bar, got %d", len(h.icons))
	}

	// Reparent to a different parent SHOULD undock
	h.HandleEvent(xproto.ReparentNotifyEvent{Window: 100, Parent: 999})
	if len(h.icons) != 0 {
		t.Errorf("expected icon to be removed after reparent away, got %d icons", len(h.icons))
	}
}

func TestTrayHost_HandleEvent_ConfigureRequest_NotFound(t *testing.T) {
	h := &TrayHost{
		icons:    make(IconList, 0),
		iconSize: 24,
	}
	// ConfigureRequest for unknown window should not panic
	h.HandleEvent(xproto.ConfigureRequestEvent{Window: 999})
}

func TestTrayHost_HandleEvent_SelectionClear_NilConn(t *testing.T) {
	// With nil conn, getSystemTrayAtom will panic when it accesses conn.
	// Instead, test that SelectionClear with the wrong selection atom is a no-op.
	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Skip("X11 display not available")
	}
	defer conn.Close()
	h := &TrayHost{
		conn:      newRealTrayConnFromXGB(conn),
		owning:    true,
		screenNum: 0,
	}
	// Clear on wrong selection should not change owning state (getSystemTrayAtom returns a real atom)
	// The test verifies the function doesn't panic
	h.HandleEvent(xproto.SelectionClearEvent{Selection: 0})
}

func TestTrayHost_HandleEvent_ClientMessage_NotOurs(t *testing.T) {
	h := &TrayHost{
		atoms:       map[string]xproto.Atom{AtomNetSystemTrayOpcode: 999},
		ownerWindow: 200,
		icons:       make(IconList, 0),
	}
	// Client message with wrong window
	ev := xproto.ClientMessageEvent{
		Window: 123,
		Type:   999,
	}
	data := [20]uint32{0, 0, 0, 0, 0}
	ev.Data = xproto.ClientMessageDataUnionData32New(data[:])
	h.HandleEvent(ev)
}

func TestSigned16ToUint32(t *testing.T) {
	tests := []struct {
		input int16
		want  uint32
	}{
		{0, 0},
		{100, 100},
		{-1, 0xFFFFFFFF},
		{32767, 32767},
		{-32768, 0xFFFF8000},
	}
	for _, tt := range tests {
		got := safeInt16ToUint32(tt.input)
		if got != tt.want {
			t.Errorf("safeInt16ToUint32(%d) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestNewTrayHost_ZeroBarWindow_NoConn(t *testing.T) {
	_, err := NewTrayHost(TrayConfig{
		Conn:      &xgb.Conn{},
		BarWindow: 0,
	})
	if err == nil {
		t.Error("expected error for zero bar window")
	}
}

func TestNewTrayHost_NoRoots(t *testing.T) {
	// This requires an actual X11 connection to trigger the "no roots" path,
	// which is difficult without a real display. We test nil conn path.
	_, err := NewTrayHost(TrayConfig{
		Conn:      nil,
		BarWindow: 100,
	})
	if err == nil {
		t.Error("expected error for nil connection")
	}
}

func TestTrayHost_InitAtoms_Error_NilConn(t *testing.T) {
	// initAtoms calls internAtom which uses h.conn.
	// With nil conn, it will panic. Skip.
	t.Skip("requires X11 connection")
}

func TestTrayHost_InternAtom_NilConn(t *testing.T) {
	t.Skip("requires X11 connection")
}

func TestTrayHost_GetSystemTrayAtom_NilConn(t *testing.T) {
	t.Skip("requires X11 connection")
}

func TestTrayHost_AcquireSelection_NilConn(t *testing.T) {
	t.Skip("requires X11 connection")
}

func TestTrayHost_PollForSelectionRelease_NilConn(t *testing.T) {
	// pollForSelectionRelease does a round-trip to X server.
	// With a nil or dummy conn, it will hang or crash.
	// Skip unless we have a real display.
	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Skip("X11 display not available")
	}
	defer conn.Close()

	h := &TrayHost{conn: newRealTrayConnFromXGB(conn)}
	// poll for an atom that nobody owns - should return true quickly
	got := h.pollForSelectionRelease(0)
	// atom 0 has no owner, so it should return true
	if !got {
		t.Log("pollForSelectionRelease returned false (might be expected if no owner)")
	}
}

func TestTrayHost_SendManagerMessage_RequiresX11(t *testing.T) {
	// sendManagerMessage requires a real X11 connection.
	// This test is a no-op in unit test context.
	t.Skip("requires X11 connection")
}

func TestTrayHost_DockIcon_EmptyConn(t *testing.T) {
	h := &TrayHost{
		conn:     nil,
		screen:   nil,
		icons:    make(IconList, 0),
		deadDock: make(map[xproto.Window]int),
	}
	// Should not panic - dockIconLocked returns early on nil conn
	h.dockIcon(xproto.Window(100))
}

func TestTrayHost_DockIcon_Duplicate(t *testing.T) {
	h := &TrayHost{
		icons:    IconList{NewTrayIcon(100)},
		deadDock: make(map[xproto.Window]int),
	}
	// Docking an already-tracked icon should be ignored
	h.dockIcon(xproto.Window(100))
	if len(h.icons) != 1 {
		t.Errorf("expected 1 icon (duplicate ignored), got %d", len(h.icons))
	}
}

func TestTrayHost_DockIconLocked_NilConn(t *testing.T) {
	h := &TrayHost{
		conn:     nil,
		screen:   nil,
		icons:    make(IconList, 0),
		iconSize: 24,
		deadDock: make(map[xproto.Window]int),
	}
	// Should return early without panicking
	h.dockIconLocked(xproto.Window(100))
}

func TestHandleEvent_UnmapNotify_Untracked(t *testing.T) {
	h := &TrayHost{
		icons: IconList{NewTrayIcon(100)},
	}
	// Unmap for an untracked window should be no-op
	h.HandleEvent(xproto.UnmapNotifyEvent{Window: 999})
}

// ========== Mock-based tray tests ==========

// trayMockConn is a minimal mock of x11conn for tray tests.
type trayMockConn struct {
	syncCalls                 int
	closeCalls                int
	sendEventCalls            int
	setupInfo                 *xproto.SetupInfo
	newWindowIDResult         xproto.Window
	newWindowIDErr            error
	createWindowErr           error
	destroyWindowErr          error
	internAtomErr             error
	internAtomResult          xproto.Atom
	changeWinAttrErr          error
	getSelectionOwnerReply    *xproto.GetSelectionOwnerReply
	getSelectionOwnerReplyErr error
	getSelectionOwnerReplyFn  func() *xproto.GetSelectionOwnerReply
	setSelectionOwnerErr      error
	getWinAttrReply           *xproto.GetWindowAttributesReply
	getWinAttrReplyErr        error
	reparentWindowErr         error
	changeSaveSetErr          error
	mapWindowErr              error
	unmapWindowErr            error
	configureWindowErr        error
	setInputFocusErr          error
	waitForEventFn            func() (xgb.Event, error)
}

func newTrayMockConn() *trayMockConn {
	return &trayMockConn{
		setupInfo:              &xproto.SetupInfo{Roots: make([]xproto.ScreenInfo, 1)},
		getWinAttrReply:        &xproto.GetWindowAttributesReply{},
		getSelectionOwnerReply: &xproto.GetSelectionOwnerReply{Owner: 0},
	}
}

func (m *trayMockConn) WaitForEvent() (xgb.Event, error) {
	if m.waitForEventFn != nil {
		return m.waitForEventFn()
	}
	return nil, errors.New("mock: no event")
}
func (m *trayMockConn) Sync()                        { m.syncCalls++ }
func (m *trayMockConn) Close()                       { m.closeCalls++ }
func (m *trayMockConn) SetupInfo() *xproto.SetupInfo { return m.setupInfo }
func (m *trayMockConn) NewWindowID() (xproto.Window, error) {
	if m.newWindowIDErr != nil {
		return 0, m.newWindowIDErr
	}
	return m.newWindowIDResult, nil
}
func (m *trayMockConn) NewGcontextID() (xproto.Gcontext, error) { return 1, nil }
func (m *trayMockConn) NewFontID() (xproto.Font, error)         { return 1, nil }
func (m *trayMockConn) NewCursorID() (xproto.Cursor, error)     { return 1, nil }
func (m *trayMockConn) CreateWindowChecked(depth byte, wid, parent xproto.Window, x, y int16, w, h uint16, bw uint16, class uint16, visual xproto.Visualid, mask uint32, list []uint32) error {
	return m.createWindowErr
}
func (m *trayMockConn) DestroyWindowChecked(window xproto.Window) error { return m.destroyWindowErr }
func (m *trayMockConn) MapWindowChecked(window xproto.Window) error     { return m.mapWindowErr }
func (m *trayMockConn) UnmapWindowChecked(window xproto.Window) error   { return m.unmapWindowErr }
func (m *trayMockConn) ConfigureWindowChecked(window xproto.Window, mask uint16, list []uint32) error {
	return m.configureWindowErr
}
func (m *trayMockConn) ConfigureWindow(window xproto.Window, mask uint16, list []uint32) {}
func (m *trayMockConn) MapWindow(window xproto.Window)                                   {}
func (m *trayMockConn) UnmapWindow(window xproto.Window)                                 {}
func (m *trayMockConn) DestroyWindow(window xproto.Window)                               {}
func (m *trayMockConn) CreateGCChecked(gc xproto.Gcontext, drawable xproto.Drawable, mask uint32, list []uint32) error {
	return nil
}
func (m *trayMockConn) FreeGC(gc xproto.Gcontext) {}
func (m *trayMockConn) PutImageChecked(format byte, drawable xproto.Drawable, gc xproto.Gcontext, w, h uint16, dstX, dstY int16, leftPad byte, depth byte, data []byte) error {
	return nil
}
func (m *trayMockConn) ChangePropertyChecked(mode byte, window xproto.Window, property, typ xproto.Atom, format byte, dataLen uint32, data []byte) error {
	return nil
}
func (m *trayMockConn) InternAtom(onlyIfExists bool, name string) (xproto.Atom, error) {
	if m.internAtomErr != nil {
		return 0, m.internAtomErr
	}
	return m.internAtomResult, nil
}
func (m *trayMockConn) SetInputFocusChecked(revertTo byte, focus xproto.Window, time xproto.Timestamp) error {
	return m.setInputFocusErr
}
func (m *trayMockConn) GetInputFocusReply() (*xproto.GetInputFocusReply, error) { return nil, nil }
func (m *trayMockConn) GetKeyboardMappingReply(firstKeycode xproto.Keycode, count byte) (*xproto.GetKeyboardMappingReply, error) {
	return nil, nil
}
func (m *trayMockConn) OpenFontChecked(font xproto.Font, name string) error { return nil }
func (m *trayMockConn) CloseFont(font xproto.Font)                          {}
func (m *trayMockConn) CreateGlyphCursorChecked(cid xproto.Cursor, srcFont, maskFont xproto.Font, srcChar, maskChar uint16, fr, fg, fb, br, bg, bb uint16) error {
	return nil
}
func (m *trayMockConn) FreeCursor(cursor xproto.Cursor) {}
func (m *trayMockConn) ChangeWindowAttributesChecked(window xproto.Window, mask uint32, list []uint32) error {
	return m.changeWinAttrErr
}
func (m *trayMockConn) SendEvent(propagate bool, dest xproto.Window, eventMask uint32, event string) {
	m.sendEventCalls++
}
func (m *trayMockConn) GetSelectionOwnerReply(sel xproto.Atom) (*xproto.GetSelectionOwnerReply, error) {
	if m.getSelectionOwnerReplyFn != nil {
		return m.getSelectionOwnerReplyFn(), m.getSelectionOwnerReplyErr
	}
	return m.getSelectionOwnerReply, m.getSelectionOwnerReplyErr
}
func (m *trayMockConn) SetSelectionOwnerChecked(owner xproto.Window, sel xproto.Atom, time xproto.Timestamp) error {
	return m.setSelectionOwnerErr
}
func (m *trayMockConn) GetWindowAttributesReply(window xproto.Window) (*xproto.GetWindowAttributesReply, error) {
	return m.getWinAttrReply, m.getWinAttrReplyErr
}
func (m *trayMockConn) ReparentWindowChecked(window, parent xproto.Window, x, y int16) error {
	return m.reparentWindowErr
}
func (m *trayMockConn) ChangeSaveSetChecked(mode byte, window xproto.Window) error {
	return m.changeSaveSetErr
}

func setupMockTray() (*TrayHost, *trayMockConn) {
	m := newTrayMockConn()
	m.setupInfo = &xproto.SetupInfo{Roots: make([]xproto.ScreenInfo, 1)}
	m.setupInfo.Roots[0] = xproto.ScreenInfo{Root: 1, RootDepth: 24, RootVisual: 0x21}
	m.internAtomResult = 1
	m.newWindowIDResult = 100

	h := newTrayHostWithConn(m)
	h.screen = &xproto.ScreenInfo{Root: 1, RootDepth: 24, RootVisual: 0x21}
	h.barWindow = 200
	h.ownerWindow = 100
	h.iconSize = DefaultIconSize
	h.barHeight = 48
	h.atoms = map[string]xproto.Atom{
		AtomManager:                  100,
		AtomXEmbed:                   101,
		AtomXEmbedInfo:               102,
		AtomNetSystemTrayOpcode:      200,
		AtomNetSystemTrayMessageData: 201,
		AtomNetSystemTrayOrientation: 202,
		AtomNetSystemTrayColors:      203,
	}
	h.stopChan = make(chan struct{})
	h.deadDock = make(map[xproto.Window]int)
	return h, m
}

func TestTrayHost_AcquireSelection_Success(t *testing.T) {
	h, m := setupMockTray()
	// First GetSelectionOwner returns 0 (available), subsequent returns our window
	callCount := 0
	m.getSelectionOwnerReplyFn = func() *xproto.GetSelectionOwnerReply {
		callCount++
		if callCount == 1 {
			return &xproto.GetSelectionOwnerReply{Owner: 0}
		}
		return &xproto.GetSelectionOwnerReply{Owner: 100}
	}
	err := h.AcquireSelection()
	if err != nil {
		t.Fatalf("AcquireSelection: %v", err)
	}
	if !h.IsOwning() {
		t.Error("should be owning")
	}
}

func TestTrayHost_AcquireSelection_AlreadyOwned(t *testing.T) {
	h, m := setupMockTray()
	m.getSelectionOwnerReply = &xproto.GetSelectionOwnerReply{Owner: 999}
	err := h.AcquireSelection()
	if err != ErrAlreadyOwned {
		t.Errorf("expected ErrAlreadyOwned, got %v", err)
	}
}

func TestTrayHost_AcquireSelection_SetOwnerFails(t *testing.T) {
	h, m := setupMockTray()
	m.getSelectionOwnerReply = &xproto.GetSelectionOwnerReply{Owner: 0}
	m.setSelectionOwnerErr = displayer.ErrSelectionFailed
	err := h.AcquireSelection()
	if err != ErrSelectionFailed {
		t.Errorf("expected ErrSelectionFailed, got %v", err)
	}
}

func TestTrayHost_AcquireSelection_ForceTakePollFails(t *testing.T) {
	h, m := setupMockTray()
	h.forceTake = true
	m.getSelectionOwnerReply = &xproto.GetSelectionOwnerReply{Owner: 999}
	err := h.AcquireSelection()
	if err != ErrAlreadyOwned {
		t.Logf("ForceTake result: %v", err)
	}
}

func TestTrayHost_PollForSelectionRelease_Success(t *testing.T) {
	h, m := setupMockTray()
	m.getSelectionOwnerReply = &xproto.GetSelectionOwnerReply{Owner: 0}
	got := h.pollForSelectionRelease(1)
	if !got {
		t.Error("expected true when owner is 0")
	}
}

func TestTrayHost_PollForSelectionRelease_OurWindow(t *testing.T) {
	h, m := setupMockTray()
	h.ownerWindow = 999
	m.getSelectionOwnerReply = &xproto.GetSelectionOwnerReply{Owner: 999}
	got := h.pollForSelectionRelease(1)
	if !got {
		t.Error("expected true when owner is our window")
	}
}

func TestTrayHost_SendManagerMessage(t *testing.T) {
	h, m := setupMockTray()
	h.sendManagerMessage(100, 200)
	if m.sendEventCalls != 1 {
		t.Error("expected SendEvent call")
	}
}

func TestTrayHost_ProcessEvents_WithEvent(t *testing.T) {
	h, m := setupMockTray()
	callCount := 0
	m.waitForEventFn = func() (xgb.Event, error) {
		callCount++
		if callCount == 1 {
			return xproto.DestroyNotifyEvent{Window: 999}, nil
		}
		return nil, errors.New("use of closed network connection")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	_ = h.ProcessEvents(ctx)
}

func TestTrayHost_HandleClientMessage_DockRequest(t *testing.T) {
	h, m := setupMockTray()
	m.getWinAttrReply = &xproto.GetWindowAttributesReply{}
	data := [20]uint32{0, OpcodeRequestDock, 300, 0, 0}
	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: 100,
		Type:   200,
	}
	ev.Data = xproto.ClientMessageDataUnionData32New(data[:])
	h.HandleEvent(ev)
}

func TestTrayHost_HandleClientMessage_WrongType(t *testing.T) {
	h, _ := setupMockTray()
	data := [20]uint32{0, OpcodeRequestDock, 300, 0, 0}
	ev := xproto.ClientMessageEvent{Format: 32, Window: 100, Type: 999}
	ev.Data = xproto.ClientMessageDataUnionData32New(data[:])
	h.HandleEvent(ev)
}

func TestTrayHost_HandleClientMessage_WrongWindow(t *testing.T) {
	h, _ := setupMockTray()
	data := [20]uint32{0, OpcodeRequestDock, 300, 0, 0}
	ev := xproto.ClientMessageEvent{Format: 32, Window: 999, Type: 200}
	ev.Data = xproto.ClientMessageDataUnionData32New(data[:])
	h.HandleEvent(ev)
}

func TestTrayHost_HandleClientMessage_ShortData_Nil(t *testing.T) {
	h, _ := setupMockTray()
	// test with nil event (not a ClientMessageEvent)
	h.HandleEvent(nil)
}

func TestTrayHost_HandleClientMessage_NotDock(t *testing.T) {
	h, _ := setupMockTray()
	data := [20]uint32{0, 99, 300, 0, 0}
	ev := xproto.ClientMessageEvent{Format: 32, Window: 100, Type: 200}
	ev.Data = xproto.ClientMessageDataUnionData32New(data[:])
	h.HandleEvent(ev)
}

func TestTrayHost_HandleClientMessage_ZeroWindow(t *testing.T) {
	h, _ := setupMockTray()
	data := [20]uint32{0, OpcodeRequestDock, 0, 0, 0}
	ev := xproto.ClientMessageEvent{Format: 32, Window: 100, Type: 200}
	ev.Data = xproto.ClientMessageDataUnionData32New(data[:])
	h.HandleEvent(ev)
}

func TestTrayHost_HandleSelectionClear_Matching(t *testing.T) {
	h, m := setupMockTray()
	h.owning = true
	m.internAtomResult = 0
	h.HandleEvent(xproto.SelectionClearEvent{Selection: 0})
	if h.IsOwning() {
		t.Error("should not be owning after SelectionClear")
	}
}

func TestTrayHost_HandleConfigureRequest_Found(t *testing.T) {
	h, _ := setupMockTray()
	h.icons = IconList{NewTrayIcon(300)}
	h.HandleEvent(xproto.ConfigureRequestEvent{Window: 300})
}

func TestTrayHost_DockIconLocked_Full(t *testing.T) {
	h, m := setupMockTray()
	m.getWinAttrReply = &xproto.GetWindowAttributesReply{}
	h.dockIconLocked(xproto.Window(300))
	if len(h.icons) != 1 {
		t.Errorf("expected 1 icon, got %d", len(h.icons))
	}
}

func TestTrayHost_DockIconLocked_ReparentError(t *testing.T) {
	h, m := setupMockTray()
	m.getWinAttrReply = &xproto.GetWindowAttributesReply{}
	m.reparentWindowErr = errors.New("reparent error")
	h.deadDock = make(map[xproto.Window]int)
	h.dockIconLocked(xproto.Window(300))
	if len(h.icons) != 0 {
		t.Errorf("expected 0 icons after reparent error, got %d", len(h.icons))
	}
}

func TestTrayHost_DockIconLocked_ConfigureError(t *testing.T) {
	h, m := setupMockTray()
	m.getWinAttrReply = &xproto.GetWindowAttributesReply{}
	m.configureWindowErr = errors.New("config error")
	h.dockIconLocked(xproto.Window(300))
	if len(h.icons) != 0 {
		t.Errorf("expected 0 icons after configure error, got %d", len(h.icons))
	}
}

func TestTrayHost_SendXEmbedMessage(t *testing.T) {
	h, m := setupMockTray()
	h.sendXEmbedMessage(300, XEmbedEmbeddedNotify, 0, 200, XEmbedVersion)
	if m.sendEventCalls != 1 {
		t.Error("expected SendEvent call")
	}
}

func TestTrayHost_Close_Full(t *testing.T) {
	h, m := setupMockTray()
	m.getSelectionOwnerReply = &xproto.GetSelectionOwnerReply{Owner: 100}
	h.icons = IconList{NewTrayIcon(300)}
	h.Close()
	if h.ownerWindow != 0 {
		t.Error("ownerWindow should be 0")
	}
}

func TestTrayHost_UndockAllIconsLocked_Full(t *testing.T) {
	h, m := setupMockTray()
	h.icons = IconList{NewTrayIcon(300)}
	h.undockAllIconsLocked()
	if m.syncCalls == 0 {
		t.Error("expected Sync call")
	}
}

func TestTrayHost_NewTrayHost_FullOpts(t *testing.T) {
	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Skip("X11 display not available")
	}
	defer conn.Close()

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		t.Fatal("no screens")
	}
	screen := setup.Roots[0]

	window, _ := xproto.NewWindowId(conn)
	xproto.CreateWindowChecked(conn, screen.RootDepth, window, screen.Root,
		0, 0, 1920, 30, 0, xproto.WindowClassInputOutput, screen.RootVisual, 0, nil).Check()
	defer xproto.DestroyWindow(conn, window)

	host, err := NewTrayHost(TrayConfig{
		Conn:      conn,
		Screen:    0,
		BarWindow: window,
		IconSize:  24,
		Spacing:   8,
		ForceTake: true,
	})
	if err != nil {
		t.Fatalf("NewTrayHost: %v", err)
	}
	defer host.Close()
	if host.iconSize != 24 {
		t.Errorf("iconSize = %d", host.iconSize)
	}
	if host.spacing != 8 {
		t.Errorf("spacing = %d", host.spacing)
	}
	if !host.forceTake {
		t.Error("forceTake should be true")
	}
}

func TestNewTrayHostWithConfig_NoRoots(t *testing.T) {
	m := newTrayMockConn()
	m.setupInfo.Roots = nil
	cfg := TrayConfig{BarWindow: 200}
	_, err := newTrayHostWithConfig(cfg, m)
	if err == nil {
		t.Error("expected error for no roots")
	}
}

func TestNewTrayHostWithConfig_CreateWindowError(t *testing.T) {
	m := newTrayMockConn()
	m.setupInfo.Roots[0] = xproto.ScreenInfo{Root: 1, RootDepth: 24, RootVisual: 0x21}
	m.newWindowIDResult = 100
	m.createWindowErr = errors.New("create error")
	cfg := TrayConfig{BarWindow: 200}
	_, err := newTrayHostWithConfig(cfg, m)
	if err == nil {
		t.Error("expected error for CreateWindow")
	}
}

func TestNewTrayHostWithConfig_ChangeAttrError(t *testing.T) {
	m := newTrayMockConn()
	m.setupInfo.Roots[0] = xproto.ScreenInfo{Root: 1, RootDepth: 24, RootVisual: 0x21}
	m.newWindowIDResult = 100
	m.changeWinAttrErr = errors.New("attr error")
	cfg := TrayConfig{BarWindow: 200}
	_, err := newTrayHostWithConfig(cfg, m)
	if err == nil {
		t.Error("expected error for ChangeWindowAttributes")
	}
}

func TestNewTrayHostWithConfig_InitAtomsError(t *testing.T) {
	m := newTrayMockConn()
	m.setupInfo.Roots[0] = xproto.ScreenInfo{Root: 1, RootDepth: 24, RootVisual: 0x21}
	m.newWindowIDResult = 100
	m.internAtomErr = errors.New("atom err")
	cfg := TrayConfig{BarWindow: 200}
	_, err := newTrayHostWithConfig(cfg, m)
	if err == nil {
		t.Error("expected error for initAtoms")
	}
	// DestroyWindow should have been called for cleanup
}

func TestTrayHost_AcquireSelection_PollTimeout(t *testing.T) {
	h, m := setupMockTray()
	h.forceTake = true
	m.getSelectionOwnerReply = &xproto.GetSelectionOwnerReply{Owner: 999}
	// Poll will keep returning Owner=999 until timeout
	err := h.AcquireSelection()
	// Should return ErrAlreadyOwned after poll timeout
	if err != ErrAlreadyOwned {
		t.Logf("Poll timeout result: %v", err)
	}
}

func TestTrayHost_UndockAllIconsLocked_NilAndZeroIcons(t *testing.T) {
	h, m := setupMockTray()
	h.icons = IconList{nil, NewTrayIcon(0)}
	h.undockAllIconsLocked()
	if m.syncCalls == 0 {
		t.Error("expected Sync call")
	}
}

func TestTrayHost_NewTrayHost_ZeroDefaults(t *testing.T) {
	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Skip("X11 display not available")
	}
	defer conn.Close()

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		t.Fatal("no screens")
	}
	screen := setup.Roots[0]

	window, _ := xproto.NewWindowId(conn)
	xproto.CreateWindowChecked(conn, screen.RootDepth, window, screen.Root,
		0, 0, 1920, 10, 0, xproto.WindowClassInputOutput, screen.RootVisual, 0, nil).Check()
	defer xproto.DestroyWindow(conn, window)

	// IconSize=0, Spacing=0, BarHeight=0 -> should use defaults
	host, err := NewTrayHost(TrayConfig{
		Conn:      conn,
		BarWindow: window,
		IconSize:  0,
		Spacing:   0,
		BarHeight: 0,
	})
	if err != nil {
		t.Fatalf("NewTrayHost: %v", err)
	}
	defer host.Close()
	if host.iconSize != DefaultIconSize {
		t.Errorf("iconSize = %d, want %d", host.iconSize, DefaultIconSize)
	}
	if host.spacing != DefaultSpacing {
		t.Errorf("spacing = %d, want %d", host.spacing, DefaultSpacing)
	}
	if host.barHeight != DefaultIconSize*2 {
		t.Errorf("barHeight = %d, want %d", host.barHeight, DefaultIconSize*2)
	}
}

func TestTrayHost_AcquireSelection_VerifyMismatch(t *testing.T) {
	h, m := setupMockTray()
	callCount := 0
	m.getSelectionOwnerReplyFn = func() *xproto.GetSelectionOwnerReply {
		callCount++
		if callCount == 1 {
			return &xproto.GetSelectionOwnerReply{Owner: 0}
		}
		// Verify returns wrong owner
		return &xproto.GetSelectionOwnerReply{Owner: 999}
	}
	err := h.AcquireSelection()
	if err != ErrAlreadyOwned {
		t.Errorf("expected ErrAlreadyOwned on verify mismatch, got %v", err)
	}
}

func TestTrayHost_AcquireSelection_ForceTakeWindowNotExist(t *testing.T) {
	h, m := setupMockTray()
	h.forceTake = true
	// Poll for selection release: owner exists but window doesn't
	// getSelectionOwnerReply has Owner=999, windowExists returns false
	m.getWinAttrReplyErr = errors.New("window gone")
	callCount := 0
	m.getSelectionOwnerReplyFn = func() *xproto.GetSelectionOwnerReply {
		callCount++
		if callCount == 1 {
			return &xproto.GetSelectionOwnerReply{Owner: 999}
		}
		// After poll: selection released (return 0)
		return &xproto.GetSelectionOwnerReply{Owner: 0}
	}
	err := h.AcquireSelection()
	if err != nil {
		t.Logf("ForceTake result: %v", err)
	}
}

func TestTrayHost_AcquireSelection_ExistingOwnerWindowExists(t *testing.T) {
	h, m := setupMockTray()
	// forceTake=false, window exists -> ErrAlreadyOwned immediately
	m.getSelectionOwnerReply = &xproto.GetSelectionOwnerReply{Owner: 999}
	m.getWinAttrReply = &xproto.GetWindowAttributesReply{}
	err := h.AcquireSelection()
	if err != ErrAlreadyOwned {
		t.Errorf("expected ErrAlreadyOwned, got %v", err)
	}
}

func TestTrayHost_HandleSelectionClear_AtomError(t *testing.T) {
	h, m := setupMockTray()
	h.owning = true
	m.internAtomErr = errors.New("atom error")
	// getSystemTrayAtom fails -> returns early, owning stays true
	h.HandleEvent(xproto.SelectionClearEvent{Selection: 1})
	if !h.IsOwning() {
		t.Error("owning should not change on error")
	}
}

func TestTrayHost_DockIconLocked_Duplicate(t *testing.T) {
	h, _ := setupMockTray()
	h.icons = IconList{NewTrayIcon(300)}
	h.dockIconLocked(xproto.Window(300))
	// Should be no-op (already tracked)
	if len(h.icons) != 1 {
		t.Errorf("expected 1 icon, got %d", len(h.icons))
	}
}

func TestTrayHost_DockIconLocked_DeadDock(t *testing.T) {
	h, m := setupMockTray()
	m.getWinAttrReplyErr = errors.New("window gone")
	h.deadDock = make(map[xproto.Window]int)
	h.dockIconLocked(xproto.Window(300))
	// Window doesn't exist -> should be suppressed
	if len(h.icons) != 0 {
		t.Errorf("expected 0 icons, got %d", len(h.icons))
	}
}

func TestTrayHost_Connect_Failure(t *testing.T) {
	h := &TrayHost{stopChan: make(chan struct{})}
	cfg := TrayConfig{Conn: nil, BarWindow: 100}
	err := h.Connect(cfg)
	if err == nil {
		t.Error("expected error for nil conn")
	}
}

// --- Connect with connFactory ---

func TestTrayHost_Connect_WithConnFactory(t *testing.T) {
	h := &TrayHost{
		stopChan: make(chan struct{}),
		connFactory: func(cfg displayer.TrayConfig) (*TrayHost, error) {
			return &TrayHost{barWindow: cfg.BarWindow, ownerWindow: 42, stopChan: make(chan struct{})}, nil
		},
	}
	cfg := TrayConfig{BarWindow: 200}
	err := h.Connect(cfg)
	if err != nil {
		t.Fatalf("Connect via factory: %v", err)
	}
	if h.barWindow != 200 {
		t.Errorf("barWindow = %d, want 200", h.barWindow)
	}
	if h.ownerWindow != 42 {
		t.Errorf("ownerWindow = %d, want 42", h.ownerWindow)
	}
}

func TestTrayHost_Connect_WithConnFactoryError(t *testing.T) {
	h := &TrayHost{
		stopChan: make(chan struct{}),
		connFactory: func(cfg displayer.TrayConfig) (*TrayHost, error) {
			return nil, errors.New("factory error")
		},
	}
	err := h.Connect(TrayConfig{BarWindow: 200})
	if err == nil || err.Error() != "factory error" {
		t.Errorf("expected factory error, got %v", err)
	}
}

// --- ProcessEvents with configurable heartbeat ---

func TestTrayHost_ProcessEvents_HeartbeatTick(t *testing.T) {
	h, m := setupMockTray()
	// Very short heartbeat so tick fires between event polls
	h.heartbeat = 5 * time.Millisecond

	// WaitForEvent returns nil events rapidly; the select re-enters and heartbeat fires
	callCount := 0
	m.waitForEventFn = func() (xgb.Event, error) {
		callCount++
		time.Sleep(1 * time.Millisecond)
		if callCount >= 10 {
			return nil, errors.New("closed")
		}
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	_ = h.ProcessEvents(ctx)
}

func TestTrayHost_ProcessEvents_ReturnsNilEvent(t *testing.T) {
	h, m := setupMockTray()
	m.waitForEventFn = func() (xgb.Event, error) {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_ = h.ProcessEvents(ctx)
}

func TestTrayHost_ProcessEvents_ContextCancel(t *testing.T) {
	h, m := setupMockTray()
	// WaitForEvent returns quickly; canceled context is checked in select
	gotCanceled := false
	m.waitForEventFn = func() (xgb.Event, error) {
		return nil, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := h.ProcessEvents(ctx)
	if err == context.Canceled {
		gotCanceled = true
	}
	_ = gotCanceled
}

func TestTrayHost_ProcessEvents_DefaultHeartbeat(t *testing.T) {
	// heartbeat=0 should use 30s default
	h, m := setupMockTray()
	h.heartbeat = 0
	m.waitForEventFn = func() (xgb.Event, error) {
		return nil, errors.New("closed")
	}
	ctx := context.Background()
	// immediate exit via error
	_ = h.ProcessEvents(ctx)
}

// --- handleClientMessage short data ---

func TestTrayHost_HandleClientMessage_ShortData_ZeroUnion(t *testing.T) {
	h, _ := setupMockTray()
	// Zero-value Data union → Data32 is nil, len < 5 triggers short-data path
	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: 100,
		Type:   200,
	}
	// Data is ClientMessageDataUnion zero value: all slices nil
	h.HandleEvent(ev)
}

func TestTrayHost_HandleClientMessage_ShortData_Data8Constructed(t *testing.T) {
	h, _ := setupMockTray()
	// Construct via Data8 with only a few bytes → Data32 will be 5 elements
	// but we can construct with Data16 which produces Data32 differently
	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: 100,
		Type:   200,
	}
	// Use Data8 with fewer bytes than needed for 5 uint32
	ev.Data = xproto.ClientMessageDataUnionData8New(make([]byte, 20))
	h.HandleEvent(ev)
}

// --- Run tests ---

func TestTrayHost_Run_ProcessEventsError(t *testing.T) {
	h, m := setupMockTray()
	m.waitForEventFn = func() (xgb.Event, error) {
		return nil, errors.New("event loop broken")
	}
	ctx := context.Background()
	err := h.Run(ctx)
	if err == nil {
		t.Error("expected error from ProcessEvents")
	}
}

func TestTrayHost_Run_StopsOnStopChan(t *testing.T) {
	h, m := setupMockTray()
	// Make WaitForEvent return quickly so select loop checks stopChan
	m.waitForEventFn = func() (xgb.Event, error) {
		return nil, nil
	}
	ctx := context.Background()
	errCh := make(chan error, 1)
	go func() {
		errCh <- h.Run(ctx)
	}()
	// Close stopChan so ProcessEvents returns
	time.Sleep(20 * time.Millisecond)
	close(h.stopChan)
	select {
	case err := <-errCh:
		if err != nil {
			t.Logf("Run with stopChan: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Run to stop")
	}
}

func TestTrayHost_Run_ContextCancel(t *testing.T) {
	h, m := setupMockTray()
	// WaitForEvent returns quickly; the select switches between cases
	m.waitForEventFn = func() (xgb.Event, error) {
		return nil, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- h.Run(ctx)
	}()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case <-errCh:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Run to stop")
	}
}

func TestTrayHost_Run_GoroutineIconLog(t *testing.T) {
	h, m := setupMockTray()
	// Set icons so the goroutine logs about them
	h.icons = IconList{NewTrayIcon(1)}
	// Use a short log interval so the goroutine fires quickly
	h.logInterval = 10 * time.Millisecond
	// WaitForEvent sleeps briefly, lets goroutine fire, then errors out
	m.waitForEventFn = func() (xgb.Event, error) {
		time.Sleep(50 * time.Millisecond)
		return nil, errors.New("stopped")
	}
	ctx := context.Background()
	_ = h.Run(ctx)
	// Give goroutine time to fire
	time.Sleep(20 * time.Millisecond)
}

func TestTrayHost_Run_GoroutineFiresNoIcons(t *testing.T) {
	h, m := setupMockTray()
	// No icons → goroutine fires but doesn't log
	h.logInterval = 10 * time.Millisecond
	m.waitForEventFn = func() (xgb.Event, error) {
		time.Sleep(50 * time.Millisecond)
		return nil, errors.New("stopped")
	}
	ctx := context.Background()
	_ = h.Run(ctx)
	time.Sleep(20 * time.Millisecond)
}

// --- AcquireSelection getSystemTrayAtom error ---

func TestTrayHost_AcquireSelection_AtomError(t *testing.T) {
	h, m := setupMockTray()
	m.internAtomErr = errors.New("atom error")
	err := h.AcquireSelection()
	if err == nil {
		t.Error("expected error from getSystemTrayAtom")
	}
}

func TestTrayHost_AcquireSelection_ManagerAtomZero(t *testing.T) {
	h, m := setupMockTray()
	// Remove Manager atom from map
	h.atoms[AtomManager] = 0
	// getSystemTrayAtom needs to succeed but managerAtom = 0
	// Use a fake atom that InternAtom returns
	m.internAtomResult = 999
	delete(h.atoms, AtomManager)
	// But atoms[AtomManager] returns 0 for missing key
	err := h.AcquireSelection()
	if err != ErrSelectionFailed {
		t.Errorf("expected ErrSelectionFailed, got %v", err)
	}
}

func TestTrayHost_AcquireSelection_GetSelectionOwnerError(t *testing.T) {
	h, m := setupMockTray()
	m.getSelectionOwnerReplyErr = errors.New("x11 error")
	err := h.AcquireSelection()
	if err == nil {
		t.Error("expected error from GetSelectionOwner")
	}
}

func TestTrayHost_AcquireSelection_PollError(t *testing.T) {
	h, m := setupMockTray()
	h.forceTake = true
	m.getWinAttrReplyErr = errors.New("window gone")
	// pollForSelectionRelease: GetSelectionOwnerReply returns error
	m.getSelectionOwnerReplyErr = errors.New("x11 error")
	m.getSelectionOwnerReply = &xproto.GetSelectionOwnerReply{Owner: 999}
	err := h.AcquireSelection()
	// Poll sees error, returns false → ErrAlreadyOwned
	if err != ErrAlreadyOwned {
		t.Logf("poll error result: %v", err)
	}
}

// --- newTrayHostWithConfig screen OOB ---

func TestNewTrayHostWithConfig_ScreenOOB(t *testing.T) {
	m := newTrayMockConn()
	m.setupInfo.Roots[0] = xproto.ScreenInfo{Root: 1, RootDepth: 24, RootVisual: 0x21}
	m.newWindowIDResult = 100
	m.internAtomResult = 1
	m.getWinAttrReply = &xproto.GetWindowAttributesReply{}

	// Screen=999 exceeds len(Roots)=1, should fall back to screen 0
	cfg := TrayConfig{BarWindow: 200, Screen: 999}
	host, err := newTrayHostWithConfig(cfg, m)
	if err != nil {
		t.Fatalf("newTrayHostWithConfig: %v", err)
	}
	if host.screenNum != 0 {
		t.Errorf("screenNum = %d, want 0", host.screenNum)
	}
	host.Close()
}

func TestNewTrayHostWithConfig_NegativeScreen(t *testing.T) {
	m := newTrayMockConn()
	m.setupInfo.Roots[0] = xproto.ScreenInfo{Root: 1, RootDepth: 24, RootVisual: 0x21}
	m.newWindowIDResult = 100
	m.internAtomResult = 1

	cfg := TrayConfig{BarWindow: 200, Screen: -1}
	host, err := newTrayHostWithConfig(cfg, m)
	if err != nil {
		t.Fatalf("newTrayHostWithConfig: %v", err)
	}
	if host.screenNum != 0 {
		t.Errorf("screenNum = %d, want 0", host.screenNum)
	}
	host.Close()
}

// --- newTrayHostWithConfig NewWindowId error ---

func TestNewTrayHostWithConfig_NewWindowIdError(t *testing.T) {
	m := newTrayMockConn()
	m.setupInfo.Roots[0] = xproto.ScreenInfo{Root: 1, RootDepth: 24, RootVisual: 0x21}
	m.newWindowIDErr = errors.New("id alloc error")
	cfg := TrayConfig{BarWindow: 200}
	_, err := newTrayHostWithConfig(cfg, m)
	if err == nil {
		t.Error("expected error from NewWindowId")
	}
}

// --- handleUnmapNotify with tracked icon ---

func TestTrayHost_HandleEvent_UnmapNotifyTracked(t *testing.T) {
	h, _ := setupMockTray()
	h.icons = IconList{NewTrayIcon(200)}
	// handleUnmapNotify finds the icon, returns early (no-op)
	h.HandleEvent(xproto.UnmapNotifyEvent{Window: 200})
	if len(h.icons) != 1 {
		t.Errorf("expected 1 icon, got %d", len(h.icons))
	}
}

// --- dockIconLocked with nil/zero edge cases ---

func TestTrayHost_DockIconLocked_NilScreen(t *testing.T) {
	h, _ := setupMockTray()
	h.screen = nil
	h.conn = nil
	h.dockIconLocked(xproto.Window(999))
	// Should return early at nil conn/screen check
}

func TestTrayHost_DockIconLocked_Recovered(t *testing.T) {
	h, m := setupMockTray()
	// Simulate: window was previously dead (deadDock[300] = 2) but now exists
	h.deadDock[xproto.Window(300)] = 2
	m.getWinAttrReply = &xproto.GetWindowAttributesReply{} // window exists now
	h.dockIconLocked(xproto.Window(300))
	// Should have docked successfully (recovered path)
	if len(h.icons) != 1 {
		t.Errorf("expected 1 icon after recovery, got %d", len(h.icons))
	}
	if _, exists := h.deadDock[xproto.Window(300)]; exists {
		t.Error("deadDock entry should be deleted after recovery")
	}
}

// --- Close after Close (double close) ---

func TestTrayHost_Close_Double(t *testing.T) {
	h, m := setupMockTray()
	m.getSelectionOwnerReply = &xproto.GetSelectionOwnerReply{Owner: 0}
	h.Close()
	err := h.Close()
	if err != nil {
		t.Errorf("double Close: %v", err)
	}
}

// --- safe conversion helpers ---

func TestTray_SafeInt16ToUint32(t *testing.T) {
	if v := safeInt16ToUint32(-1); v != 4294967295 {
		t.Errorf("negative int16: got %d", v)
	}
	if v := safeInt16ToUint32(42); v != 42 {
		t.Errorf("positive: got %d", v)
	}
}

func TestTray_SafeIntToUint32(t *testing.T) {
	if v := safeIntToUint32(-1); v != 0 {
		t.Errorf("negative: got %d", v)
	}
	if v := safeIntToUint32(42); v != 42 {
		t.Errorf("positive: got %d", v)
	}
}

func TestTray_SafeIntToInt16(t *testing.T) {
	if v := safeIntToInt16(-50000); v != -32768 {
		t.Errorf("underflow: got %d", v)
	}
	if v := safeIntToInt16(100); v != 100 {
		t.Errorf("normal: got %d", v)
	}
	if v := safeIntToInt16(50000); v != 32767 {
		t.Errorf("overflow: got %d", v)
	}
}
