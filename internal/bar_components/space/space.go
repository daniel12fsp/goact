package space

import (
	"context"
	"strconv"

	"my_bar/internal/config"
	"my_bar/internal/flex"
	"my_bar/internal/bar_components"
	"my_bar/internal/registry"
	"my_bar/internal/ui/components"
)

type SpaceModule struct {
	background *module.Color
}

var _ components.Component = (*SpaceModule)(nil)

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

func (m *SpaceModule) Configure(cfg interface{}) error {
	if cfg == nil {
		return nil
	}

	spaceCfg, ok := cfg.(*config.SpaceConfig)
	if !ok {
		return nil
	}

	if spaceCfg.Background != "" {
		color, err := parseHexColor(spaceCfg.Background)
		if err == nil {
			m.background = color
		}
	}
	return nil
}

func parseHexColor(hex string) (*module.Color, error) {
	if len(hex) == 0 || hex[0] != '#' {
		return nil, nil
	}

	hex = hex[1:]
	if len(hex) != 6 && len(hex) != 8 {
		return nil, nil
	}

	r, err := strconv.ParseUint(hex[0:2], 16, 8)
	if err != nil {
		return nil, err
	}
	g, err := strconv.ParseUint(hex[2:4], 16, 8)
	if err != nil {
		return nil, err
	}
	b, err := strconv.ParseUint(hex[4:6], 16, 8)
	if err != nil {
		return nil, err
	}

	a := uint8(255)
	if len(hex) == 8 {
		aVal, err := strconv.ParseUint(hex[6:8], 16, 8)
		if err == nil {
			a = uint8(aVal)
		}
	}

	return &module.Color{
		R: uint8(r),
		G: uint8(g),
		B: uint8(b),
		A: a,
	}, nil
}

func (m *SpaceModule) Render(ctx context.Context) (*module.RenderTree, error) {
	return &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Style: module.Style{
				Flex:       1,
				Background: m.background,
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

func (m *SpaceModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

func (m *SpaceModule) Trigger(ctx context.Context, requestUpdate func()) {
	_ = ctx
	if requestUpdate != nil {
		requestUpdate()
	}
}

func (m *SpaceModule) GetLayout() flex.Item {
	return flex.Item{}
}

func (m *SpaceModule) Handle(ctx context.Context, ev components.Event) bool {
	return m.HandleEvent(ctx, module.UIEvent{
		Type:   module.UIEventType(ev.Type),
		Target: module.WindowHandle(ev.Target),
		X:      ev.X,
		Y:      ev.Y,
		KeySym: ev.KeySym,
	})
}
