// Package framework provides the shared entry-point wiring
// for all toolkit applications. Import and call Launch from main().
package framework

import (
	"context"
	"time"

	"toolkit/ferror"

	headlessdriver "toolkit/adapter/headless"
	x11driver "toolkit/adapter/x11"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/font"
	fontsystem "toolkit/font/system"
	toolkitimage "toolkit/image"
	"toolkit/layout"
	"toolkit/render"
	renderhless "toolkit/renderer/headless"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/ui"
)

// Launch bootstraps the platform driver, creates the rasterizer, and
// starts the main render loop. It blocks until the app exits or an
// error occurs.
//
// The app must be fully constructed (including service injection) before
// calling Launch. The opts parameter sets dimensions, FPS, mode, snapshot,
// and diagnostics. Zero/empty fields fall back to app.DefaultSize() and
// sensible defaults (X11 mode, 60 FPS).
func Launch(app core.AppDefinition, opts LaunchOpts) error {
	cfg, err := buildLaunchConfig(app, opts)
	if err != nil {
		return ferror.Errorf("framework", "Launch", "buildLaunchConfig", err)
	}

	driver, _, _, err := bootstrap(cfg, app)
	if err != nil {
		return ferror.Errorf("framework", "Launch", "bootstrap", err)
	}
	defer func() {
		if cerr := driver.Close(); cerr != nil {
			core.EmitError("driver close", cerr)
		}
	}()
	defer func() {
		if cerr := app.Close(); cerr != nil {
			core.EmitError("app close", cerr)
		}
	}()

	// Start tray service if configured.
	if opts.TrayService != nil {
		if wp, ok := driver.(interface{ WindowID() uintptr }); ok {
			if winID := wp.WindowID(); winID != 0 {
				if err := opts.TrayService.Start(winID); err != nil {
					core.EmitError("tray start", err)
				}
			}
		}
		defer func() {
			if err := opts.TrayService.Stop(); err != nil {
				core.EmitError("tray stop", err)
			}
		}()
	}

	fontProvider := resolveFontProvider()
	measurer := layout.NewFontMeasurer(fontProvider)
	rast := renderhless.NewRasterizer(styles.DefaultRegistry(), fontProvider)

	renderFrame := func(w, h int, ops []layout.DrawOp, cursorBlinkVisible bool) error {
		rast.SetCursorBlinkVisible(cursorBlinkVisible)
		buf := rast.Snapshot(w, h, ops)
		if d, ok := driver.(core.FrameBufferDrawer); ok {
			return d.DrawFrameBuffer(core.FrameBuffer{Width: w, Height: h, Pixels: buf.Pixels})
		}
		return ferror.Sentinel("framework", "Launch", "driver missing FrameBufferDrawer")
	}

	// Snapshot mode: render one frame, save PNG, return.
	if cfg.Snapshot {
		return snapshot(app, driver, rast, opts, measurer)
	}

	fps := cfg.TargetFPS
	if fps <= 0 {
		fps = 60
	}

	if opts.AssetDir != "" {
		toolkitimage.SetAssetBaseDir(opts.AssetDir)
	}

	exitCode := core.Run(driver, app, renderFrame, core.RunConfig{
		FPS:         fps,
		Diagnostics: opts.Diagnostics,
		ImageLoader: toolkitimage.NewLoader(toolkitimage.DefaultProvider()),
		Measurer:    measurer,
	})
	if exitCode != 0 {
		return ferror.ErrorfWith("framework", "Launch", nil, "exitCode=%d", exitCode)
	}
	return nil
}

// resolveFontProvider returns the system font provider when available,
// falling back to the bitmap provider.
func resolveFontProvider() font.Provider {
	sp := fontsystem.NewProvider()
	if len(sp.Available()) > 0 {
		return sp
	}
	return font.BitmapProvider()
}

// buildLaunchConfig builds a core.LaunchConfig from the app defaults
// and the user-supplied LaunchOpts.
func buildLaunchConfig(app core.AppDefinition, opts LaunchOpts) (core.LaunchConfig, error) {
	defW, defH := app.DefaultSize()

	widthStr := opts.Width
	if widthStr == "" {
		widthStr = defW
	}
	heightStr := opts.Height
	if heightStr == "" {
		heightStr = defH
	}

	cfg := core.LaunchConfig{
		Width:              core.ParseSizeExpr(widthStr, core.AxisWidth),
		Height:             core.ParseSizeExpr(heightStr, core.AxisHeight),
		TargetFPS:          opts.FPS,
		Snapshot:           opts.Snapshot != "",
		DiagnosticsEnabled: opts.Diagnostics,
	}

	if opts.Mode != "" {
		cfg.Mode = core.LaunchMode(opts.Mode)
	}

	if err := cfg.Validate(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// bootstrap selects and initialises the platform driver.
func bootstrap(cfg core.LaunchConfig, app core.AppDefinition) (core.Driver, int, int, error) {
	baseW, baseH := 1920, 1080
	wPx, hPx, err := cfg.ResolveLaunchSizes(baseW, baseH)
	if err != nil {
		return nil, 0, 0, err
	}

	// Resolve window placement from app (defaults to PlaceCentered).
	placement := core.PlaceCentered
	if wp, ok := app.(core.WindowPlacer); ok {
		placement = wp.WindowPlacement()
	}

	var driver core.Driver
	switch cfg.Mode {
	case core.ModeHeadless:
		driver = headlessdriver.NewDriver(wPx, hPx)
	default:
		d := x11driver.NewDriver()
		d.SetPlacement(placement)
		driver = d
	}

	wc := core.WindowConfig{Width: wPx, Height: hPx}
	if err := driver.Init(wc); err != nil {
		return nil, 0, 0, ferror.ErrorfWith("framework", "bootstrap", err, "w=%d h=%d", wc.Width, wc.Height)
	}

	return driver, wPx, hPx, nil
}

const (
	snapshotSettleTimeout = 2 * time.Second
	snapshotQuietPeriod   = 25 * time.Millisecond
)

// snapshot renders a settled frame, saves it to the configured PNG path,
// and closes the driver. Components are mounted during conversion; if mount
// triggers async signal changes, snapshot waits briefly and re-renders until
// the tree is quiet instead of capturing the initial loading frame.
func snapshot(app core.AppDefinition, driver core.Driver, rast *renderhless.Rasterizer, opts LaunchOpts, measurer layout.Measurer) error {
	w, h := driver.Size()
	if w <= 0 {
		w = 640
	}
	if h <= 0 {
		h = 480
	}
	vp := flex.Rect{Width: float64(w), Height: float64(h)}

	ctx := context.Background()
	imgLoader := toolkitimage.NewLoader(toolkitimage.DefaultProvider())
	dirtyCh := make(chan struct{}, 1)
	tracker := signal.NewTracker(func() {
		select {
		case dirtyCh <- struct{}{}:
		default:
		}
	})

	var treeRoot *render.RenderNode
	var mounted []ui.MountedComponent
	renderOnce := func() {
		tracker.Reset()
		tracker.Track(func() {
			node := app.Render(vp)
			if node.InstanceKey == "" {
				node.InstanceKey = ui.InstanceKey(app.NodeIdentity())
			}
			tree, m := ui.Convert(node, ctx, imgLoader, measurer)
			mounted = m
			treeRoot = &tree.Root
		})
	}

	renderOnce()
	waitForSnapshotQuiet(dirtyCh, renderOnce)
	defer unmountSnapshotComponents(mounted)

	positioned, _ := layout.LayoutNode(treeRoot, vp)
	ops := layout.BuildDrawOps(positioned)

	buf := rast.Snapshot(w, h, ops)

	// Push to driver for visibility.
	if d, ok := driver.(core.FrameBufferDrawer); ok {
		if err := d.DrawFrameBuffer(core.FrameBuffer{Width: w, Height: h, Pixels: buf.Pixels}); err != nil {
			core.EmitError("snapshot draw", err)
		}
	}
	if err := driver.Present(); err != nil {
		core.EmitError("snapshot present", err)
	}

	if err := renderhless.SavePNG(buf, opts.Snapshot); err != nil {
		return ferror.ErrorfWith("framework", "snapshot", err, "path=%q", opts.Snapshot)
	}
	return nil
}

func waitForSnapshotQuiet(dirtyCh <-chan struct{}, renderOnce func()) {
	deadline := time.NewTimer(snapshotSettleTimeout)
	quiet := time.NewTimer(snapshotQuietPeriod)
	defer deadline.Stop()
	defer quiet.Stop()

	for {
		select {
		case <-dirtyCh:
			renderOnce()
			resetTimer(quiet, snapshotQuietPeriod)
		case <-quiet.C:
			return
		case <-deadline.C:
			return
		}
	}
}

func resetTimer(t *time.Timer, d time.Duration) {
	if !t.Stop() {
		select {
		case <-t.C:
		default:
		}
	}
	t.Reset(d)
}

func unmountSnapshotComponents(mounted []ui.MountedComponent) {
	for i := len(mounted) - 1; i >= 0; i-- {
		if err := mounted[i].Unmount(); err != nil {
			core.EmitError("snapshot component unmount", err)
		}
	}
}
