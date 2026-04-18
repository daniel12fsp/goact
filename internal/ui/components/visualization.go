package components

import (
	"context"
	"sync"

	"my_bar/internal/flex"
	"my_bar/internal/bar_components"
)

type Visualization struct {
	renderFn func(context.Context) *module.RenderTree

	mu   sync.RWMutex
	tree *module.RenderTree
}

func NewVisualization(renderFn func(context.Context) *module.RenderTree) *Visualization {
	return &Visualization{renderFn: renderFn}
}

func (v *Visualization) Trigger(_ context.Context, requestUpdate func()) {
	if requestUpdate != nil {
		requestUpdate()
	}
}

func (v *Visualization) Render(ctx context.Context) (*module.RenderTree, error) {
	if v.renderFn == nil {
		return nil, nil
	}
	tree := v.renderFn(ctx)
	v.mu.Lock()
	v.tree = tree
	v.mu.Unlock()
	return tree, nil
}

func (v *Visualization) LastRenderTree() *module.RenderTree {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.tree
}

func (v *Visualization) GetLayout() flex.Item {
	return flex.Item{}
}

func (v *Visualization) Handle(_ context.Context, _ Event) bool {
	return false
}
