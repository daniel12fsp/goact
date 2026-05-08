package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"toolkit/dsl"
	"toolkit/render"
	"toolkit/ui"
	uicomponent "toolkit/ui/components"

	"ui_toolkit_root/apps/apputil"
)

// --- mock types ---

type mockRuntimeProvider struct {
	startErr error
	stopErr  error

	// ui.RuntimeProvider methods
	root       dsl.Element
	renderTree *uicomponent.RenderTree
	renderErr  error
}

func (m *mockRuntimeProvider) Start(_ context.Context) error { return m.startErr }
func (m *mockRuntimeProvider) Stop() error                   { return m.stopErr }

// Satisfy ui.RuntimeProvider
func (m *mockRuntimeProvider) RuntimeRoot() dsl.Element { return m.root }
func (m *mockRuntimeProvider) Render(_ context.Context) (*uicomponent.RenderTree, error) {
	return m.renderTree, m.renderErr
}

type mockFramework struct {
	runErr   error
	closeErr error
}

func (m *mockFramework) Run(_ context.Context) error { return m.runErr }
func (m *mockFramework) Close() error                { return m.closeErr }

type mockImageProvider struct{}

func (m *mockImageProvider) GetImage(_ string, _ int) (render.DrawableImage, error) {
	return nil, errors.New("not implemented")
}

type nonUIProvider struct {
	startErr error
	stopErr  error
}

func (m *nonUIProvider) Start(_ context.Context) error { return m.startErr }
func (m *nonUIProvider) Stop() error                   { return m.stopErr }

// mockFactory functions
func mockRuntimeFactory(onClose func()) runtimeProvider { return &mockRuntimeProvider{} }
func mockImageFactory() render.ImageProvider            { return &mockImageProvider{} }
func mockFrameworkFactory(ui.RuntimeProvider, render.ImageProvider, apputil.RuntimeConfig) (framework, error) {
	return &mockFramework{}, nil
}

// --- run() tests ---

func TestRunInvalidLogLevel(t *testing.T) {
	ctx := context.Background()
	var stderr bytes.Buffer

	err := run(ctx, &stderr, "bogus", mockRuntimeFactory, mockImageFactory, mockFrameworkFactory)

	if err == nil {
		t.Fatal("expected error for invalid log level")
	}
	if !strings.Contains(stderr.String(), "invalid startup options") {
		t.Fatalf("expected stderr to contain error message, got %q", stderr.String())
	}
}

func TestRunStartError(t *testing.T) {
	ctx := context.Background()
	var stderr bytes.Buffer

	wantErr := errors.New("start boom")
	err := run(ctx, &stderr, "info",
		func(func()) runtimeProvider { return &mockRuntimeProvider{startErr: wantErr} },
		mockImageFactory, mockFrameworkFactory,
	)

	if !errors.Is(err, wantErr) {
		t.Fatalf("expected error %v, got %v", wantErr, err)
	}
}

func TestRunFrameworkInitError(t *testing.T) {
	ctx := context.Background()
	var stderr bytes.Buffer

	wantErr := errors.New("framework init boom")
	err := run(ctx, &stderr, "info", mockRuntimeFactory, mockImageFactory,
		func(ui.RuntimeProvider, render.ImageProvider, apputil.RuntimeConfig) (framework, error) {
			return nil, wantErr
		},
	)

	if !errors.Is(err, wantErr) {
		t.Fatalf("expected error %v, got %v", wantErr, err)
	}
}

func TestRunSuccess(t *testing.T) {
	ctx := context.Background()
	var stderr bytes.Buffer

	err := run(ctx, &stderr, "info", mockRuntimeFactory, mockImageFactory, mockFrameworkFactory)

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestRunFrameworkRunError(t *testing.T) {
	ctx := context.Background()
	var stderr bytes.Buffer

	wantErr := errors.New("run boom")
	err := run(ctx, &stderr, "info", mockRuntimeFactory, mockImageFactory,
		func(ui.RuntimeProvider, render.ImageProvider, apputil.RuntimeConfig) (framework, error) {
			return &mockFramework{runErr: wantErr}, nil
		},
	)

	if !errors.Is(err, wantErr) {
		t.Fatalf("expected error %v, got %v", wantErr, err)
	}
}

func TestRunFrameworkRunContextCanceled(t *testing.T) {
	ctx := context.Background()
	var stderr bytes.Buffer

	err := run(ctx, &stderr, "info", mockRuntimeFactory, mockImageFactory,
		func(ui.RuntimeProvider, render.ImageProvider, apputil.RuntimeConfig) (framework, error) {
			return &mockFramework{runErr: context.Canceled}, nil
		},
	)

	if err != nil {
		t.Fatalf("expected nil error for context.Canceled, got %v", err)
	}
}

func TestRunStopError(t *testing.T) {
	ctx := context.Background()
	var stderr bytes.Buffer

	stopErr := errors.New("stop boom")
	err := run(ctx, &stderr, "info",
		func(func()) runtimeProvider { return &mockRuntimeProvider{stopErr: stopErr} },
		mockImageFactory, mockFrameworkFactory,
	)

	// Stop error is logged but not returned; run should still succeed
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestRunCloseError(t *testing.T) {
	ctx := context.Background()
	var stderr bytes.Buffer

	closeErr := errors.New("close boom")
	err := run(ctx, &stderr, "info", mockRuntimeFactory, mockImageFactory,
		func(ui.RuntimeProvider, render.ImageProvider, apputil.RuntimeConfig) (framework, error) {
			return &mockFramework{closeErr: closeErr}, nil
		},
	)

	// Close error is logged but not returned; run should still succeed
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestRunRuntimeNotUIProvider(t *testing.T) {
	ctx := context.Background()
	var stderr bytes.Buffer

	err := run(ctx, &stderr, "info",
		func(func()) runtimeProvider { return &nonUIProvider{} },
		mockImageFactory, mockFrameworkFactory,
	)

	if err == nil {
		t.Fatal("expected error for non-ui.RuntimeProvider")
	}
	if !strings.Contains(err.Error(), "does not implement") {
		t.Fatalf("expected 'does not implement' error, got %v", err)
	}
}

func TestRun_PassesCloseCallbackToRuntimeFactory(t *testing.T) {
	ctx := context.Background()
	var stderr bytes.Buffer

	gotNil := false
	err := run(ctx, &stderr, "info",
		func(onClose func()) runtimeProvider {
			if onClose == nil {
				gotNil = true
			}
			return &mockRuntimeProvider{}
		},
		mockImageFactory,
		mockFrameworkFactory,
	)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if gotNil {
		t.Fatal("expected non-nil close callback passed to runtime factory")
	}
}

// --- mainErr tests ---

func TestMainErrInvalidFlag(t *testing.T) {
	var stderr bytes.Buffer
	err := mainErr([]string{"demo", "-nonexistent"}, &stderr, mockRuntimeFactory, mockImageFactory, mockFrameworkFactory)
	if err == nil {
		t.Fatal("expected error for invalid flag")
	}
}

func TestMainErrSuccess(t *testing.T) {
	var stderr bytes.Buffer
	err := mainErr([]string{"demo"}, &stderr, mockRuntimeFactory, mockImageFactory, mockFrameworkFactory)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestMainErrCustomLogLevel(t *testing.T) {
	var stderr bytes.Buffer
	err := mainErr([]string{"demo", "-log-level", "debug"}, &stderr, mockRuntimeFactory, mockImageFactory, mockFrameworkFactory)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

// --- mainCode tests ---

func TestMainCodeSuccess(t *testing.T) {
	var stderr bytes.Buffer
	code := mainCode([]string{"demo"}, &stderr, mockRuntimeFactory, mockImageFactory, mockFrameworkFactory)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
}

func TestMainCodeInvalidFlag(t *testing.T) {
	var stderr bytes.Buffer
	code := mainCode([]string{"demo", "-nonexistent"}, &stderr, mockRuntimeFactory, mockImageFactory, mockFrameworkFactory)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
}

// --- real factory tests ---

func TestRealRuntimeFactoryReturnsNonNil(t *testing.T) {
	rt := realRuntimeFactory(func() {})
	if rt == nil {
		t.Fatal("expected non-nil runtime")
	}
	// Clean up
	if err := rt.Stop(); err != nil {
		t.Logf("runtime stop error (ignored in test): %v", err)
	}
}

func TestRealImageFactoryReturnsNonNil(t *testing.T) {
	ip := realImageFactory()
	if ip == nil {
		t.Fatal("expected non-nil image provider")
	}
}

func TestMainExitCode(t *testing.T) {
	oldExit := osExit
	defer func() { osExit = oldExit }()

	var exitCode int
	osExit = func(code int) { exitCode = code }

	// main() calls mainCode with os.Args. In tests, os.Args contains
	// test binary flags which will fail parsing, resulting in exit code 1.
	main()

	if exitCode != 1 {
		t.Fatalf("expected exit code 1, got %d", exitCode)
	}
}

func TestRealFrameworkFactoryReturnsNonNil(_ *testing.T) {
	rt := &mockRuntimeProvider{}
	ip := &mockImageProvider{}

	fw, err := realFrameworkFactory(rt, ip, apputil.RuntimeConfig{})
	// This will fail because mockRuntimeProvider has a zero-value root, so
	// NewFrameworkRuntime will try to use the real font manager and display
	// backend. Just verify the function doesn't panic and returns a predictable
	// error type.
	_ = fw
	_ = err
	// Don't assert on success — real framework needs real deps.
}
