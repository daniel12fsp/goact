package bar

import (
	"context"
	"testing"

	"my_bar/internal/bar_components"
	"my_bar/internal/render"
)

func TestBuildTreeLayoutUnits_UsesTreeIndicesAndFlexOrder(t *testing.T) {
	b := &Bar{
		justifyContent: "space-between",
		parsedOrder: []orderItem{
			{name: "workspace", flex: 0},
			{name: "", flex: 1, isGroup: true, children: []orderItem{{name: "cpu"}, {name: "disk"}}},
		},
	}

	trees := []*module.RenderTree{
		{Root: &module.Node{Type: module.NodeText, Text: "w", ModuleName: "workspace"}},
		{Root: &module.Node{Type: module.NodeContainer}},
	}

	units := b.buildTreeLayoutUnits(trees)
	if len(units) != 2 {
		t.Fatalf("expected 2 units, got %d", len(units))
	}

	if len(units[0].ModuleIndices) != 1 || units[0].ModuleIndices[0] != 0 {
		t.Fatalf("first unit indices = %v, want [0]", units[0].ModuleIndices)
	}
	if units[0].Name != "workspace" || units[0].Flex != 0 {
		t.Errorf("first unit = (name=%q, flex=%d), want (workspace, 0)", units[0].Name, units[0].Flex)
	}

	if len(units[1].ModuleIndices) != 1 || units[1].ModuleIndices[0] != 1 {
		t.Fatalf("second unit indices = %v, want [1]", units[1].ModuleIndices)
	}
	if units[1].Name != "group" || units[1].Flex != 1 {
		t.Errorf("second unit = (name=%q, flex=%d), want (group, 1)", units[1].Name, units[1].Flex)
	}
}

func TestApplyModulePositionsFromRegions_UsesLeftMostRegion(t *testing.T) {
	workspace := &positionCaptureModule{name: "workspace"}
	cpu := &positionCaptureModule{name: "cpu"}

	b := &Bar{modules: []module.Module{workspace, cpu}}
	regions := []render.ClickRegion{
		{ModuleName: "workspace", X: 120},
		{ModuleName: "workspace", X: 80},
		{ModuleName: "cpu", X: 400},
		{ModuleName: "", X: 5},
	}

	b.applyModulePositionsFromRegions(regions)

	if workspace.position != 80 {
		t.Errorf("workspace position = %d, want 80", workspace.position)
	}
	if cpu.position != 400 {
		t.Errorf("cpu position = %d, want 400", cpu.position)
	}
}

type positionCaptureModule struct {
	name     string
	position int
}

func (m *positionCaptureModule) Name() string {
	return m.name
}

func (m *positionCaptureModule) Capabilities() []module.Capability {
	return nil
}

func (m *positionCaptureModule) Render(ctx context.Context) (*module.RenderTree, error) {
	return &module.RenderTree{Root: &module.Node{Type: module.NodeText, Text: m.name, ModuleName: m.name}}, nil
}

func (m *positionCaptureModule) Start(ctx context.Context, host module.ModuleHost) error {
	return nil
}

func (m *positionCaptureModule) Stop() error {
	return nil
}

func (m *positionCaptureModule) SetPosition(x int) {
	m.position = x
}

func (m *positionCaptureModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}
