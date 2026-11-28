package searchtower

import (
	"context"
	"sync"
	"time"

	"toolkit/log"
	"toolkit/render"
)

// AsyncIconProvider never performs filesystem work on the render thread. One
// bounded worker resolves requested (visible) icons; queued keys are deduplicated.
type AsyncIconProvider struct {
	ctx      context.Context
	cancel   context.CancelFunc
	done     chan struct{}
	requests chan iconKey
	resolver ContextIconResolver
	ready    func()
	mu       sync.Mutex
	cache    map[iconKey]render.DrawableImage
	pending  map[iconKey]bool
}

// NewAsyncIconProvider starts a cancellable worker owned by the caller. Stop must
// be called before releasing the runtime used by ready.
func NewAsyncIconProvider(ctx context.Context, resolver ContextIconResolver, ready func()) *AsyncIconProvider {
	ctx, cancel := context.WithCancel(ctx)
	p := &AsyncIconProvider{ctx: ctx, cancel: cancel, done: make(chan struct{}), requests: make(chan iconKey, 32), resolver: resolver, ready: ready,
		cache: make(map[iconKey]render.DrawableImage), pending: make(map[iconKey]bool)}
	go p.run()
	return p
}

// GetImage returns an immediate fallback on a cache miss. A full queue is retried
// by a later frame rather than blocking input or creating another goroutine.
func (p *AsyncIconProvider) GetImage(name string, size int) (render.DrawableImage, error) {
	if size <= 0 {
		size = 20
	}
	key := iconKey{name: name, size: size}
	p.mu.Lock()
	defer p.mu.Unlock()
	if img, ok := p.cache[key]; ok {
		return img, nil
	}
	fallback := render.NewStaticImage(fallbackIcon(size))
	if !p.pending[key] && p.ctx.Err() == nil {
		select {
		case p.requests <- key:
			p.pending[key] = true
		default:
		}
	}
	return fallback, nil
}

// Stop cancels traversal and joins the worker. It is safe to call repeatedly.
func (p *AsyncIconProvider) Stop() { p.cancel(); <-p.done }

func (p *AsyncIconProvider) run() {
	defer close(p.done)
	for {
		select {
		case <-p.ctx.Done():
			return
		case key := <-p.requests:
			if p.ctx.Err() != nil {
				return
			}
			p.resolve(key)
		}
	}
}

func (p *AsyncIconProvider) resolve(key iconKey) {
	started := time.Now()
	img := fallbackIcon(key.size)
	var drawable render.DrawableImage = render.NewStaticImage(img)
	if p.resolver != nil {
		if resolved := p.resolver.ResolveContext(p.ctx, key.name, "", key.size); resolved != nil {
			drawable = render.NewStaticImage(resolved)
		}
	}
	if p.ctx.Err() != nil {
		return
	}
	p.mu.Lock()
	p.cache[key] = drawable
	delete(p.pending, key)
	p.mu.Unlock()
	log.Debug("search_tower: icon resolved", "name", key.name, "size", key.size, "elapsed", time.Since(started))
	if p.ready != nil {
		p.ready()
	}
}
