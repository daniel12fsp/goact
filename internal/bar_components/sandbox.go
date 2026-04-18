package module

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type Limits struct {
	MaxGoroutines   int
	MemoryBytes     int64
	UpdateFrequency time.Duration
	Timeout         time.Duration
}

type Sandbox struct {
	limits       Limits
	semaphore    chan struct{}
	activeCount  int64
	panicCount   int64
	lastUpdateMu sync.Mutex
	lastUpdate   time.Time
	module       Module
	stopped      atomic.Bool
}

func NewSandbox(limits Limits) *Sandbox {
	if limits.MaxGoroutines <= 0 {
		limits.MaxGoroutines = 10
	}
	if limits.MemoryBytes <= 0 {
		limits.MemoryBytes = 100 * 1024 * 1024
	}
	if limits.UpdateFrequency <= 0 {
		limits.UpdateFrequency = 100 * time.Millisecond
	}
	if limits.Timeout <= 0 {
		limits.Timeout = 5 * time.Second
	}

	return &Sandbox{
		limits:    limits,
		semaphore: make(chan struct{}, limits.MaxGoroutines),
	}
}

type wrappedModule struct {
	module  Module
	sandbox *Sandbox
}

func WrapModule(module Module, sandbox *Sandbox) Module {
	if sandbox == nil {
		sandbox = NewSandbox(Limits{})
	}
	return &wrappedModule{
		module:  module,
		sandbox: sandbox,
	}
}

func (w *wrappedModule) Name() string {
	return w.module.Name()
}

func (w *wrappedModule) Render(ctx context.Context) (*RenderTree, error) {
	if w.sandbox.stopped.Load() {
		return nil, errors.New("sandbox stopped")
	}

	w.sandbox.lastUpdateMu.Lock()
	since := time.Since(w.sandbox.lastUpdate)
	w.sandbox.lastUpdateMu.Unlock()
	if since < w.sandbox.limits.UpdateFrequency {
		time.Sleep(w.sandbox.limits.UpdateFrequency - since)
	}

	defer atomic.AddInt64(&w.sandbox.activeCount, -1)
	if atomic.AddInt64(&w.sandbox.activeCount, 1) > int64(w.sandbox.limits.MaxGoroutines) {
		return nil, errors.New("goroutine limit exceeded")
	}

	select {
	case w.sandbox.semaphore <- struct{}{}:
		defer func() { <-w.sandbox.semaphore }()
	default:
		return nil, errors.New("goroutine limit exceeded")
	}

	defer func() {
		if r := recover(); r != nil {
			atomic.AddInt64(&w.sandbox.panicCount, 1)
		}
	}()

	ctx, cancel := context.WithTimeout(ctx, w.sandbox.limits.Timeout)
	defer cancel()

	resultCh := make(chan struct {
		tree *RenderTree
		err  error
	})

	go func() {
		defer func() {
			if r := recover(); r != nil {
				atomic.AddInt64(&w.sandbox.panicCount, 1)
				resultCh <- struct {
					tree *RenderTree
					err  error
				}{nil, fmt.Errorf("panic recovered: %v", r)}
			}
		}()
		tree, err := w.module.Render(ctx)
		resultCh <- struct {
			tree *RenderTree
			err  error
		}{tree, err}
	}()

	select {
	case result := <-resultCh:
		w.sandbox.lastUpdateMu.Lock()
		w.sandbox.lastUpdate = time.Now()
		w.sandbox.lastUpdateMu.Unlock()
		return result.tree, result.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (w *wrappedModule) Start(ctx context.Context, host ModuleHost) error {
	if w.sandbox.stopped.Load() {
		return errors.New("sandbox stopped")
	}

	defer func() {
		if r := recover(); r != nil {
			atomic.AddInt64(&w.sandbox.panicCount, 1)
		}
	}()

	ctx, cancel := context.WithTimeout(ctx, w.sandbox.limits.Timeout)
	defer cancel()

	resultCh := make(chan error, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				atomic.AddInt64(&w.sandbox.panicCount, 1)
				resultCh <- fmt.Errorf("panic recovered: %v", r)
			}
		}()
		resultCh <- w.module.Start(ctx, host)
	}()

	select {
	case err := <-resultCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (w *wrappedModule) Stop() error {
	w.sandbox.stopped.Store(true)

	defer func() {
		if r := recover(); r != nil {
			atomic.AddInt64(&w.sandbox.panicCount, 1)
		}
	}()

	return w.module.Stop()
}

func (s *Sandbox) ActiveGoroutines() int64 {
	return atomic.LoadInt64(&s.activeCount)
}

func (s *Sandbox) PanicCount() int64 {
	return atomic.LoadInt64(&s.panicCount)
}

func (s *Sandbox) ResetPanicCount() {
	atomic.StoreInt64(&s.panicCount, 0)
}

func (w *wrappedModule) HandleEvent(ctx context.Context, ev UIEvent) bool {
	return w.module.HandleEvent(ctx, ev)
}
