package components

import (
	"context"

	flex "my_bar/internal/ui_toolkit/flex"
)

type ContainerComponent struct{}

func NewContainerComponent() *ContainerComponent {
	return &ContainerComponent{}
}

func (c *ContainerComponent) Trigger(_ context.Context, _ func()) {}

func (c *ContainerComponent) Render(_ context.Context) (*RenderTree, error) {
	return nil, nil
}

func (c *ContainerComponent) GetLayout() flex.Item {
	return flex.Item{}
}

func (c *ContainerComponent) Handle(_ context.Context, _ Event) bool {
	return false
}
