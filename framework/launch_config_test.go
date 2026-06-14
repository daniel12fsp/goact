package framework

import (
	"testing"

	"toolkit/core"
	"toolkit/cursor"
	"toolkit/flex"
	"toolkit/ui"
)

type launchConfigTestApp struct {
	ctx core.LaunchContext
}

func (a *launchConfigTestApp) NodeIdentity() string          { return "launch-config-test" }
func (a *launchConfigTestApp) DefaultSize() (string, string) { return "10px", "10px" }
func (a *launchConfigTestApp) Render(flex.Rect) *ui.Node     { return ui.View(nil) }
func (a *launchConfigTestApp) Close() error                  { return nil }
func (a *launchConfigTestApp) ConfigureLaunch(ctx core.LaunchContext) error {
	a.ctx = ctx
	return nil
}
func (a *launchConfigTestApp) AssetDir() string { return "from-app" }

func TestConfigureLaunchReceivesResolvedContext(t *testing.T) {
	t.Parallel()
	app := &launchConfigTestApp{}
	cfg, err := buildLaunchConfig(app, LaunchOpts{Diagnostics: true, Mode: "headless", Snapshot: "out.png", FPS: 30})
	if err != nil {
		t.Fatalf("buildLaunchConfig: %v", err)
	}
	if err := configureLaunch(app, cfg); err != nil {
		t.Fatalf("configureLaunch: %v", err)
	}
	if !app.ctx.Diagnostics || app.ctx.Mode != core.ModeHeadless || !app.ctx.Snapshot || app.ctx.FPS != 30 {
		t.Fatalf("ctx = %+v", app.ctx)
	}
}

func TestResolveAppAssetDir(t *testing.T) {
	t.Parallel()
	app := &launchConfigTestApp{}
	if got := resolveAppAssetDir(app, LaunchOpts{}); got != "from-app" {
		t.Fatalf("asset dir = %q", got)
	}
	if got := resolveAppAssetDir(app, LaunchOpts{AssetDir: "from-opts"}); got != "from-opts" {
		t.Fatalf("asset dir override = %q", got)
	}
}

func TestCloseLaunchResourcesClosesAppBeforeDriver(t *testing.T) {
	var order []string
	app := &launchCloseOrderApp{onClose: func() { order = append(order, "app") }}
	driver := &launchCloseOrderDriver{onClose: func() { order = append(order, "driver") }}

	closeLaunchResources(driver, app)

	if len(order) != 2 || order[0] != "app" || order[1] != "driver" {
		t.Fatalf("close order = %#v, want [app driver]", order)
	}
}

type launchCloseOrderApp struct {
	onClose func()
}

func (a *launchCloseOrderApp) NodeIdentity() string          { return "launch-close-order" }
func (a *launchCloseOrderApp) DefaultSize() (string, string) { return "10px", "10px" }
func (a *launchCloseOrderApp) Render(flex.Rect) *ui.Node     { return ui.View(nil) }
func (a *launchCloseOrderApp) Close() error {
	a.onClose()
	return nil
}

type launchCloseOrderDriver struct {
	onClose func()
}

func (d *launchCloseOrderDriver) Init(core.WindowConfig) error { return nil }
func (d *launchCloseOrderDriver) Poll() ([]core.Event, error)  { return nil, nil }
func (d *launchCloseOrderDriver) Present() error               { return nil }
func (d *launchCloseOrderDriver) Size() (int, int)             { return 10, 10 }
func (d *launchCloseOrderDriver) SetCursor(cursor.Shape) error { return nil }
func (d *launchCloseOrderDriver) Clipboard() core.Clipboard    { return nil }
func (d *launchCloseOrderDriver) CreateImage(core.ImageData) (core.ImageRef, error) {
	return launchCloseOrderImage{}, nil
}
func (d *launchCloseOrderDriver) Diagnostics() core.Metrics { return core.Metrics{} }
func (d *launchCloseOrderDriver) Chan() <-chan core.Event   { return nil }
func (d *launchCloseOrderDriver) Close() error {
	d.onClose()
	return nil
}

type launchCloseOrderImage struct{}

func (launchCloseOrderImage) Size() (int, int) { return 0, 0 }
func (launchCloseOrderImage) Release()         {}
