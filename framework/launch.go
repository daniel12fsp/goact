// Package framework provides the shared entry-point wiring
// for all toolkit applications. Import and call Launch from main().
package framework

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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

// Launch reads framework runtime options from GOACT_OPTIONS, bootstraps the
// platform driver, creates the rasterizer, and starts the main render loop. It
// blocks until the app exits or an error occurs.
func Launch(app core.AppDefinition) error {
	opts, err := optsFromEnv()
	if err != nil {
		return err
	}
	return LaunchWithOptions(app, opts)
}

// LaunchWithOptions bootstraps the platform driver with explicit options. It is
// intended for tests and embedding; command packages should use Launch or Main.
func LaunchWithOptions(app core.AppDefinition, opts LaunchOpts) error {
	if app == nil {
		return ferror.Sentinel("framework", "Launch", "nil app")
	}
	cfg, err := buildLaunchConfig(app, opts)
	if err != nil {
		return ferror.Errorf("framework", "Launch", "buildLaunchConfig", err)
	}
	if err := configureLaunch(app, cfg); err != nil {
		return ferror.Errorf("framework", "Launch", "configureLaunch", err)
	}

	if err := configureAssetDir(resolveAppAssetDir(app, opts)); err != nil {
		return ferror.Errorf("framework", "Launch", "configureAssetDir", err)
	}

	driver, _, _, err := bootstrap(cfg, app)
	if err != nil {
		return ferror.Errorf("framework", "Launch", "bootstrap", err)
	}

	// Notify app after driver init (e.g. for tray host lifecycle).
	if pi, ok := app.(core.AppPostInit); ok {
		if wp, ok2 := driver.(interface{ WindowID() uintptr }); ok2 {
			pi.OnDriverReady(wp.WindowID())
		}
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
		defer closeLaunchResources(driver, app)
		return snapshot(app, driver, rast, opts, measurer)
	}

	fps := cfg.TargetFPS
	if fps <= 0 {
		fps = 60
	}

	exitCode := core.Run(driver, app, renderFrame, core.RunConfig{
		FPS:         fps,
		Diagnostics: cfg.DiagnosticsEnabled,
		ImageLoader: toolkitimage.NewLoader(toolkitimage.DefaultProvider()),
		Measurer:    measurer,
	})
	if exitCode != 0 {
		return ferror.ErrorfWith("framework", "Launch", nil, "exitCode=%d", exitCode)
	}
	return nil
}

type assetDirProvider interface {
	AssetDir() string
}

func resolveAppAssetDir(app core.AppDefinition, opts LaunchOpts) string {
	if opts.AssetDir != "" {
		return opts.AssetDir
	}
	if p, ok := app.(assetDirProvider); ok {
		return p.AssetDir()
	}
	return ""
}

func configureLaunch(app core.AppDefinition, cfg core.LaunchConfig) error {
	lc, ok := app.(core.LaunchConfigurer)
	if !ok {
		return nil
	}
	fps := cfg.TargetFPS
	if fps <= 0 {
		fps = 60
	}
	mode := cfg.Mode
	if mode == "" {
		mode = core.ModeX11
	}
	return lc.ConfigureLaunch(core.LaunchContext{
		Diagnostics: cfg.DiagnosticsEnabled,
		Mode:        mode,
		Snapshot:    cfg.Snapshot,
		FPS:         fps,
	})
}

func closeLaunchResources(driver core.Driver, app core.AppDefinition) {
	if cerr := driver.Close(); cerr != nil {
		core.EmitError("driver close", cerr)
	}
	if cerr := app.Close(); cerr != nil {
		core.EmitError("app close", cerr)
	}
}

func configureAssetDir(assetDir string) error {
	resolved, err := resolveAssetDir(assetDir, executablePath())
	if err != nil {
		return err
	}
	if resolved != "" {
		toolkitimage.SetAssetBaseDir(resolved)
	}
	return nil
}

func executablePath() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return exe
}

func resolveAssetDir(assetDir, exePath string) (string, error) {
	if assetDir == "" {
		return "", nil
	}
	cleaned := filepath.Clean(assetDir)
	if filepath.IsAbs(cleaned) {
		if err := ensureAssetDir(cleaned); err != nil {
			return "", ferror.ErrorfWith("framework", "resolveAssetDir", err, "assetDir=%q", cleaned)
		}
		return cleaned, nil
	}

	cwdPath, cwdErr := filepath.Abs(cleaned)
	if cwdErr == nil {
		err := ensureAssetDir(cwdPath)
		if err == nil {
			return cwdPath, nil
		}
		cwdErr = err
	}

	exePathCandidate := ""
	var exeErr error
	if exePath != "" {
		exePathCandidate = filepath.Join(filepath.Dir(exePath), cleaned)
		err := ensureAssetDir(exePathCandidate)
		if err == nil {
			return exePathCandidate, nil
		}
		exeErr = err
	}

	cause := errors.Join(cwdErr, exeErr)
	if cause == nil {
		cause = os.ErrNotExist
	}
	return "", ferror.ErrorfWith("framework", "resolveAssetDir", cause,
		"assetDir=%q cwdPath=%q exePath=%q", assetDir, cwdPath, exePathCandidate)
}

func ensureAssetDir(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: %q", errAssetDirNotDirectory, path)
	}
	return nil
}

var errAssetDirNotDirectory = errors.New("asset dir is not a directory")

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
		Mode:               core.ModeX11,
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
	mountScope := ui.NewMountScope()
	defer unmountSnapshotComponents(mountScope)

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
	renderOnce := func() error {
		var convertErr error
		tracker.Reset()
		tracker.Track(func() {
			node := app.Render(vp)
			if node.InstanceKey == "" {
				node.InstanceKey = ui.InstanceKey(app.NodeIdentity())
			}
			var tree render.RenderTree
			tree, _, convertErr = ui.ConvertWithMountScope(node, ctx, imgLoader, measurer, mountScope)
			treeRoot = &tree.Root
		})
		return convertErr
	}

	if err := renderOnce(); err != nil {
		return ferror.Errorf("framework", "snapshot render", "initial", err)
	}
	if err := waitForSnapshotQuiet(dirtyCh, renderOnce); err != nil {
		return ferror.Errorf("framework", "snapshot render", "settle", err)
	}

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

func waitForSnapshotQuiet(dirtyCh <-chan struct{}, renderOnce func() error) error {
	deadline := time.NewTimer(snapshotSettleTimeout)
	quiet := time.NewTimer(snapshotQuietPeriod)
	defer deadline.Stop()
	defer quiet.Stop()

	for {
		select {
		case <-dirtyCh:
			if err := renderOnce(); err != nil {
				return err
			}
			resetTimer(quiet, snapshotQuietPeriod)
		case <-quiet.C:
			return nil
		case <-deadline.C:
			return nil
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

func unmountSnapshotComponents(scope *ui.MountScope) {
	if err := scope.UnmountAll(); err != nil {
		core.EmitError("snapshot component unmount", err)
	}
}
