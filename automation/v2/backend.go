package v2

import (
	"os"

	headlessdriver "toolkit/adapter/headless"
	"toolkit/adapter/x11"
	"toolkit/core"
	"toolkit/testkit"
)

type ownedBackend struct {
	driver         core.Driver
	xvfb           *testkit.XvfbHarness
	oldDisplay     string
	changedDisplay bool
}

func newBackend(cfg StartConfig) (*ownedBackend, error) {
	w, h := normSize(cfg.Width, cfg.Height)
	switch cfg.Mode {
	case BackendHeadless:
		d := headlessdriver.NewDriver(w, h)
		return &ownedBackend{driver: d}, d.Init(core.WindowConfig{Width: w, Height: h})
	case BackendX11:
		return newX11Backend(w, h, cfg.XvfbPolicy)
	default:
		return nil, autoErr("Start", ErrUnsupportedBackend, "mode="+string(cfg.Mode), nil)
	}
}

func newX11Backend(w, h int, policy testkit.XvfbPolicy) (*ownedBackend, error) {
	xvfb := testkit.NewXvfbHarness(policy)
	old := os.Getenv("DISPLAY")
	if err := xvfb.Start(); err != nil {
		return nil, autoErr("Start", ErrStartFailed, "mode=x11", err)
	}
	if xvfb.Display() != "" {
		if err := os.Setenv("DISPLAY", xvfb.Display()); err != nil {
			return nil, autoErr("Start", ErrStartFailed, "set DISPLAY", err)
		}
	}
	d := x11.NewDriver()
	if err := d.Init(core.WindowConfig{Width: w, Height: h}); err != nil {
		cleanupErr := closeXvfbAndRestore(xvfb, old)
		if cleanupErr != nil {
			err = autoErr("Start", ErrStartFailed, "x11 cleanup", cleanupErr)
		}
		return nil, autoErr("Start", ErrStartFailed, "mode=x11 init", err)
	}
	return &ownedBackend{driver: d, xvfb: xvfb, oldDisplay: old, changedDisplay: true}, nil
}

func (b *ownedBackend) close() error {
	if b == nil {
		return nil
	}
	var err error
	if b.driver != nil {
		err = b.driver.Close()
	}
	if b.xvfb != nil {
		if e := b.xvfb.Close(); err == nil {
			err = e
		}
	}
	if b.changedDisplay {
		if e := os.Setenv("DISPLAY", b.oldDisplay); err == nil {
			err = e
		}
	}
	return err
}

func closeXvfbAndRestore(xvfb *testkit.XvfbHarness, oldDisplay string) error {
	if err := xvfb.Close(); err != nil {
		return err
	}
	return os.Setenv("DISPLAY", oldDisplay)
}

func normSize(w, h int) (int, int) {
	if w <= 0 {
		w = core.DefaultWindowWidth
	}
	if h <= 0 {
		h = core.DefaultWindowHeight
	}
	return w, h
}
