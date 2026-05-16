package apputil

import (
	"bytes"
	"context"
	"errors"
	"testing"

	dsl "toolkit/dsl"
	"toolkit/render"
	"toolkit/ui"
	"toolkit/ui/components"
)

type testRuntime struct {
	root dsl.Element

	startCalled bool
	startErr    error

	stopCalled bool
	stopErr    error
}

func (r *testRuntime) Start(context.Context) error {
	r.startCalled = true
	return r.startErr
}

func (r *testRuntime) Stop() error {
	r.stopCalled = true
	return r.stopErr
}

func (r *testRuntime) RuntimeRoot() dsl.Element { return r.root }

func (r *testRuntime) Render(context.Context) (*components.RenderTree, error) {
	return &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeContainer}}, nil
}

type testFramework struct {
	runErr   error
	closeErr error

	ran    bool
	closed bool
}

func (f *testFramework) Run(context.Context) error {
	f.ran = true
	return f.runErr
}

func (f *testFramework) Close() error {
	f.closed = true
	return f.closeErr
}

func TestLaunch_InvalidLogLevel(t *testing.T) {
	ctx := context.Background()
	rt := &testRuntime{root: dsl.Window(nil)}

	var stderr bytes.Buffer
	err := launchWithDeps(ctx, rt, LaunchConfig{AppName: "demo", LogLevel: "nope", LogWriter: &stderr}, func(ui.RuntimeProvider, render.ImageProvider, RuntimeConfig) (framework, error) {
		return &testFramework{}, nil
	}, &stderr)
	if err == nil {
		t.Fatal("expected error")
	}
	if !bytes.Contains(stderr.Bytes(), []byte("invalid startup options")) {
		t.Fatalf("expected stderr to mention invalid startup options, got %q", stderr.String())
	}
}

func TestLaunch_RuntimeStartError(t *testing.T) {
	want := errors.New("start")
	rt := &testRuntime{root: dsl.Window(nil), startErr: want}
	err := launchWithDeps(context.Background(), rt, LaunchConfig{AppName: "x"}, func(ui.RuntimeProvider, render.ImageProvider, RuntimeConfig) (framework, error) {
		return &testFramework{}, nil
	}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, want) {
		t.Fatalf("expected errors.Is(err, want), err=%v", err)
	}
	if !rt.startCalled {
		t.Fatal("expected Start to be called")
	}
	if rt.stopCalled {
		t.Fatal("expected Stop not to be called when Start fails")
	}
}

func TestLaunch_FrameworkInitErrorStopsRuntime(t *testing.T) {
	want := errors.New("fw")
	rt := &testRuntime{root: dsl.Window(nil)}
	err := launchWithDeps(context.Background(), rt, LaunchConfig{AppName: "x"}, func(ui.RuntimeProvider, render.ImageProvider, RuntimeConfig) (framework, error) {
		return nil, want
	}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, want) {
		t.Fatalf("expected errors.Is(err, want), err=%v", err)
	}
	if !rt.stopCalled {
		t.Fatal("expected Stop to be called when framework init fails")
	}
}

func TestLaunch_RunCanceledReturnsNil(t *testing.T) {
	rt := &testRuntime{root: dsl.Window(nil)}
	fw := &testFramework{runErr: context.Canceled}
	err := launchWithDeps(context.Background(), rt, LaunchConfig{AppName: "x"}, func(ui.RuntimeProvider, render.ImageProvider, RuntimeConfig) (framework, error) {
		return fw, nil
	}, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !rt.stopCalled {
		t.Fatal("expected Stop to be called")
	}
	if !fw.closed {
		t.Fatal("expected Close to be called")
	}
}

func TestLaunch_RunErrorReturned(t *testing.T) {
	want := errors.New("run")
	rt := &testRuntime{root: dsl.Window(nil)}
	fw := &testFramework{runErr: want}
	err := launchWithDeps(context.Background(), rt, LaunchConfig{AppName: "x"}, func(ui.RuntimeProvider, render.ImageProvider, RuntimeConfig) (framework, error) {
		return fw, nil
	}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, want) {
		t.Fatalf("expected errors.Is(err, want), err=%v", err)
	}
}

func TestLaunch_StopErrorReturnedWhenNoOtherError(t *testing.T) {
	want := errors.New("stop")
	rt := &testRuntime{root: dsl.Window(nil), stopErr: want}
	fw := &testFramework{}
	err := launchWithDeps(context.Background(), rt, LaunchConfig{AppName: "x"}, func(ui.RuntimeProvider, render.ImageProvider, RuntimeConfig) (framework, error) {
		return fw, nil
	}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, want) {
		t.Fatalf("expected errors.Is(err, want), err=%v", err)
	}
}

func TestLaunch_CloseErrorReturnedWhenNoOtherError(t *testing.T) {
	want := errors.New("close")
	rt := &testRuntime{root: dsl.Window(nil)}
	fw := &testFramework{closeErr: want}
	err := launchWithDeps(context.Background(), rt, LaunchConfig{AppName: "x"}, func(ui.RuntimeProvider, render.ImageProvider, RuntimeConfig) (framework, error) {
		return fw, nil
	}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, want) {
		t.Fatalf("expected errors.Is(err, want), err=%v", err)
	}
}
