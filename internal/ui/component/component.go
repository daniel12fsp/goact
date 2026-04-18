package component

import (
	"context"

	"my_bar/internal/flex"
)

type Component interface {
	Trigger(ctx context.Context, requestUpdate func())
	Render(ctx context.Context) *Node
	GetLayout() flex.Item
	Handle(ctx context.Context, ev Event) bool
}

type KeyHandler interface {
	OnKeyPress(ctx context.Context, ev Event) bool
}
