package framework

import (
	"testing"

	"toolkit/core"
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
