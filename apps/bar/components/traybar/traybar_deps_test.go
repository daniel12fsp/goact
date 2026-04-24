package traybar

import (
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	module "bar/components"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

func TestBuildTrayHost_UsesInjectedX11Connector(t *testing.T) {
	origX11 := newTrayX11ConnFn
	defer func() { newTrayX11ConnFn = origX11 }()

	newTrayX11ConnFn = func(string) (*xgb.Conn, error) {
		return nil, errors.New("x11 down")
	}

	m := New().(*TraybarModule)
	host := fakeModuleHost{window: xproto.Window(1), barHeight: 30}

	trayHost, conn, err := m.buildTrayHost(host, 16, 4, false)
	if err == nil {
		t.Fatal("expected buildTrayHost to fail when connector fails")
	}
	if !strings.Contains(err.Error(), "x11 down") {
		t.Fatalf("unexpected error: %v", err)
	}
	if trayHost != nil || conn != nil {
		t.Fatal("expected nil trayHost/conn on connector failure")
	}
}

type fakeModuleHost struct {
	window    module.WindowHandle
	barHeight int
}

func (f fakeModuleHost) OpenConfig(string) (io.ReadCloser, error) {
	return nil, errors.New("not implemented")
}
func (f fakeModuleHost) Subscribe(...module.EventType) <-chan module.Event {
	return make(chan module.Event)
}
func (f fakeModuleHost) Schedule(time.Duration, func()) {}
func (f fakeModuleHost) GetWindow() module.WindowHandle { return f.window }
func (f fakeModuleHost) GetBarHeight() int              { return f.barHeight }
