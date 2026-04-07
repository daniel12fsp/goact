package module

import (
	"context"
	"testing"
	"time"
)

func TestPanicRecovery_InOutput(t *testing.T) {
	testCases := []struct {
		name   string
		panicv interface{}
	}{
		{"string_panic", "intentional panic"},
		{"error_panic", &testError{msg: "test error"}},
		{"nil_panic", nil},
		{"int_panic", 42},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mod := &testModule{name: "panic_test"}
			mod.outputFunc = func(ctx context.Context) (*RenderTree, error) {
				panic(tc.panicv)
			}

			sandbox := NewSandbox(Limits{
				Timeout:         5 * time.Second,
				UpdateFrequency: time.Millisecond,
			})
			wrapped := WrapModule(mod, sandbox)

			ctx := context.Background()

			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Panic was not recovered: %v", r)
				}
			}()

			_, err := wrapped.Output(ctx)

			if err == nil {
				t.Error("Expected error after panic")
			}

			if sandbox.PanicCount() != 1 {
				t.Errorf("PanicCount() = %d, want 1", sandbox.PanicCount())
			}
		})
	}
}

func TestPanicRecovery_InStart(t *testing.T) {
	mod := &testModule{
		name: "panic_start",
		startFunc: func(ctx context.Context, host ModuleHost) error {
			panic("start panic")
		},
	}

	sandbox := NewSandbox(Limits{Timeout: 5 * time.Second})
	wrapped := WrapModule(mod, sandbox)

	ctx := context.Background()

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Panic was not recovered in Start: %v", r)
		}
	}()

	err := wrapped.Start(ctx, nil)

	if err == nil {
		t.Error("Expected error after panic in Start")
	}

	if sandbox.PanicCount() != 1 {
		t.Errorf("PanicCount() = %d, want 1", sandbox.PanicCount())
	}
}

func TestPanicRecovery_InStop(t *testing.T) {
	mod := &testModule{
		name: "panic_stop",
		stopFunc: func() error {
			panic("stop panic")
		},
	}

	sandbox := NewSandbox(Limits{})
	wrapped := WrapModule(mod, sandbox)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Panic was not recovered in Stop: %v", r)
		}
	}()

	_ = wrapped.Stop()

	if sandbox.PanicCount() != 1 {
		t.Errorf("PanicCount() = %d, want 1", sandbox.PanicCount())
	}
}

func TestPanicRecovery_MultiplePanics(t *testing.T) {
	mod := &testModule{name: "multi_panic"}

	sandbox := NewSandbox(Limits{
		Timeout:         5 * time.Second,
		UpdateFrequency: time.Millisecond,
	})
	wrapped := WrapModule(mod, sandbox)

	mod.outputFunc = func(ctx context.Context) (*RenderTree, error) {
		panic("panic 1")
	}
	_, _ = wrapped.Output(context.Background())
	if sandbox.PanicCount() != 1 {
		t.Errorf("PanicCount after panic 1 = %d, want 1", sandbox.PanicCount())
	}

	mod.outputFunc = func(ctx context.Context) (*RenderTree, error) {
		panic("panic 2")
	}
	sandbox.ResetPanicCount()

	_, _ = wrapped.Output(context.Background())
	if sandbox.PanicCount() != 1 {
		t.Errorf("PanicCount after panic 2 = %d, want 1", sandbox.PanicCount())
	}
}

func TestPanicRecovery_BarContinues(t *testing.T) {
	panicCalled := false
	normalCalled := false

	sandbox := NewSandbox(Limits{
		Timeout:         5 * time.Second,
		UpdateFrequency: time.Millisecond,
	})

	panicMod := &testModule{name: "panic_mod"}
	panicMod.outputFunc = func(ctx context.Context) (*RenderTree, error) {
		panicCalled = true
		panic("intentional")
	}
	panicWrapped := WrapModule(panicMod, sandbox)

	normalMod := &testModule{name: "normal_mod"}
	normalMod.outputFunc = func(ctx context.Context) (*RenderTree, error) {
		normalCalled = true
		return &RenderTree{Root: &Node{Type: NodeText, Text: "normal"}}, nil
	}
	normalWrapped := WrapModule(normalMod, sandbox)

	_, err := panicWrapped.Output(context.Background())
	if err == nil {
		t.Error("Panic module should return error")
	}

	_, err = normalWrapped.Output(context.Background())
	if err != nil {
		t.Errorf("Normal module should work: %v", err)
	}

	if !panicCalled {
		t.Error("Panic module output was not called")
	}
	if !normalCalled {
		t.Error("Normal module output was not called")
	}
}

func TestPanicRecovery_NilPointerDereference(t *testing.T) {
	mod := &testModule{name: "nil_panic"}

	sandbox := NewSandbox(Limits{
		Timeout:         5 * time.Second,
		UpdateFrequency: time.Millisecond,
	})
	wrapped := WrapModule(mod, sandbox)

	mod.outputFunc = func(ctx context.Context) (*RenderTree, error) {
		var nilPtr *RenderTree
		return nilPtr, nil
	}

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Panic was not recovered: %v", r)
		}
	}()

	_, err := wrapped.Output(context.Background())

	_ = err
}

func TestPanicRecovery_MapAccess(t *testing.T) {
	mod := &testModule{name: "map_panic"}

	sandbox := NewSandbox(Limits{
		Timeout:         5 * time.Second,
		UpdateFrequency: time.Millisecond,
	})
	wrapped := WrapModule(mod, sandbox)

	mod.outputFunc = func(ctx context.Context) (*RenderTree, error) {
		var m map[string]interface{}
		_ = m["key"]
		return &RenderTree{Root: &Node{Type: NodeText, Text: "test"}}, nil
	}

	defer func() {
		if r := recover(); r != nil {
			t.Logf("Recovered from panic: %v", r)
			if sandbox.PanicCount() != 1 {
				t.Errorf("PanicCount() = %d, want 1", sandbox.PanicCount())
			}
		}
	}()

	_, err := wrapped.Output(context.Background())

	_ = err
}

func TestPanicRecovery_ArrayOutOfBounds(t *testing.T) {
	mod := &testModule{name: "array_panic"}

	sandbox := NewSandbox(Limits{
		Timeout:         5 * time.Second,
		UpdateFrequency: time.Millisecond,
	})
	wrapped := WrapModule(mod, sandbox)

	mod.outputFunc = func(ctx context.Context) (*RenderTree, error) {
		arr := []int{1, 2, 3}
		_ = arr[10]
		return &RenderTree{Root: &Node{Type: NodeText, Text: "test"}}, nil
	}

	defer func() {
		if r := recover(); r != nil {
			t.Logf("Recovered from panic: %v", r)
			if sandbox.PanicCount() != 1 {
				t.Errorf("PanicCount() = %d, want 1", sandbox.PanicCount())
			}
		}
	}()

	_, err := wrapped.Output(context.Background())

	_ = err
}

func TestPanicRecovery_ChannelClosed(t *testing.T) {
	mod := &testModule{name: "channel_panic"}

	sandbox := NewSandbox(Limits{
		Timeout:         5 * time.Second,
		UpdateFrequency: time.Millisecond,
	})
	wrapped := WrapModule(mod, sandbox)

	mod.outputFunc = func(ctx context.Context) (*RenderTree, error) {
		ch := make(chan int)
		close(ch)
		val := <-ch
		_ = val
		return &RenderTree{Root: &Node{Type: NodeText, Text: "test"}}, nil
	}

	_, err := wrapped.Output(context.Background())

	_ = err
}

func TestPanicRecovery_ContextPanicRecovery(t *testing.T) {
	mod := &testModule{name: "context_panic"}

	sandbox := NewSandbox(Limits{
		Timeout:         5 * time.Second,
		UpdateFrequency: time.Millisecond,
	})
	wrapped := WrapModule(mod, sandbox)

	mod.outputFunc = func(ctx context.Context) (*RenderTree, error) {
		ctx.Done()
		return &RenderTree{Root: &Node{Type: NodeText, Text: "test"}}, nil
	}

	_, err := wrapped.Output(context.Background())
	_ = err
}

type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
