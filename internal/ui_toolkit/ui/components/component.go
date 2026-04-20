package components

import (
	"context"
	flex "my_bar/internal/ui_toolkit/flex"
)

type Component interface {
	Trigger(ctx context.Context, requestUpdate func())
	Render(ctx context.Context) (*RenderTree, error)
	GetLayout() flex.Item
	Handle(ctx context.Context, ev Event) bool
}

type KeyHandler interface {
	OnKeyPress(ctx context.Context, ev Event) bool
}
