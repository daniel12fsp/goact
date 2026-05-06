package shared

import (
	"context"
	"sync"
	"time"
)

// isDone checks whether the given done channel is ready to receive.
// Extracted for testability of the inner select in the polling loop.
func isDone(done <-chan struct{}) bool {
	select {
	case <-done:
		return true
	default:
		return false
	}
}

type Poller struct {
	mu      sync.Mutex
	cancel  context.CancelFunc
	done    <-chan struct{}
	polling bool
	wg      sync.WaitGroup
}

func (p *Poller) Start(ctx context.Context) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cancel != nil {
		return
	}
	runCtx, cancel := context.WithCancel(ctx)
	p.cancel = cancel
	p.done = runCtx.Done()
}

func (p *Poller) Stop() {
	p.mu.Lock()
	cancel := p.cancel
	p.cancel = nil
	p.done = nil
	p.mu.Unlock()

	if cancel == nil {
		return
	}

	cancel()
	p.wg.Wait()

	p.mu.Lock()
	p.polling = false
	p.mu.Unlock()
}

func (p *Poller) Trigger(ctx context.Context, interval, fallbackInterval time.Duration, refresh func(), requestUpdate func()) {
	p.mu.Lock()
	if p.cancel == nil {
		var cancel context.CancelFunc
		runCtx, cancel := context.WithCancel(ctx)
		p.cancel = cancel
		p.done = runCtx.Done()
	}
	done := p.done
	if p.polling {
		p.mu.Unlock()
		return
	}
	p.polling = true
	p.wg.Add(1)
	p.mu.Unlock()

	if refresh != nil {
		refresh()
	}
	if requestUpdate != nil {
		requestUpdate()
	}

	if interval <= 0 {
		interval = fallbackInterval
	}

	go func() {
		defer p.wg.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				if isDone(done) {
					return
				}
				if refresh != nil {
					refresh()
				}
				if requestUpdate != nil {
					requestUpdate()
				}
			}
		}
	}()
}
