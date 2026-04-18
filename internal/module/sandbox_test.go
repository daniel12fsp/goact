package module

import (
	"context"
	"testing"
	"time"
)

type testModule struct {
	name         string
	caps         []Capability
	outputFunc   func(context.Context) (*RenderTree, error)
	startFunc    func(context.Context, ModuleHost) error
	stopFunc     func() error
	panics       bool
	neverReturns bool
}

func (m *testModule) Name() string               { return m.name }
func (m *testModule) Capabilities() []Capability { return m.caps }
func (m *testModule) Render(ctx context.Context) (*RenderTree, error) {
	if m.panics {
		panic("intentional panic")
	}
	if m.neverReturns {
		select {}
	}
	if m.outputFunc != nil {
		return m.outputFunc(ctx)
	}
	return &RenderTree{Root: &Node{Type: NodeText, Text: "test"}}, nil
}
func (m *testModule) Start(ctx context.Context, host ModuleHost) error {
	if m.startFunc != nil {
		return m.startFunc(ctx, host)
	}
	return nil
}
func (m *testModule) Stop() error {
	if m.stopFunc != nil {
		return m.stopFunc()
	}
	return nil
}
func (m *testModule) SetPosition(x int) {}

func (m *testModule) HandleEvent(ctx context.Context, ev UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

func TestNewSandbox_Defaults(t *testing.T) {
	sandbox := NewSandbox(Limits{})
	if sandbox.limits.MaxGoroutines <= 0 {
		t.Error("MaxGoroutines should be > 0")
	}
	if sandbox.limits.MemoryBytes <= 0 {
		t.Error("MemoryBytes should be > 0")
	}
	if sandbox.limits.UpdateFrequency <= 0 {
		t.Error("UpdateFrequency should be > 0")
	}
	if sandbox.limits.Timeout <= 0 {
		t.Error("Timeout should be > 0")
	}
}

func TestNewSandbox_CustomLimits(t *testing.T) {
	limits := Limits{
		MaxGoroutines:   20,
		MemoryBytes:     200 * 1024 * 1024,
		UpdateFrequency: 50 * time.Millisecond,
		Timeout:         10 * time.Second,
	}
	sandbox := NewSandbox(limits)
	if sandbox.limits.MaxGoroutines != 20 {
		t.Errorf("MaxGoroutines = %d, want 20", sandbox.limits.MaxGoroutines)
	}
}

func TestWrapModule_NilSandbox(t *testing.T) {
	mod := &testModule{name: "test"}
	wrapped := WrapModule(mod, nil)

	if wrapped == nil {
		t.Error("WrapModule should create default sandbox if nil")
	}
}

func TestWrappedModule_Name(t *testing.T) {
	mod := &testModule{name: "test_module"}
	sandbox := NewSandbox(Limits{MaxGoroutines: 5})
	wrapped := WrapModule(mod, sandbox)

	if wrapped.Name() != "test_module" {
		t.Errorf("Name() = %s, want test_module", wrapped.Name())
	}
}

func TestWrappedModule_Capabilities(t *testing.T) {
	mod := &testModule{
		name: "test",
		caps: []Capability{CapFilesystem, CapNetwork},
	}
	sandbox := NewSandbox(Limits{})
	wrapped := WrapModule(mod, sandbox)

	caps := wrapped.Capabilities()
	if len(caps) != 2 {
		t.Errorf("Capabilities() returned %d caps, want 2", len(caps))
	}
}

func TestWrappedModule_Output(t *testing.T) {
	mod := &testModule{name: "test"}
	sandbox := NewSandbox(Limits{UpdateFrequency: time.Millisecond})
	wrapped := WrapModule(mod, sandbox)

	ctx := context.Background()
	tree, err := wrapped.Render(ctx)
	if err != nil {
		t.Errorf("Output() error = %v", err)
	}
	if tree == nil {
		t.Error("Output() returned nil tree")
	}
}

func TestWrappedModule_OutputWhenStopped(t *testing.T) {
	mod := &testModule{name: "test"}
	sandbox := NewSandbox(Limits{})
	wrapped := WrapModule(mod, sandbox).(*wrappedModule)
	wrapped.sandbox.stopped.Store(true)

	ctx := context.Background()
	_, err := wrapped.Render(ctx)
	if err == nil {
		t.Error("Output() should error when sandbox is stopped")
	}
}

func TestWrappedModule_PanicRecovery(t *testing.T) {
	mod := &testModule{name: "test", panics: true}
	sandbox := NewSandbox(Limits{UpdateFrequency: time.Millisecond, Timeout: time.Second})
	wrapped := WrapModule(mod, sandbox)

	ctx := context.Background()
	_, err := wrapped.Render(ctx)
	if err == nil {
		t.Error("Output() should return error after panic")
	}

	if sandbox.PanicCount() != 1 {
		t.Errorf("PanicCount() = %d, want 1", sandbox.PanicCount())
	}
}

func TestWrappedModule_Timeout(t *testing.T) {
	mod := &testModule{name: "test", neverReturns: true}
	sandbox := NewSandbox(Limits{Timeout: 100 * time.Millisecond, UpdateFrequency: time.Millisecond})
	wrapped := WrapModule(mod, sandbox)

	ctx := context.Background()
	_, err := wrapped.Render(ctx)
	if err == nil {
		t.Error("Output() should timeout")
	}
}

func TestWrappedModule_Start(t *testing.T) {
	mod := &testModule{name: "test"}
	sandbox := NewSandbox(Limits{})
	wrapped := WrapModule(mod, sandbox)

	ctx := context.Background()
	if err := wrapped.Start(ctx, nil); err != nil {
		t.Errorf("Start() error = %v", err)
	}
}

func TestWrappedModule_StartWhenStopped(t *testing.T) {
	mod := &testModule{name: "test"}
	sandbox := NewSandbox(Limits{})
	wrapped := WrapModule(mod, sandbox).(*wrappedModule)
	wrapped.sandbox.stopped.Store(true)

	ctx := context.Background()
	if err := wrapped.Start(ctx, nil); err == nil {
		t.Error("Start() should error when sandbox is stopped")
	}
}

func TestWrappedModule_Stop(t *testing.T) {
	mod := &testModule{name: "test"}
	sandbox := NewSandbox(Limits{})
	wrapped := WrapModule(mod, sandbox).(*wrappedModule)

	if err := wrapped.Stop(); err != nil {
		t.Errorf("Stop() error = %v", err)
	}
	if !wrapped.sandbox.stopped.Load() {
		t.Error("Stop() should set stopped flag")
	}
}

func TestSandbox_ActiveGoroutines(t *testing.T) {
	sandbox := NewSandbox(Limits{})
	if sandbox.ActiveGoroutines() != 0 {
		t.Errorf("ActiveGoroutines() = %d, want 0", sandbox.ActiveGoroutines())
	}
}

func TestSandbox_PanicCount(t *testing.T) {
	sandbox := NewSandbox(Limits{})
	if sandbox.PanicCount() != 0 {
		t.Errorf("PanicCount() = %d, want 0", sandbox.PanicCount())
	}
}

func TestSandbox_ResetPanicCount(t *testing.T) {
	sandbox := NewSandbox(Limits{})
	sandbox.panicCount = 5
	sandbox.ResetPanicCount()
	if sandbox.PanicCount() != 0 {
		t.Errorf("PanicCount() after reset = %d, want 0", sandbox.PanicCount())
	}
}

func TestWrappedModule_GoroutineLimit(t *testing.T) {
	mod := &testModule{
		name: "test",
		outputFunc: func(ctx context.Context) (*RenderTree, error) {
			time.Sleep(50 * time.Millisecond)
			return &RenderTree{Root: &Node{Type: NodeText, Text: "test"}}, nil
		},
	}
	sandbox := NewSandbox(Limits{
		MaxGoroutines:   2,
		Timeout:         time.Second,
		UpdateFrequency: time.Millisecond,
	})
	wrapped := WrapModule(mod, sandbox).(*wrappedModule)

	ctx := context.Background()

	errCh := make(chan error, 3)
	for i := 0; i < 3; i++ {
		go func() {
			_, err := wrapped.Render(ctx)
			errCh <- err
		}()
		time.Sleep(10 * time.Millisecond)
	}

	errorCount := 0
	for i := 0; i < 3; i++ {
		if err := <-errCh; err != nil {
			errorCount++
		}
	}

	if errorCount == 0 {
		t.Error("At least one request should fail due to goroutine limit")
	}
}

func TestWrappedModule_StartPanicRecovery(t *testing.T) {
	mod := &testModule{
		name: "test",
		startFunc: func(ctx context.Context, host ModuleHost) error {
			panic("intentional panic")
		},
	}
	sandbox := NewSandbox(Limits{Timeout: time.Second})
	wrapped := WrapModule(mod, sandbox)

	ctx := context.Background()
	if err := wrapped.Start(ctx, nil); err == nil {
		t.Error("Start() should return error after panic")
	}

	if sandbox.PanicCount() != 1 {
		t.Errorf("PanicCount() = %d, want 1", sandbox.PanicCount())
	}
}

func TestWrappedModule_StopPanicRecovery(t *testing.T) {
	mod := &testModule{
		name: "test",
		stopFunc: func() error {
			panic("intentional panic")
		},
	}
	sandbox := NewSandbox(Limits{})
	wrapped := WrapModule(mod, sandbox)
	wrapped.Stop()

	if sandbox.PanicCount() != 1 {
		t.Errorf("PanicCount() = %d, want 1", sandbox.PanicCount())
	}
}
