package core

import (
	"context"
	"fmt"
	"os"
	"time"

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

// TargetForRegioner is an optional interface apps implement to map
// layout hit regions to the correct event target.
type TargetForRegioner interface {
	TargetForRegion(r layout.HitRegion) Target
}

// buildHitResults constructs HitResult slices from layout regions.
func buildHitResults(app AppDefinition, regions []layout.HitRegion) []HitResult {
	hits := make([]HitResult, len(regions))
	for i, r := range regions {
		var target Target = app
		if tfr, ok := app.(TargetForRegioner); ok {
			target = tfr.TargetForRegion(r)
		}
		hits[i] = HitResult{Target: target, Region: r}
	}
	return hits
}

func registerAutoFocusTargets(pipeline *EventPipeline, hits []HitResult) {
	if pipeline == nil {
		return
	}
	for _, h := range hits {
		if h.Target != nil && h.Region.AutoFocus {
			pipeline.SetAutoFocusTarget(h.Target, true)
		}
	}
}

// runState holds the mutable state for a Run invocation.
type runState struct {
	rt         *Runtime
	tracker    *signal.Tracker
	pipeline   *EventPipeline
	diagWriter *DiagnosticsWriter
	renderFn   func(w, h int, ops []layout.DrawOp, cursorBlinkVisible bool) error
	imgLoader  ui.ImageLoader
	lastW      int
	lastH      int
	mounted    []ui.MountedComponent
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

	frameStart := clk.Now()

	var tree render.RenderTree
	s.tracker.Track(func() {
		node := app.Render(vp)
		tree, s.mounted = ui.Convert(node, ctx, s.imgLoader)
	})

	s.pipeline.PropagateStatus(&tree.Root)
	s.pipeline.PropagateFocus(&tree.Root)

	positioned, regions := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(positioned)

	hits := buildHitResults(app, regions)
	registerAutoFocusTargets(s.pipeline, hits)
	s.pipeline.UpdateTree(hits)

	if err := s.renderFn(w, h, ops, s.rt.CursorBlinkVisible()); err != nil {
		fmt.Fprintf(os.Stderr, "error: render frame: %v\n", err)
		return true
	}
	if err := driver.Present(); err != nil {
		fmt.Fprintf(os.Stderr, "error: driver present: %v\n", err)
		return true
	}
	s.rt.EndFrame()

	if s.diagWriter != nil {
		cs := s.rt.Counters()
		diag := FrameDiagnostics{
			FrameIndex:         cs.TotalFrames + cs.IdleFrames - 1,
			TotalFrameDuration: clk.Since(frameStart),
			Rendered:           true,
		}
		if err := s.diagWriter.WriteFrame(diag); err != nil {
			fmt.Fprintf(os.Stderr, "error: write diagnostics: %v\n", err)
		}
	}
	return false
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
	}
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

	imgLoader := ui.ImageLoader(cfg.ImageLoader)

	if mc, ok := app.(ui.MountedComponent); ok {
		if err := mc.Mount(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "error: app mount: %v\n", err)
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
	}

	period := time.Second / time.Duration(fps)
	ticker := time.NewTicker(period)
	defer ticker.Stop()

	rt.MarkDirty()
	state.lastW, state.lastH = driver.Size()

	for range ticker.C {
		events, err := driver.Poll()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: driver poll: %v\n", err)
			break
		}
		if pipeline.Process(events, app) {
			rt.MarkDirty()
		}

		curW, curH := driver.Size()
		if curW != state.lastW || curH != state.lastH {
			state.lastW, state.lastH = curW, curH
			rt.MarkDirty()
		}

		if !rt.IsDirty() && pipeline.HasFocusedInput() && rt.CursorBlinkDue() {
			rt.MarkDirty()
		}

		if rt.BeginFrame() {
			if state.processFrame(driver, app, clk, ctx) {
				break
			}
		} else {
			state.recordIdleFrame()
		}
	}

	// Unmount all components in reverse mount order.
	for i := len(state.mounted) - 1; i >= 0; i-- {
		if err := state.mounted[i].Unmount(); err != nil {
			fmt.Fprintf(os.Stderr, "error: component unmount: %v\n", err)
		}
	}
	closeDriverAndApp(driver, app)
	return 0
}

// closeDriverAndApp handles cleanup, logging any errors.
func closeDriverAndApp(driver Driver, app AppDefinition) {
	if err := driver.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "error: driver close: %v\n", err)
	}
	if err := app.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "error: app close: %v\n", err)
	}
}
