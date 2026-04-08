package space

import (
	"context"

	"my_bar/internal/module"
	"my_bar/internal/registry"
)

type SpaceModule struct{}

func init() {
	registry.Register("space", New)
}

func New() module.Module {
	return &SpaceModule{}
}

func (m *SpaceModule) Name() string {
	return "space"
}

func (m *SpaceModule) Capabilities() []module.Capability {
	return nil
}

func (m *SpaceModule) Output(ctx context.Context) (*module.RenderTree, error) {
	return &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Style: module.Style{
				Margin:  [4]int{0, 0, 0, 0},
				Padding: [4]int{0, 0, 0, 0},
			},
		},
	}, nil
}

func (m *SpaceModule) Start(ctx context.Context, host module.ModuleHost) error {
	return nil
}

func (m *SpaceModule) Stop() error {
	return nil
}

func (m *SpaceModule) SetPosition(x int) {}
