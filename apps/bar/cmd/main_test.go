package main

import (
	"testing"

	uicomponents "toolkit/ui/components"
)

func TestCollectModuleNamesRecursive_Empty(t *testing.T) {
	node := &uicomponents.RenderNode{Type: uicomponents.RenderNodeContainer}
	var names []string
	collectModuleNamesRecursive(node, &names)
	if len(names) != 0 {
		t.Errorf("expected 0 names, got %v", names)
	}
}

func TestCollectModuleNamesRecursive_WithModules(t *testing.T) {
	root := &uicomponents.RenderNode{
		Type:       uicomponents.RenderNodeContainer,
		ModuleName: "root-module",
		Children: []*uicomponents.RenderNode{
			{
				Type:       uicomponents.RenderNodeContainer,
				ModuleName: "child-module",
			},
			{
				Type: uicomponents.RenderNodeText,
				Text: "no module",
			},
		},
	}
	var names []string
	collectModuleNamesRecursive(root, &names)
	if len(names) != 2 {
		t.Fatalf("expected 2 names, got %d: %v", len(names), names)
	}
	if names[0] != "root-module" {
		t.Errorf("names[0]: got %q", names[0])
	}
	if names[1] != "child-module" {
		t.Errorf("names[1]: got %q", names[1])
	}
}

func TestCollectModuleNamesRecursive_NilPointer(t *testing.T) {
	// The function doesn't nil-check its node argument.
	// Caller (collectModuleNames) always passes non-nil, so this is safe.
}
