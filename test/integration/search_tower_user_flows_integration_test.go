//go:build integration && !wayland

package integration

import (
	"testing"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/jezek/xgb/xtest"
	"ui_toolkit_root/test/launcherflows"
)

func TestSearchTowerX11CachedStartup(t *testing.T) { launcherflows.Run(t, x11FlowDriver(), "cached") }

func TestSearchTowerX11TypingAfterRefresh(t *testing.T) {
	launcherflows.Run(t, x11FlowDriver(), "refreshed")
}

func TestSearchTowerX11Filter(t *testing.T) { launcherflows.Run(t, x11FlowDriver(), "filter") }
func TestSearchTowerX11Escape(t *testing.T) { launcherflows.Run(t, x11FlowDriver(), "escape") }
func TestSearchTowerX11Tab(t *testing.T)    { launcherflows.Run(t, x11FlowDriver(), "tab") }
func TestSearchTowerX11Enter(t *testing.T)  { launcherflows.Run(t, x11FlowDriver(), "enter") }

func assertLauncherX11Closed(t *testing.T, window uint32) {
	t.Helper()
	connection, err := xgb.NewConn()
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	_, err = xproto.GetWindowAttributes(connection, xproto.Window(window)).Reply()
	if _, ok := err.(xproto.WindowError); !ok {
		t.Fatalf("launcher window still exists or unexpected X11 failure: %v", err)
	}
}

func x11FlowDriver() launcherflows.Driver {
	return launcherflows.Driver{Backend: "x11", AssertClosed: assertLauncherX11Closed, Key: func(t *testing.T, window uint32, key string) {
		t.Helper()
		connection, err := xgb.NewConn()
		if err != nil {
			t.Fatal(err)
		}
		defer connection.Close()
		if err := xtest.Init(connection); err != nil {
			t.Fatal(err)
		}
		if window == 0 {
			t.Fatal("launcher did not expose its native X11 window")
		}
		if err := xproto.SetInputFocusChecked(connection, xproto.InputFocusPointerRoot, xproto.Window(window), xproto.TimeCurrentTime).Check(); err != nil {
			t.Fatal(err)
		}
		symbols := map[string]uint32{"Escape": 0xff1b, "Tab": 0xff09, "Return": 0xff0d, "BackSpace": 0xff08}
		symbol, ok := symbols[key]
		if !ok {
			symbol = uint32([]rune(key)[0])
		}
		setup := xproto.Setup(connection)
		mapping, err := xproto.GetKeyboardMapping(connection, setup.MinKeycode, byte(setup.MaxKeycode-setup.MinKeycode+1)).Reply()
		if err != nil {
			t.Fatal(err)
		}
		var code xproto.Keycode
		for index, value := range mapping.Keysyms {
			if uint32(value) == symbol {
				code = setup.MinKeycode + xproto.Keycode(index/int(mapping.KeysymsPerKeycode))
				break
			}
		}
		if code == 0 {
			t.Fatalf("keysym %x not mapped", symbol)
		}
		for _, event := range []byte{xproto.KeyPress, xproto.KeyRelease} {
			if err := xtest.FakeInputChecked(connection, event, byte(code), 0, 0, 0, 0, 0).Check(); err != nil {
				t.Fatal(err)
			}
		}
	}}
}
