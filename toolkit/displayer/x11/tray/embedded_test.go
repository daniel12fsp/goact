// Package x11 provides X11-based system tray (traybar) support.
package x11

import (
	"testing"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

func TestNewTrayHost_WithBarWindow(t *testing.T) {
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

	cfg := TrayConfig{
		Conn:      conn,
		Screen:    0,
		BarWindow: window,
		IconSize:  24,
	}

	host, err := NewTrayHost(cfg)
	if err != nil {
		t.Fatalf("NewTrayHost() error = %v", err)
	}

	if host == nil {
		t.Fatal("NewTrayHost() returned nil")
	}

	if host.barWindow != window {
		t.Errorf("barWindow = %d, want %d", host.barWindow, window)
	}

	if host.conn == nil {
		t.Error("X11 connection not set")
	}

	_ = host.Close()
}

func TestNewTrayHost_NilConnection(t *testing.T) {
	cfg := TrayConfig{
		Conn:      nil,
		BarWindow: 12345,
		IconSize:  24,
	}

	_, err := NewTrayHost(cfg)
	if err != ErrNoX11Connection {
		t.Errorf("NewTrayHost() error = %v, want %v", err, ErrNoX11Connection)
	}
}

func TestNewTrayHost_ZeroWindow(t *testing.T) {
	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Skip("X11 display not available")
	}
	defer conn.Close()

	cfg := TrayConfig{
		Conn:      conn,
		BarWindow: 0,
		IconSize:  24,
	}

	_, err = NewTrayHost(cfg)
	if err == nil {
		t.Error("NewTrayHost() should fail with zero window")
	}
}

func TestTrayHost_GetIconCount(t *testing.T) {
	host := &TrayHost{
		icons:    make(IconList, 0),
		iconSize: DefaultIconSize,
	}

	if count := host.GetIconCount(); count != 0 {
		t.Errorf("GetIconCount() = %d, want 0", count)
	}

	host.icons = append(host.icons, &TrayIcon{Window: 1})
	host.icons = append(host.icons, &TrayIcon{Window: 2})
	host.icons = append(host.icons, &TrayIcon{Window: 3})

	if count := host.GetIconCount(); count != 3 {
		t.Errorf("GetIconCount() = %d, want 3", count)
	}
}

func TestTrayHost_GetIconCount_Embedded(t *testing.T) {
	host := &TrayHost{
		icons:    make(IconList, 0),
		iconSize: DefaultIconSize,
	}

	icon1 := NewTrayIcon(1)
	icon1.SetEmbedded()
	host.icons = append(host.icons, icon1)

	icon2 := NewTrayIcon(2)
	icon2.SetEmbedded()
	host.icons = append(host.icons, icon2)

	icon3 := NewTrayIcon(3)
	host.icons = append(host.icons, icon3)

	if count := host.GetIconCount(); count != 3 {
		t.Errorf("GetIconCount() = %d, want 3", count)
	}
}

func TestTrayHost_SetXOffset(t *testing.T) {
	host := &TrayHost{
		icons:    make(IconList, 0),
		iconSize: DefaultIconSize,
	}

	host.SetXOffset(100)

	if host.xOffset != 100 {
		t.Errorf("xOffset = %d, want 100", host.xOffset)
	}
}

func TestTrayHost_CalculateIconPosition(t *testing.T) {
	host := &TrayHost{
		icons:     make(IconList, 0),
		iconSize:  24,
		barHeight: 48,
	}

	tests := []struct {
		name    string
		xOffset int
		index   int
		wantX   int16
		wantY   int16
	}{
		{"first_icon_zero_offset", 0, 0, 0, 12},
		{"second_icon_zero_offset", 0, 1, int16(24 + DefaultSpacing), 12},
		{"third_icon_zero_offset", 0, 2, int16((24 + DefaultSpacing) * 2), 12},
		{"first_icon_with_offset", 100, 0, 100, 12},
		{"second_icon_with_offset", 100, 1, int16(100 + 24 + DefaultSpacing), 12},
		{"large_offset", 500, 0, 500, 12},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host.xOffset = tt.xOffset
			x, y := host.calculateIconPosition(tt.index)
			if x != tt.wantX {
				t.Errorf("calculateIconPosition(%d) x = %d, want %d", tt.index, x, tt.wantX)
			}
			if y != tt.wantY {
				t.Errorf("calculateIconPosition(%d) y = %d, want %d", tt.index, y, tt.wantY)
			}
		})
	}
}

func TestTrayHost_NoSeparateWindow(t *testing.T) {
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

	cfg := TrayConfig{
		Conn:      conn,
		Screen:    0,
		BarWindow: window,
		IconSize:  24,
	}

	host, err := NewTrayHost(cfg)
	if err != nil {
		t.Fatalf("NewTrayHost() error = %v", err)
	}

	if host.barWindow == 0 {
		t.Error("barWindow should not be zero")
	}

	if host.barWindow != window {
		t.Errorf("barWindow = %d, want %d", host.barWindow, window)
	}

	_ = host.Close()
}

func TestTrayConfig_IconSizeDefault(t *testing.T) {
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

	cfg := TrayConfig{
		Conn:      conn,
		Screen:    0,
		BarWindow: window,
		IconSize:  0,
	}

	host, err := NewTrayHost(cfg)
	if err != nil {
		t.Fatalf("NewTrayHost() error = %v", err)
	}

	if host.iconSize != DefaultIconSize {
		t.Errorf("iconSize = %d, want %d", host.iconSize, DefaultIconSize)
	}

	_ = host.Close()
}

func TestTrayHost_InterfaceCompliance(t *testing.T) {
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

	cfg := TrayConfig{
		Conn:      conn,
		Screen:    0,
		BarWindow: window,
		IconSize:  24,
	}

	host, err := NewTrayHost(cfg)
	if err != nil {
		t.Fatalf("NewTrayHost() error = %v", err)
	}

	var _ Host = host

	_ = host.Close()
}
