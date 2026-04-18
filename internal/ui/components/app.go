package components

import (
	"context"
	"sync"
)

type Application struct {
	Registry *Registry

	updates  chan struct{}
	OnUpdate func()

	ctx    context.Context
	cancel context.CancelFunc

	triggerOnce sync.Map
}

func NewApplication() *Application {
	ctx, cancel := context.WithCancel(context.Background())
	return &Application{
		Registry: NewRegistry(),
		updates:  make(chan struct{}, 1),
		ctx:      ctx,
		cancel:   cancel,
	}
}

func (a *Application) Context() context.Context {
	return a.ctx
}

func (a *Application) RequestUpdate() {
	select {
	case a.updates <- struct{}{}:
	default:
	}
}

func (a *Application) RunUpdateLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.ctx.Done():
			return
		case <-a.updates:
			if a.OnUpdate != nil {
				a.OnUpdate()
			}
		}
	}
}

func (a *Application) Close() error {
	a.cancel()
	return nil
}
