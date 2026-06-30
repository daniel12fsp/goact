package framework

import (
	"testing"

	headlessdriver "toolkit/adapter/headless"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

type multiSurfaceCloseTestApp struct{}

func (multiSurfaceCloseTestApp) NodeIdentity() string { return "app" }
func (multiSurfaceCloseTestApp) DefaultSize() (string, string) {
	return "100px", "100px"
}
func (multiSurfaceCloseTestApp) Render(flex.Rect) *ui.Node { return ui.Col(nil) }
func (multiSurfaceCloseTestApp) Close() error              { return nil }
func (multiSurfaceCloseTestApp) SurfaceIDs() []string      { return []string{"popup"} }
func (multiSurfaceCloseTestApp) RenderSurface(string, flex.Rect) *ui.Node {
	return ui.Col([]ui.Option{ui.WithInstanceKey("surface-root")})
}
func (multiSurfaceCloseTestApp) SurfacePlacement(string) core.WindowPlacement {
	return core.PlaceFloatingCentered
}
func (multiSurfaceCloseTestApp) SurfaceSize(string) (string, string) { return "100px", "100px" }
func (multiSurfaceCloseTestApp) SurfaceGeometry(string) (int, int, int, int) {
	return 0, 0, 100, 100
}

func TestPollMultiSurfaceEventsRoutesCloseToSurfaceRoot(t *testing.T) {
	driver := headlessdriver.NewDriver(100, 100)
	if err := driver.Init(core.WindowConfig{Width: 100, Height: 100}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	driver.QueueEvent(core.Event{Type: core.EventClose})

	closed := false
	actionID := render.ActionID("test:close")
	pipeline := core.NewEventPipeline()
	pipeline.SetDriver(driver)
	pipeline.SetHandlerMap(render.HandlerMap{
		actionID: func(render.Event) { closed = true },
	})
	pipeline.UpdateTree([]core.HitResult{{
		Target: "surface-root",
		Region: layout.HitRegion{
			InstanceKey:  "surface-root",
			EventActions: map[string]render.ActionID{"close": actionID},
		},
	}})

	rt := core.NewRuntime(sysClock{}, 60)
	pollMultiSurfaceEvents(multiSurfaceCloseTestApp{}, rt, map[string]*surfaceWindow{
		"popup": {
			id:           "popup",
			driver:       driver,
			pipeline:     pipeline,
			lastW:        100,
			lastH:        100,
			rootIdentity: "surface-root",
		},
	})

	if !closed {
		t.Fatal("close event was not routed to surface root")
	}
}
