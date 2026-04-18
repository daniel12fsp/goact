package shared

import (
	"context"
	"sync"
	"time"

	module "my_bar/internal/bar/bar_components"
)

type TickFunc func(ctx context.Context) bool

type Poller struct {
	mu       sync.RWMutex
	host     module.ModuleHost
	stopChan chan struct{}
	interval time.Duration
	tick     TickFunc
}

func NewPoller(interval time.Duration, tick TickFunc) *Poller {
	if interval <= 0 {
		interval = time.Second
	}
	return &Poller{
		interval: interval,
		tick:     tick,
		stopChan: make(chan struct{}),
	}
}

func (p *Poller) Start(ctx context.Context, host module.ModuleHost) {
	p.mu.Lock()
	p.host = host
	p.stopChan = make(chan struct{})
	p.mu.Unlock()
	go p.loop(ctx)
}

func (p *Poller) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	select {
	case <-p.stopChan:
	default:
		close(p.stopChan)
	}
}

func (p *Poller) SetInterval(d time.Duration) {
	if d <= 0 {
		return
	}
	p.mu.Lock()
	p.interval = d
	p.mu.Unlock()
}

func (p *Poller) Interval() time.Duration {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.interval
}

func (p *Poller) RequestRender() {
	p.mu.RLock()
	host := p.host
	p.mu.RUnlock()
	if host != nil {
		host.Schedule(0, func() {})
	}
}

func (p *Poller) stopChannel() chan struct{} {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.stopChan
}

func (p *Poller) loop(ctx context.Context) {
	for {
		interval := p.Interval()
		if interval <= 0 {
			interval = time.Second
		}

		timer := time.NewTimer(interval)
		select {
		case <-p.stopChannel():
			if !timer.Stop() {
				<-timer.C
			}
			return
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return
		case <-timer.C:
			if p.tick != nil && p.tick(ctx) {
				p.RequestRender()
			}
		}
	}
}
