package components

import (
	"context"

	"my_bar/internal/flex"
	"my_bar/internal/bar_components"
)

type Component interface {
	Trigger(ctx context.Context, requestUpdate func())
	Render(ctx context.Context) (*module.RenderTree, error)
	GetLayout() flex.Item
	Handle(ctx context.Context, ev Event) bool
}

type KeyHandler interface {
	OnKeyPress(ctx context.Context, ev Event) bool
}
