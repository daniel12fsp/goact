package v2

import (
	"context"
	"time"

	"toolkit/core"
	"toolkit/font"
	toolkitimage "toolkit/image"
	"toolkit/layout"
	headlessrender "toolkit/renderer/headless"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/testkit"
	"toolkit/ui"
)

type Session struct {
	mode        BackendMode
	cfg         StartConfig
	backend     *ownedBackend
	driver      core.Driver
	app         core.AppDefinition
	runtime     *core.Runtime
	tracker     *signal.Tracker
	pipeline    *core.EventPipeline
	raster      *headlessrender.Rasterizer
	mount       *ui.MountScope
	clock       *testkit.Clock
	scheduler   *testkit.Scheduler
	measurer    layout.Measurer
	imgLoader   ui.ImageLoader
	last        frameState
	checkpoints map[string]Observation
	logs        []LogEntry
}

func Start(cfg StartConfig) (*Session, error) {
	if cfg.Mode == "" {
		return nil, autoErr("Start", ErrUnsupportedBackend, "mode=empty", nil)
	}
	if cfg.AppFactory == nil {
		return nil, autoErr("Start", ErrStartFailed, "AppFactory=nil", nil)
	}
	app, err := cfg.AppFactory(cfg.Fixture)
	if err != nil {
		return nil, autoErr("Start", ErrStartFailed, "fixture="+cfg.Fixture, err)
	}
	be, err := newBackend(cfg)
	if err != nil {
		if app != nil {
			if closeErr := app.Close(); closeErr != nil {
				err = autoErr("Start", ErrStartFailed, "app close after backend failure", closeErr)
			}
		}
		return nil, err
	}
	fps := cfg.FPS
	if fps <= 0 {
		fps = 60
	}
	clk := testkit.NewClock()
	rt := core.NewRuntime(clk, float64(fps))
	tr := signal.NewTracker(func() { rt.MarkDirty() })
	p := core.NewEventPipeline()
	p.SetDirtyCallback(func() { rt.MarkDirty() })
	p.SetInputActivityCallback(func() { rt.ResetCursorBlink() })
	p.SetClipboard(be.driver.Clipboard())
	p.SetDriver(be.driver)
	s := &Session{mode: cfg.Mode, cfg: cfg, backend: be, driver: be.driver, app: app, runtime: rt, tracker: tr, pipeline: p, raster: headlessrender.NewRasterizer(styles.DefaultRegistry(), font.BitmapProvider()), mount: ui.NewMountScope(), clock: clk, scheduler: testkit.NewScheduler(), measurer: layout.NewFontMeasurer(font.BitmapProvider()), imgLoader: toolkitimage.NewLoader(toolkitimage.DefaultProvider()), checkpoints: map[string]Observation{}}
	rt.MarkDirty()
	if err := s.step(true); err != nil {
		_ = s.Finish()
		return nil, autoErr("Start", ErrStartFailed, "initial_frame", err)
	}
	return s, nil
}

func (s *Session) Reset(fixture string) error {
	if s == nil {
		return autoErr("Reset", ErrStartFailed, "session=nil", nil)
	}
	if s.app != nil {
		if err := s.app.Close(); err != nil {
			return autoErr("Reset", ErrStartFailed, "close previous app", err)
		}
	}
	app, err := s.cfg.AppFactory(fixture)
	if err != nil {
		return autoErr("Reset", ErrStartFailed, "fixture="+fixture, err)
	}
	s.app = app
	s.cfg.Fixture = fixture
	s.pipeline = core.NewEventPipeline()
	s.pipeline.SetDirtyCallback(func() { s.runtime.MarkDirty() })
	s.pipeline.SetInputActivityCallback(func() { s.runtime.ResetCursorBlink() })
	s.pipeline.SetClipboard(s.driver.Clipboard())
	s.pipeline.SetDriver(s.driver)
	s.mount = ui.NewMountScope()
	s.runtime.MarkDirty()
	return s.step(true)
}

func (s *Session) Finish() Result {
	if s == nil {
		return Result{Passed: true}
	}
	r := Result{Mode: s.mode, Passed: true, Logs: append([]LogEntry(nil), s.logs...)}
	if s.mount != nil {
		if err := s.mount.UnmountAll(); err != nil {
			r.Passed = false
			r.Error = err.Error()
		}
	}
	if s.app != nil {
		if err := s.app.Close(); err != nil && r.Error == "" {
			r.Passed = false
			r.Error = err.Error()
		}
	}
	if err := s.backend.close(); err != nil && r.Error == "" {
		r.Passed = false
		r.Error = err.Error()
	}
	return r
}

type Result struct {
	Mode   BackendMode
	Passed bool
	Error  string
	Logs   []LogEntry
}

func (s *Session) advanceFrameTime() {
	fps := s.cfg.FPS
	if fps <= 0 {
		fps = 60
	}
	s.clock.Advance(time.Second / time.Duration(fps))
	s.scheduler.Tick(s.clock.Now())
}

func (s *Session) context() context.Context { return context.Background() }
