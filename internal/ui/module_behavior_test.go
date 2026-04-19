package ui

import (
	"context"
	"testing"

	module "my_bar/internal/bar/bar_components"
	dsl "my_bar/internal/dsl"
	uicomponent "my_bar/internal/ui/components"
)

func TestRenderBarWithModules_UsesRAMModuleOutput(t *testing.T) {
	tree, err := RenderBarWithModules(context.Background(), map[string]*module.RenderTree{
		"ram": {
			Root: &module.Node{Type: module.NodeText, Text: "ram-ok"},
		},
	})
	if err != nil {
		t.Fatalf("RenderBarWithModules() returned error: %v", err)
	}

	if !FindNodeByText(tree.Root, "ram-ok") {
		t.Fatal("expected ram module output to be present")
	}
	if FindNodeByText(tree.Root, "memory") {
		t.Fatal("did not expect fallback module text 'memory'")
	}
}

func TestFlattenRenderTree_PropagatesParentModuleName(t *testing.T) {
	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{
					Type:       module.NodeContainer,
					ModuleName: "workspace",
					Children: []*module.Node{
						{
							Type:         module.NodeText,
							Text:         "1",
							EventPayload: "1",
							Interactive:  true,
						},
					},
				},
			},
		},
	}

	flat := FlattenRenderTree(tree)
	if len(flat) != 1 {
		t.Fatalf("expected 1 flattened tree, got %d", len(flat))
	}
	if flat[0].Root == nil {
		t.Fatal("expected flattened root")
	}
	if flat[0].Root.ModuleName != "workspace" {
		t.Fatalf("expected module name 'workspace', got '%s'", flat[0].Root.ModuleName)
	}
}

func TestRenderBarWithLifecycle_PanicsWhenModuleKindMissing(t *testing.T) {
	root := dsl.Window(nil,
		dsl.Flex(nil,
			dsl.El("module", map[string]any{"name": "workspace"}),
		),
	)

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic when module componentKind is missing")
		}
	}()

	_ = uicomponent.RenderElementTree(context.Background(), toComponentElement(root), nil, nil)
}

func TestRenderBarWithLifecycle_PanicsWhenModuleKindUnknown(t *testing.T) {
	root := dsl.Window(nil,
		dsl.Flex(nil,
			dsl.El("module", map[string]any{"name": "workspace", propComponentKind: "unknown"}),
		),
	)

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic when module componentKind is unknown")
		}
	}()

	_ = uicomponent.RenderElementTree(context.Background(), toComponentElement(root), nil, nil)
}
