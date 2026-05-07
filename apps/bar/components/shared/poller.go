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

// Poller manages repetitive polling with a configurable interval.
type Poller struct {
	mu      sync.Mutex
	cancel  context.CancelFunc
	done    <-chan struct{}
	polling bool
	wg      sync.WaitGroup
}

// Start initializes the poller with the given context.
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

// Stop cancels the poller and waits for the polling goroutine to finish.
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

// Trigger starts or restarts periodic polling with the given refresh function.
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

	callIfNotNil(refresh)
	callIfNotNil(requestUpdate)

	if interval <= 0 {
		interval = fallbackInterval
	}

	go p.pollLoop(done, interval, refresh, requestUpdate)
}

func callIfNotNil(fn func()) {
	if fn != nil {
		fn()
	}
}

func (p *Poller) pollLoop(done <-chan struct{}, interval time.Duration, refresh func(), requestUpdate func()) {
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
			callIfNotNil(refresh)
			callIfNotNil(requestUpdate)
		}
	}
}
