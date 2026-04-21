package ui

import (
	"context"
	"testing"

	"my_bar/internal/bar/components/ram"
	dsl "my_bar/internal/ui_toolkit/dsl"
	uicomponent "my_bar/internal/ui_toolkit/ui/components"
)

func TestRenderBarWithModules_UsesRAMModuleOutput(t *testing.T) {
	tree, err := RenderBarWithModules(context.Background(), map[string]*uicomponent.RenderTree{
		"ram": {
			Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeText, Text: "ram-ok"},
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
	tree := &uicomponent.RenderTree{
		Root: &uicomponent.RenderNode{
			Type: uicomponent.RenderNodeContainer,
			Children: []*uicomponent.RenderNode{
				{
					Type:       uicomponent.RenderNodeContainer,
					ModuleName: "workspace",
					Children: []*uicomponent.RenderNode{
						{
							Type:         uicomponent.RenderNodeText,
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

func TestRenderBarWithLifecycle_UsesConstructor(t *testing.T) {
	root := dsl.Window(nil,
		dsl.Flex(nil,
			dsl.RAM(nil, ram.New()),
		),
	)

	tree := uicomponent.RenderElementTree(context.Background(), toComponentElement(root), nil, nil)
	if tree == nil {
		t.Fatal("expected render tree")
	}
}
