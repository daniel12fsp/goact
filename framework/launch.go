// Package framework provides the shared entry-point wiring
// for all toolkit applications. Import and call Launch from main().
package framework

import (
	"context"
	"errors"
	"fmt"
	"os"
	ossignal "os/signal"
	"path/filepath"
	"syscall"
	"time"

	"toolkit/arena"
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

	// Notify app after driver init (e.g. for tray host lifecycle).
	// Multi-surface apps receive this via launchMultiSurface instead.
	if _, isMS := app.(core.MultiSurfaceApp); !isMS {
		if pi, ok := app.(core.AppPostInit); ok {
			if wp, ok2 := driver.(interface{ WindowID() uintptr }); ok2 {
				pi.OnDriverReady(wp.WindowID())
			}
		}
	}

	// Multi-surface path: app renders across multiple independent windows.
	if msa, ok := app.(core.MultiSurfaceApp); ok {
		// Discard the single bootstrap driver — multiSurfaceLoop manages its own.
		if err := driver.Close(); err != nil {
			core.EmitError("driver close", err)
		}
		return launchMultiSurface(msa, cfg, rast, measurer)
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
	if cerr := app.Close(); cerr != nil {
		core.EmitError("app close", cerr)
	}
	if cerr := driver.Close(); cerr != nil {
		core.EmitError("driver close", cerr)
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
		return ferror.ErrorfWith("framework", "ensureAssetDir", errAssetDirNotDirectory, "path=%q", path)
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
		d := headlessdriver.NewDriver(wPx, hPx)
		d.SetPlacement(placement)
		driver = d
	default:
		d := x11driver.NewDriver()
		d.SetPlacement(placement)
		driver = d
	}

	wc := core.WindowConfig{Width: wPx, Height: hPx}
	if occ, ok := app.(core.WindowOutsideClickCloser); ok {
		wc.CloseOnOutsideClick = occ.CloseOnOutsideClick()
	}
	if wcc, ok := app.(core.WindowConfigCustomizer); ok {
		wcc.CustomizeWindowConfig(&wc)
	}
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

// ── multi-surface render loop ──

// surfaceWindow holds a driver+window for one surface.
type surfaceWindow struct {
	id           string
	driver       core.Driver
	width        int
	height       int
	pipeline     *core.EventPipeline
	lastW        int
	lastH        int
	rootIdentity render.InstanceKey
}

// sysClock implements core.Clock using the real system time.
type sysClock struct{}

func (sysClock) Now() time.Time                  { return time.Now() }
func (sysClock) Since(t time.Time) time.Duration { return time.Since(t) }

// launchMultiSurface manages a render loop with N independent windows.
// It creates/destroys windows as surfaces appear/disappear and renders
// each surface through its own driver.
func launchMultiSurface(
	app core.MultiSurfaceApp,
	cfg core.LaunchConfig,
	rast *renderhless.Rasterizer,
	measurer layout.Measurer,
) error {
	windows := make(map[string]*surfaceWindow)
	imgLoader := toolkitimage.NewLoader(toolkitimage.DefaultProvider())

	fps := cfg.TargetFPS
	if fps <= 0 {
		fps = 60
	}

	var diagWriter *core.DiagnosticsWriter
	if cfg.DiagnosticsEnabled {
		diagWriter = core.NewDiagnosticsWriter(os.Stdout)
	}

	rt := core.NewRuntime(sysClock{}, float64(fps))
	tracker := signal.NewTracker(func() { rt.MarkDirty() })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if mc, ok := app.(ui.MountedComponent); ok {
		if err := mc.Mount(ctx); err != nil {
			core.EmitError("app mount", err)
			return err
		}
	}

	mountScope := ui.NewMountScope()
	defer func() {
		if err := mountScope.UnmountAll(); err != nil {
			core.EmitError("component unmount", err)
		}
	}()

	// Signal handling.
	sigCh := make(chan os.Signal, 1)
	ossignal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer ossignal.Stop(sigCh)

	closeCh := make(chan struct{}, 1)
	if cr, ok := app.(core.AppCloseRequester); ok {
		cr.SetRequestClose(func() {
			select {
			case closeCh <- struct{}{}:
			default:
			}
		})
	}

	rt.MarkDirty()
	firstFrame := true
	period := time.Second / time.Duration(fps)
	ticker := time.NewTicker(period)
	defer ticker.Stop()

	running := true
	for running {
		select {
		case <-sigCh:
			running = false
		case <-closeCh:
			running = false
		case <-ticker.C:
			tickStart := time.Now()
			preCounters := rt.Counters()
			uiWorkStart := time.Now()
			handleMultiFrame(app, cfg, rast, measurer, imgLoader, rt, tracker, mountScope, windows, &firstFrame)
			writeMultiSurfaceDiag(diagWriter, rt, tickStart, preCounters, uiWorkStart)
		}
	}

	// Close all windows.
	for _, sw := range windows {
		if err := sw.driver.Close(); err != nil {
			core.EmitError("surface driver close", err)
		}
	}
	if err := app.Close(); err != nil {
		core.EmitError("app close", err)
	}
	return nil
}

// writeMultiSurfaceDiag emits a per-tick diagnostic frame for a surface
// loop tick when diagnostics are enabled. Package-level (not a closure)
// so its branching does not count toward launchMultiSurface's complexity.
func writeMultiSurfaceDiag(
	diagWriter *core.DiagnosticsWriter,
	rt *core.Runtime,
	tickStart time.Time,
	preCounters core.FrameCounters,
	uiWorkStart time.Time,
) {
	if diagWriter == nil {
		return
	}
	post := rt.Counters()
	rendered := post.TotalFrames > preCounters.TotalFrames
	diag := core.FrameDiagnostics{
		FrameIndex:         post.TotalFrames + post.IdleFrames - 1,
		TotalFrameDuration: time.Since(tickStart),
		Rendered:           rendered,
	}
	if rendered {
		diag.UIWorkDuration = time.Since(uiWorkStart)
	}
	if !rendered {
		diag.SkippedReason = "clean"
	}
	if err := diagWriter.WriteFrame(diag); err != nil {
		fmt.Fprintf(os.Stderr, "error: write diagnostics: %v\n", err)
	}
}

func handleMultiFrame(
	app core.MultiSurfaceApp,
	cfg core.LaunchConfig,
	rast *renderhless.Rasterizer,
	measurer layout.Measurer,
	imgLoader ui.ImageLoader,
	rt *core.Runtime,
	tracker *signal.Tracker,
	mountScope *ui.MountScope,
	windows map[string]*surfaceWindow,
	firstFrame *bool,
) {
	syncSurfaceWindows(app, cfg, rt, windows, firstFrame)
	pollMultiSurfaceEvents(app, rt, windows)

	if !rt.BeginFrame() {
		return
	}

	// Clear per-frame flex metadata so stale render nodes from prior
	// frames are released for garbage collection.
	flex.Reset()

	// Create a frame arena for per-frame layout allocations.
	// Layout output slices use bump allocation to avoid GC pressure.
	// Reset after all surfaces are rendered.
	fa := arena.New()
	layout.SetFrameArena(fa)

	for _, sw := range windows {
		renderSurfaceFrame(sw, app, rast, measurer, imgLoader, tracker, mountScope)
	}

	layout.SetFrameArena(nil)
	fa.Reset()

	rt.EndFrame()
}

// syncSurfaceWindows creates windows for new surfaces and removes stale ones.
func syncSurfaceWindows(
	app core.MultiSurfaceApp,
	cfg core.LaunchConfig,
	rt *core.Runtime,
	windows map[string]*surfaceWindow,
	firstFrame *bool,
) {
	ids := app.SurfaceIDs()
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		seen[id] = true
	}
	for id := range windows {
		if !seen[id] {
			if err := windows[id].driver.Close(); err != nil {
				core.EmitError("surface driver close", err)
			}
			delete(windows, id)
			rt.MarkDirty()
		}
	}
	for _, id := range ids {
		if _, ok := windows[id]; ok {
			continue
		}
		sw, err := createSurfaceWindow(app, cfg, id)
		if err != nil {
			core.EmitError("surface window create", err)
			continue
		}
		windows[id] = sw
		rt.MarkDirty()

		// Wire pipeline callbacks after creation.
		sw.pipeline.SetDirtyCallback(func() { rt.MarkDirty() })
		sw.pipeline.SetInputActivityCallback(func() { rt.ResetCursorBlink() })

		// Notify app on first window (primary).
		if *firstFrame {
			if pi, ok := app.(core.AppPostInit); ok {
				if wp, ok2 := sw.driver.(interface{ WindowID() uintptr }); ok2 {
					pi.OnDriverReady(wp.WindowID())
				}
			}
			*firstFrame = false
		}
	}
}

// pollMultiSurfaceEvents polls events from all surface drivers and processes
// them through each surface's pipeline. Also checks resize and cursor blink.
func pollMultiSurfaceEvents(
	app core.MultiSurfaceApp,
	rt *core.Runtime,
	windows map[string]*surfaceWindow,
) {
	appIdentity := render.InstanceKey(app.NodeIdentity())
	for _, sw := range windows {
		events, err := sw.driver.Poll()
		if err != nil {
			core.EmitError("driver poll", err)
		}
		identity := sw.rootIdentity
		if identity == "" {
			identity = appIdentity
		}
		if sw.pipeline.Process(events, identity) {
			rt.MarkDirty()
		}

		curW, curH := sw.driver.Size()
		if curW != sw.lastW || curH != sw.lastH {
			sw.lastW = curW
			sw.lastH = curH
			rt.MarkDirty()
		}
	}

	if !rt.IsDirty() && rt.CursorBlinkDue() {
		for _, sw := range windows {
			if sw.pipeline.HasFocusedInput() {
				rt.MarkDirty()
				break
			}
		}
	}
}

// renderSurfaceFrame renders a single surface: converts the node tree, wires
// the pipeline, performs two-pass layout, rasterizes, and presents.
func renderSurfaceFrame(
	sw *surfaceWindow,
	app core.MultiSurfaceApp,
	rast *renderhless.Rasterizer,
	measurer layout.Measurer,
	imgLoader ui.ImageLoader,
	tracker *signal.Tracker,
	mountScope *ui.MountScope,
) {
	w, h := sw.driver.Size()
	if w <= 0 {
		w = 640
	}
	if h <= 0 {
		h = 480
	}
	vp := flex.Rect{Width: float64(w), Height: float64(h)}

	var tree render.RenderTree
	tracker.Track(func() {
		node := app.RenderSurface(sw.id, vp)
		if node.InstanceKey == "" {
			node.InstanceKey = ui.InstanceKey(app.NodeIdentity())
		}
		sw.rootIdentity = render.InstanceKey(node.InstanceKey)
		var err error
		tree, _, err = ui.ConvertWithMountScope(node, context.Background(), imgLoader, measurer, mountScope)
		if err != nil {
			core.EmitError("ui convert", err)
		}
	})

	// Single layout pass: produces both positioned nodes and hit regions.
	positioned, regions := layout.LayoutNode(&tree.Root, vp)

	// Wire pipeline: handler map, hit regions, status, focus.
	sw.pipeline.SetHandlerMap(tree.HandlerMap)
	hits := buildHitResults(regions)
	registerAutoFocusTargets(sw.pipeline, hits)
	sw.pipeline.UpdateTree(hits)
	sw.pipeline.PropagateStatus(&tree.Root)
	sw.pipeline.PropagateFocus(&tree.Root)

	ops := layout.BuildDrawOps(positioned)

	rast.SetCursorBlinkVisible(false)
	buf := rast.Snapshot(w, h, ops)
	if d, ok := sw.driver.(core.FrameBufferDrawer); ok {
		if err := d.DrawFrameBuffer(core.FrameBuffer{Width: w, Height: h, Pixels: buf.Pixels}); err != nil {
			core.EmitError("draw frame", err)
		}
	}
	if err := sw.driver.Present(); err != nil {
		core.EmitError("present", err)
	}
}

// createSurfaceWindow bootstraps a driver+window for a single surface.
func createSurfaceWindow(app core.MultiSurfaceApp, cfg core.LaunchConfig, id string) (*surfaceWindow, error) {
	defW, defH := app.SurfaceSize(id)
	widthStr := defW
	if widthStr == "" {
		widthStr = "100%"
	}
	heightStr := defH
	if heightStr == "" {
		heightStr = "36px"
	}

	baseW, baseH := 1920, 1080
	wExpr := core.ParseSizeExpr(widthStr, core.AxisWidth)
	hExpr := core.ParseSizeExpr(heightStr, core.AxisHeight)
	wPx, err := wExpr.Resolve(baseW)
	if err != nil {
		return nil, err
	}
	hPx, err := hExpr.Resolve(baseH)
	if err != nil {
		return nil, err
	}

	placement := app.SurfacePlacement(id)
	mx, my, mw, mh := app.SurfaceGeometry(id)

	var driver core.Driver
	switch cfg.Mode {
	case core.ModeHeadless:
		d := headlessdriver.NewDriver(wPx, hPx)
		d.SetPlacement(placement)
		driver = d
	default:
		d := x11driver.NewDriver()
		d.SetPlacement(placement)
		driver = d
	}

	wc := core.WindowConfig{
		Width:    wPx,
		Height:   hPx,
		MonitorX: mx,
		MonitorY: my,
		MonitorW: mw,
		MonitorH: mh,
	}
	if occ, ok := app.(core.SurfaceOutsideClickCloser); ok {
		wc.CloseOnOutsideClick = occ.SurfaceCloseOnOutsideClick(id)
	}
	if err := driver.Init(wc); err != nil {
		return nil, err
	}

	pipeline := core.NewEventPipeline()
	pipeline.SetDriver(driver)
	pipeline.SetClipboard(driver.Clipboard())

	sw := &surfaceWindow{
		id:       id,
		driver:   driver,
		width:    wPx,
		height:   hPx,
		pipeline: pipeline,
	}
	sw.lastW, sw.lastH = driver.Size()
	return sw, nil
}

// buildHitResults constructs core.HitResult slices from layout hit regions.
func buildHitResults(regions []layout.HitRegion) []core.HitResult {
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: r.InstanceKey, Region: r}
	}
	return hits
}

// registerAutoFocusTargets sets auto-focus targets on the pipeline from hit regions.
func registerAutoFocusTargets(pipeline *core.EventPipeline, hits []core.HitResult) {
	if pipeline == nil {
		return
	}
	for _, h := range hits {
		key := h.Region.InstanceKey
		if key == "" {
			key = h.Target
		}
		if key != "" && h.Region.AutoFocus {
			pipeline.SetAutoFocusTarget(key, true)
		}
	}
}
