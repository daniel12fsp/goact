package framework

import (
	"context"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	headlessdriver "toolkit/adapter/headless"
	"toolkit/core"
	"toolkit/flex"
	renderhless "toolkit/renderer/headless"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/ui"
)

type asyncSnapshotApp struct {
	comp *asyncSnapshotComponent
}

func newAsyncSnapshotApp() *asyncSnapshotApp {
	return &asyncSnapshotApp{comp: &asyncSnapshotComponent{loaded: signal.New(false)}}
}

func (a *asyncSnapshotApp) DefaultSize() (string, string) { return "4px", "4px" }
func (a *asyncSnapshotApp) NodeIdentity() string          { return "async-snapshot-app" }
func (a *asyncSnapshotApp) HandleEvent(core.Event)        {}
func (a *asyncSnapshotApp) Close() error                  { return nil }
func (a *asyncSnapshotApp) Render(flex.Rect) *ui.Node {
	return ui.Col([]ui.Option{ui.ItemWidth(4), ui.ItemHeight(4)}, a.comp)
}

type asyncSnapshotComponent struct {
	loaded   *signal.Signal[bool]
	mounts   atomic.Int32
	unmounts atomic.Int32
}

func (c *asyncSnapshotComponent) IsNodeChild() {}

func (c *asyncSnapshotComponent) Mount(ctx context.Context) error {
	c.mounts.Add(1)
	go func() {
		select {
		case <-time.After(10 * time.Millisecond):
			c.loaded.Set(true)
		case <-ctx.Done():
		}
	}()
	return nil
}

func (c *asyncSnapshotComponent) Unmount() error {
	c.unmounts.Add(1)
	return nil
}
func (c *asyncSnapshotComponent) Render(ui.ComponentProps) *ui.Node {
	color := ui.RGB(255, 0, 0)
	if c.loaded.Get() {
		color = ui.RGB(0, 255, 0)
	}
	return ui.Rect(
		ui.ItemWidth(4),
		ui.ItemHeight(4),
		ui.WithStyle(ui.NewStyle(ui.Background(color))),
	)
}

func TestSnapshotWaitsForAsyncMountedSignal(t *testing.T) {
	driver := headlessdriver.NewDriver(4, 4)
	if err := driver.Init(core.WindowConfig{Width: 4, Height: 4}); err != nil {
		t.Fatalf("driver init: %v", err)
	}

	out := filepath.Join(t.TempDir(), "snapshot.png")
	rast := renderhless.NewRasterizer(styles.DefaultRegistry(), nil)
	app := newAsyncSnapshotApp()
	if err := snapshot(app, driver, rast, LaunchOpts{Snapshot: out}, nil); err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if got := app.comp.mounts.Load(); got != 1 {
		t.Fatalf("snapshot mounts = %d, want 1", got)
	}
	if got := app.comp.unmounts.Load(); got != 1 {
		t.Fatalf("snapshot unmounts = %d, want 1", got)
	}

	pb, err := renderhless.LoadPNG(out)
	if err != nil {
		t.Fatalf("LoadPNG: %v", err)
	}
	idx := ((2 * pb.Width) + 2) * 4
	if got := pb.Pixels[idx : idx+4]; got[1] < 200 || got[0] > 50 || got[2] > 50 || got[3] < 200 {
		t.Fatalf("center pixel = rgba(%d,%d,%d,%d), want settled green", got[0], got[1], got[2], got[3])
	}
}
