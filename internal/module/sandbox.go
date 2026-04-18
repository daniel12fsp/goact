package module

import (
	"context"
	"errors"
	"fmt"
	"io"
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

type capabilityWrappedModule struct {
	module       Module
	sandbox      *Sandbox
	capabilities []Capability
	host         ModuleHost
}

func WrapModuleWithCaps(module Module, capabilities []Capability, sandbox *Sandbox) Module {
	if sandbox == nil {
		sandbox = NewSandbox(Limits{})
	}
	return &capabilityWrappedModule{
		module:       module,
		sandbox:      sandbox,
		capabilities: capabilities,
	}
}

func (w *wrappedModule) Name() string {
	return w.module.Name()
}

func (w *wrappedModule) Capabilities() []Capability {
	return w.module.Capabilities()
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

func (w *wrappedModule) SetPosition(x int) {
	w.module.SetPosition(x)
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

type capabilityHost struct {
	capabilities map[Capability]bool
	privileged   ModuleHost
}

func newCapabilityHost(capabilities []Capability, privileged ModuleHost) *capabilityHost {
	caps := make(map[Capability]bool)
	for _, cap := range capabilities {
		caps[cap] = true
	}
	return &capabilityHost{
		capabilities: caps,
		privileged:   privileged,
	}
}

func (h *capabilityHost) hasCapability(cap Capability) bool {
	return h.capabilities[cap]
}

func (h *capabilityHost) OpenConfig(path string) (io.ReadCloser, error) {
	if !h.hasCapability(CapFilesystem) {
		return nil, errors.New("capability denied: filesystem access required")
	}
	if h.privileged == nil {
		return nil, errors.New("no host available")
	}
	return h.privileged.OpenConfig(path)
}

func (h *capabilityHost) Subscribe(events ...EventType) <-chan Event {
	if h.privileged == nil {
		ch := make(chan Event)
		return ch
	}
	return h.privileged.Subscribe(events...)
}

func (h *capabilityHost) Schedule(d time.Duration, fn func()) {
	if h.privileged != nil {
		h.privileged.Schedule(d, fn)
	}
}

func (h *capabilityHost) GetWindow() WindowHandle {
	if h.privileged != nil {
		return h.privileged.GetWindow()
	}
	return nil
}

func (h *capabilityHost) GetBarHeight() int {
	if h.privileged != nil {
		return h.privileged.GetBarHeight()
	}
	return 0
}

func (w *capabilityWrappedModule) Name() string {
	return w.module.Name()
}

func (w *capabilityWrappedModule) Capabilities() []Capability {
	return w.capabilities
}

func (w *capabilityWrappedModule) Render(ctx context.Context) (*RenderTree, error) {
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

func (w *capabilityWrappedModule) Start(ctx context.Context, host ModuleHost) error {
	if w.sandbox.stopped.Load() {
		return errors.New("sandbox stopped")
	}

	defer func() {
		if r := recover(); r != nil {
			atomic.AddInt64(&w.sandbox.panicCount, 1)
		}
	}()

	capHost := newCapabilityHost(w.capabilities, host)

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
		resultCh <- w.module.Start(ctx, capHost)
	}()

	select {
	case err := <-resultCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (w *capabilityWrappedModule) Stop() error {
	w.sandbox.stopped.Store(true)

	defer func() {
		if r := recover(); r != nil {
			atomic.AddInt64(&w.sandbox.panicCount, 1)
		}
	}()

	return w.module.Stop()
}

func (w *capabilityWrappedModule) SetPosition(x int) {
	w.module.SetPosition(x)
}

func (w *wrappedModule) HandleEvent(ctx context.Context, ev UIEvent) bool {
	return w.module.HandleEvent(ctx, ev)
}

func (w *capabilityWrappedModule) HandleEvent(ctx context.Context, ev UIEvent) bool {
	return w.module.HandleEvent(ctx, ev)
}
