package components

import (
	"context"
	"sync"

	flex "my_bar/internal/ui_toolkit/flex"
)

type Visualization struct {
	renderFn func(context.Context) *RenderTree

	mu   sync.RWMutex
	tree *RenderTree
}

func NewVisualization(renderFn func(context.Context) *RenderTree) *Visualization {
	return &Visualization{renderFn: renderFn}
}

func (v *Visualization) Trigger(_ context.Context, requestUpdate func()) {
	if requestUpdate != nil {
		requestUpdate()
	}
}

func (v *Visualization) Render(ctx context.Context) (*RenderTree, error) {
	if v.renderFn == nil {
		return nil, nil
	}
	tree := v.renderFn(ctx)
	v.mu.Lock()
	v.tree = tree
	v.mu.Unlock()
	return tree, nil
}

func (v *Visualization) LastRenderTree() *RenderTree {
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
