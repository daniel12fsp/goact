package core

import (
	"context"
	"fmt"
	"os"
	ossignal "os/signal"
	"syscall"
	"time"

	"toolkit/ferror"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/ui"
)

// systemClock implements Clock using the real system time.
type systemClock struct{}

func (systemClock) Now() time.Time                  { return time.Now() }
func (systemClock) Since(t time.Time) time.Duration { return time.Since(t) }

// buildHitResults constructs HitResult slices from layout regions.
// The target identity is the region's InstanceKey, which is always non-empty
// after ui.Convert auto-generates keys for nodes without explicit ones.
func buildHitResults(regions []layout.HitRegion) []HitResult {
	hits := make([]HitResult, len(regions))
	for i, r := range regions {
		hits[i] = HitResult{Target: r.InstanceKey, Region: r}
	}
	return hits
}

func registerAutoFocusTargets(pipeline *EventPipeline, hits []HitResult) {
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

// runState holds the mutable state for a Run invocation.
type runState struct {
	rt          *Runtime
	tracker     *signal.Tracker
	pipeline    *EventPipeline
	diagWriter  *DiagnosticsWriter
	renderFn    func(w, h int, ops []layout.DrawOp, cursorBlinkVisible bool) error
	imgLoader   ui.ImageLoader
	measurer    layout.Measurer
	mountScope  *ui.MountScope
	lastW       int
	lastH       int
	frameErrs   []ferror.Diagnostics
	eventTraces []string // pipeline/focus trace lines for current frame
}

// processFrame handles one active frame: render, layout, draw, present.
func (s *runState) processFrame(driver Driver, app AppDefinition, clk Clock, ctx context.Context) bool {
	w, h := driver.Size()
	if w <= 0 {
		w = 640
	}
	if h <= 0 {
		h = 480
	}
	vp := flex.Rect{Width: float64(w), Height: float64(h)}

	// Clear per-frame flex metadata so stale render nodes from prior
	// frames are released for garbage collection.
	flex.Reset()

	frameStart := clk.Now()
	if s.mountScope == nil {
		s.mountScope = ui.NewMountScope()
	}

	uiWorkStart := clk.Now()

	var tree render.RenderTree
	s.tracker.Track(func() {
		node := app.Render(vp)
		if node.InstanceKey == "" {
			node.InstanceKey = ui.InstanceKey(app.NodeIdentity())
		}
		var err error
		tree, _, err = ui.ConvertWithMountScope(node, ctx, s.imgLoader, s.measurer, s.mountScope)
		if err != nil {
			s.emitError("ui convert", err)
		}
	})

	// Pass handler map to pipeline.
	s.pipeline.SetHandlerMap(tree.HandlerMap)

	// First layout pass builds hit regions so auto-focus can be resolved.
	_, regions := layout.LayoutNode(&tree.Root, vp)
	hits := buildHitResults(regions)
	registerAutoFocusTargets(s.pipeline, hits)
	s.pipeline.UpdateTree(hits)

	s.pipeline.PropagateStatus(&tree.Root)
	s.pipeline.PropagateFocus(&tree.Root)

	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(positioned)

	if err := s.renderFn(w, h, ops, s.rt.CursorBlinkVisible()); err != nil {
		s.emitError("render frame", err)
		return true
	}

	uiWorkDur := clk.Since(uiWorkStart)

	if err := driver.Present(); err != nil {
		s.emitError("driver present", err)
		return true
	}
	s.rt.EndFrame()

	if s.diagWriter != nil {
		cs := s.rt.Counters()
		diag := FrameDiagnostics{
			FrameIndex:         cs.TotalFrames + cs.IdleFrames - 1,
			TotalFrameDuration: clk.Since(frameStart),
			UIWorkDuration:     uiWorkDur,
			Rendered:           true,
			Errors:             s.frameErrs,
			EventTraces:        s.eventTraces,
		}
		s.frameErrs = nil
		s.eventTraces = nil
		if err := s.diagWriter.WriteFrame(diag); err != nil {
			fmt.Fprintf(os.Stderr, "error: write diagnostics: %v\n", err)
		}
	}
	return false
}

func (s *runState) handleTick(driver Driver, app AppDefinition, clk Clock, ctx context.Context) bool {
	events, err := driver.Poll()
	if err != nil {
		EmitError("driver poll", err)
		return false
	}
	if s.pipeline.Process(events, render.InstanceKey(app.NodeIdentity())) {
		s.rt.MarkDirty()
	}

	// A window close request (WM close button, Alt+F4, or the equivalent
	// headless/terminal signal) terminates the run loop after handlers
	// have been dispatched. Apps need not bind OnClose for the default
	// quit behaviour; AppCloseRequester remains available for programmatic
	// close (blur, Esc, custom buttons).
	if HasEventClose(events) {
		return false
	}

	curW, curH := driver.Size()
	if curW != s.lastW || curH != s.lastH {
		s.lastW, s.lastH = curW, curH
		s.rt.MarkDirty()
	}

	if !s.rt.IsDirty() && s.pipeline.HasFocusedInput() && s.rt.CursorBlinkDue() {
		s.rt.MarkDirty()
	}

	if s.rt.BeginFrame() {
		return !s.processFrame(driver, app, clk, ctx)
	}
	s.recordIdleFrame()
	return true
}

// recordIdleFrame writes an idle frame diagnostic when no work is done.
func (s *runState) recordIdleFrame() {
	if s.diagWriter == nil {
		return
	}
	cs := s.rt.Counters()
	diag := FrameDiagnostics{
		FrameIndex:    cs.TotalFrames + cs.IdleFrames - 1,
		Rendered:      false,
		SkippedReason: "clean",
		Errors:        s.frameErrs,
		EventTraces:   s.eventTraces,
	}
	s.frameErrs = nil
	s.eventTraces = nil
	if err := s.diagWriter.WriteFrame(diag); err != nil {
		fmt.Fprintf(os.Stderr, "error: write diagnostics: %v\n", err)
	}
}

// Run drives the main render loop with signal-driven rendering.
//
// renderFrame is called each active frame with the viewport dimensions
// and draw ops. The implementation rasterises and pushes to the driver.
func Run(driver Driver, app AppDefinition, renderFrame func(w, h int, ops []layout.DrawOp, cursorBlinkVisible bool) error, cfg RunConfig) int {
	fps := cfg.FPS
	if fps <= 0 {
		fps = 60
	}

	clk := cfg.Clock
	if clk == nil {
		clk = systemClock{}
	}

	rt := NewRuntime(clk, float64(fps))
	tracker := signal.NewTracker(func() { rt.MarkDirty() })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	closeCh := make(chan struct{}, 1)
	if cr, ok := app.(AppCloseRequester); ok {
		cr.SetRequestClose(func() {
			select {
			case closeCh <- struct{}{}:
			default:
			}
		})
	}

	imgLoader := ui.ImageLoader(cfg.ImageLoader)
	measurer := cfg.Measurer

	if mc, ok := app.(ui.MountedComponent); ok {
		if err := mc.Mount(ctx); err != nil {
			EmitError("app mount", err)
			closeDriverAndApp(driver, app)
			return 1
		}
	}

	pipeline := NewEventPipeline()
	pipeline.SetDirtyCallback(func() { rt.MarkDirty() })
	pipeline.SetInputActivityCallback(func() { rt.ResetCursorBlink() })
	pipeline.SetClipboard(driver.Clipboard())
	pipeline.SetDriver(driver)

	var diagWriter *DiagnosticsWriter
	if cfg.Diagnostics {
		diagWriter = NewDiagnosticsWriter(os.Stdout)
	}

	state := &runState{
		rt:         rt,
		tracker:    tracker,
		pipeline:   pipeline,
		diagWriter: diagWriter,
		renderFn:   renderFrame,
		imgLoader:  imgLoader,
		measurer:   measurer,
		mountScope: ui.NewMountScope(),
	}

	if diagWriter != nil {
		pipeline.SetDiagnosticsTrace(func(s string) {
			state.eventTraces = append(state.eventTraces, s)
		})
	}

	period := time.Second / time.Duration(fps)
	ticker := time.NewTicker(period)
	defer ticker.Stop()

	sigCh := make(chan os.Signal, 1)
	ossignal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer ossignal.Stop(sigCh)

	rt.MarkDirty()
	state.lastW, state.lastH = driver.Size()

	running := true
	for running {
		select {
		case <-sigCh:
			running = false
		case <-closeCh:
			running = false
		case <-ticker.C:
			running = state.handleTick(driver, app, clk, ctx)
		}
	}

	if state.mountScope != nil {
		if err := state.mountScope.UnmountAll(); err != nil {
			EmitError("component unmount", err)
		}
	}
	closeDriverAndApp(driver, app)
	return 0
}

// closeDriverAndApp handles cleanup, logging any errors.
func closeDriverAndApp(driver Driver, app AppDefinition) {
	if err := app.Close(); err != nil {
		EmitError("app close", err)
	}
	if err := driver.Close(); err != nil {
		EmitError("driver close", err)
	}
}

// HasEventClose reports whether an event batch contains a window close
// request (EventClose), e.g. produced by X11 WM_DELETE_WINDOW or an
// equivalent headless/terminal close signal. The run loops use it to
// apply default quit behaviour so every app exits on a platform close
// without each having to bind OnClose.
func HasEventClose(events []Event) bool {
	for i := range events {
		if events[i].Type == EventClose {
			return true
		}
	}
	return false
}

// emitError writes a framework error to stderr and accumulates it for
// the current frame's diagnostic output.
func (s *runState) emitError(label string, err error) {
	EmitError(label, err)
	if fe := ferror.As(err); fe != nil {
		s.frameErrs = append(s.frameErrs, fe.ToDiagnostics())
	} else if s.diagWriter != nil {
		s.frameErrs = append(s.frameErrs, ferror.Diagnostics{
			Op:       label,
			Source:   "core",
			Severity: ferror.SevError.String(),
			Error:    err.Error(),
		})
	}
}

// EmitError writes a framework-level error to stderr with a label.
func EmitError(label string, err error) {
	fmt.Fprintf(os.Stderr, "error: %s: %v\n", label, err)
}
