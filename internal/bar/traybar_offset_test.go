package bar

import (
	"context"
	"testing"

	module "my_bar/internal/bar/bar_components"
)

type trayOffsetCaptureModule struct {
	offset int
	called bool
}

func (m *trayOffsetCaptureModule) Render(ctx context.Context) (*module.RenderTree, error) {
	return nil, nil
}

func (m *trayOffsetCaptureModule) Start(ctx context.Context, host module.ModuleHost) error {
	return nil
}

func (m *trayOffsetCaptureModule) Stop() error {
	return nil
}

func (m *trayOffsetCaptureModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	return false
}

func (m *trayOffsetCaptureModule) SetXOffset(offset int) {
	m.offset = offset
	m.called = true
}

func TestApplyTraybarXOffset_SetsOffsetForTraybarModule(t *testing.T) {
	trayModule := &trayOffsetCaptureModule{}
	nonTrayModule := &trayOffsetCaptureModule{}

	b := &Bar{
		modules:    []module.Module{nonTrayModule, trayModule},
		moduleKeys: []string{"cpu", "traybar"},
	}

	units := []module.LayoutUnit{
		{Name: "cpu", XOffset: 200},
		{Name: "traybar", XOffset: 1450},
	}

	b.applyTraybarXOffset(units)

	if !trayModule.called {
		t.Fatal("expected traybar module SetXOffset to be called")
	}
	if trayModule.offset != 1450 {
		t.Fatalf("expected traybar x offset 1450, got %d", trayModule.offset)
	}
	if nonTrayModule.called {
		t.Fatal("expected non-tray module SetXOffset not to be called")
	}
}

func TestApplyTraybarXOffset_NoTrayLayoutNoop(t *testing.T) {
	trayModule := &trayOffsetCaptureModule{}
	b := &Bar{
		modules:    []module.Module{trayModule},
		moduleKeys: []string{"traybar"},
	}

	b.applyTraybarXOffset([]module.LayoutUnit{{Name: "cpu", XOffset: 100}})

	if trayModule.called {
		t.Fatal("expected SetXOffset not to be called when traybar layout is absent")
	}
}
