package core

import (
	"context"
	"sync/atomic"
	"testing"

	"toolkit/flex"
	"toolkit/layout"
	"toolkit/signal"
	"toolkit/ui"
)

type runLifecycleApp struct {
	child *runLifecycleChild
}

func (a *runLifecycleApp) NodeIdentity() string          { return "run-lifecycle" }
func (a *runLifecycleApp) DefaultSize() (string, string) { return "20px", "20px" }
func (a *runLifecycleApp) Close() error                  { return nil }
func (a *runLifecycleApp) Render(flex.Rect) *ui.Node {
	return ui.Col([]ui.Option{ui.ItemWidth(20), ui.ItemHeight(20)}, ui.Child(a.child))
}

type runLifecycleChild struct {
	tick     *signal.Signal[int]
	mounts   atomic.Int32
	unmounts atomic.Int32
}

func (c *runLifecycleChild) Mount(context.Context) error {
	c.mounts.Add(1)
	return nil
}

func (c *runLifecycleChild) Unmount() error {
	c.unmounts.Add(1)
	return nil
}

func (c *runLifecycleChild) Render(ui.ComponentProps) *ui.Node {
	_ = c.tick.Get()
	return ui.Rect(ui.ItemWidth(10), ui.ItemHeight(10))
}

func TestRunStateReusesMountScopeAcrossDirtyFrames(t *testing.T) {
	clk := &fakeClock{}
	rt := NewRuntime(clk, 0)
	child := &runLifecycleChild{tick: signal.New(0)}
	app := &runLifecycleApp{child: child}
	driver := &mockFrameDriver{}

	state := &runState{
		rt:         rt,
		tracker:    signal.NewTracker(func() { rt.MarkDirty() }),
		pipeline:   NewEventPipeline(),
		renderFn:   func(int, int, []layout.DrawOp, bool) error { return nil },
		mountScope: ui.NewMountScope(),
	}

	rt.MarkDirty()
	if !rt.BeginFrame() {
		t.Fatal("expected first frame")
	}
	state.processFrame(driver, app, clk, context.Background())

	child.tick.Set(1)
	if !rt.BeginFrame() {
		t.Fatal("expected signal-driven second frame")
	}
	state.processFrame(driver, app, clk, context.Background())

	if got := child.mounts.Load(); got != 1 {
		t.Fatalf("mounts = %d, want 1", got)
	}
	if err := state.mountScope.UnmountAll(); err != nil {
		t.Fatalf("UnmountAll: %v", err)
	}
	if got := child.unmounts.Load(); got != 1 {
		t.Fatalf("unmounts = %d, want 1", got)
	}
}

func TestCloseDriverAndAppClosesAppBeforeDriver(t *testing.T) {
	var order []string
	app := &closeOrderApp{onClose: func() { order = append(order, "app") }}
	driver := &closeOrderDriver{onClose: func() { order = append(order, "driver") }}

	closeDriverAndApp(driver, app)

	if len(order) != 2 || order[0] != "app" || order[1] != "driver" {
		t.Fatalf("close order = %#v, want [app driver]", order)
	}
}

type closeOrderApp struct {
	onClose func()
}

func (a *closeOrderApp) NodeIdentity() string          { return "close-order" }
func (a *closeOrderApp) DefaultSize() (string, string) { return "20px", "20px" }
func (a *closeOrderApp) Render(flex.Rect) *ui.Node     { return ui.View(nil) }
func (a *closeOrderApp) Close() error {
	a.onClose()
	return nil
}

type closeOrderDriver struct {
	onClose func()
}

func (d *closeOrderDriver) Init(WindowConfig) error                 { return nil }
func (d *closeOrderDriver) Poll() ([]Event, error)                  { return nil, nil }
func (d *closeOrderDriver) Present() error                          { return nil }
func (d *closeOrderDriver) Size() (int, int)                        { return 20, 20 }
func (d *closeOrderDriver) SetCursor(CursorShape) error             { return nil }
func (d *closeOrderDriver) Clipboard() Clipboard                    { return nil }
func (d *closeOrderDriver) CreateImage(ImageData) (ImageRef, error) { return closeOrderImage{}, nil }
func (d *closeOrderDriver) Diagnostics() Metrics                    { return Metrics{} }
func (d *closeOrderDriver) Chan() <-chan Event                      { return nil }
func (d *closeOrderDriver) Close() error {
	d.onClose()
	return nil
}

type closeOrderImage struct{}

func (closeOrderImage) Size() (int, int) { return 0, 0 }
func (closeOrderImage) Release()         {}

// closeEventDriver is a Driver stub whose Poll returns a fixed event
// batch, used to verify the run loop's default close behaviour.
type closeEventDriver struct {
	events []Event
}

func (d *closeEventDriver) Init(WindowConfig) error                 { return nil }
func (d *closeEventDriver) Poll() ([]Event, error)                  { return d.events, nil }
func (d *closeEventDriver) Present() error                          { return nil }
func (d *closeEventDriver) Size() (int, int)                        { return 20, 20 }
func (d *closeEventDriver) SetCursor(CursorShape) error             { return nil }
func (d *closeEventDriver) Clipboard() Clipboard                    { return nil }
func (d *closeEventDriver) CreateImage(ImageData) (ImageRef, error) { return closeOrderImage{}, nil }
func (d *closeEventDriver) Diagnostics() Metrics                    { return Metrics{} }
func (d *closeEventDriver) Chan() <-chan Event                      { return nil }
func (d *closeEventDriver) Close() error                            { return nil }

// TestHandleTickExitsOnCloseEvent verifies that a platform close
// request (WM close button / Alt+F4 / WM_DELETE_WINDOW) stops the run
// loop without requiring the app to bind OnClose. This is the default
// quit behaviour that lets every app exit like a normal X11 app.
func TestHandleTickExitsOnCloseEvent(t *testing.T) {
	clk := &fakeClock{}
	rt := NewRuntime(clk, 0)
	app := &runLifecycleApp{child: &runLifecycleChild{tick: signal.New(0)}}
	driver := &closeEventDriver{events: []Event{{Type: EventClose}}}

	state := &runState{
		rt:       rt,
		tracker:  signal.NewTracker(func() { rt.MarkDirty() }),
		pipeline: NewEventPipeline(),
		renderFn: func(int, int, []layout.DrawOp, bool) error { return nil },
	}

	if state.handleTick(driver, app, clk, context.Background()) {
		t.Fatal("handleTick should stop the run loop on an EventClose")
	}
}
