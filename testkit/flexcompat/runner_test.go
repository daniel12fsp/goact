package flexcompat

import (
	"encoding/json"
	"testing"
)

func TestBuildFlexTree_SimpleRow(t *testing.T) {
	tree := FlexTreeNode{
		Kind: "row",
		ContainerOptions: &ContainerOptions{
			Width:  "400px",
			Height: "200px",
		},
		Children: []FlexTreeNode{
			{
				Kind: "rect",
				ItemOptions: &ItemOptions{
					Grow: "1",
				},
			},
			{
				Kind: "rect",
				ItemOptions: &ItemOptions{
					Grow: "1",
				},
			},
		},
	}

	n, err := BuildFlexTree(tree)
	if err != nil {
		t.Fatalf("BuildFlexTree failed: %v", err)
	}
	if n == nil {
		t.Fatal("expected non-nil render node")
	}
	if len(n.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(n.Children))
	}
}

func TestBuildFlexTree_SimpleCol(t *testing.T) {
	tree := FlexTreeNode{
		Kind: "col",
		ContainerOptions: &ContainerOptions{
			Width:  "200px",
			Height: "400px",
		},
		Children: []FlexTreeNode{
			{
				Kind: "rect",
				ItemOptions: &ItemOptions{
					Grow: "1",
				},
			},
			{
				Kind: "text",
				Text: "hello",
			},
		},
	}

	n, err := BuildFlexTree(tree)
	if err != nil {
		t.Fatalf("BuildFlexTree failed: %v", err)
	}
	if n == nil {
		t.Fatal("expected non-nil render node")
	}
	if len(n.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(n.Children))
	}
	// Second child should be a text node.
	if n.Children[1].Text != "hello" {
		t.Errorf("expected child[1] text %q, got %q", "hello", n.Children[1].Text)
	}
}

func TestBuildFlexTree_InvalidKind(t *testing.T) {
	tree := FlexTreeNode{
		Kind: "unknown",
	}
	_, err := BuildFlexTree(tree)
	if err == nil {
		t.Fatal("expected error for unknown kind, got nil")
	}
}

func TestBuildFlexTree_ContainerWithContainerChild(t *testing.T) {
	tree := FlexTreeNode{
		Kind: "col",
		ContainerOptions: &ContainerOptions{
			Width:  "400px",
			Height: "400px",
		},
		Children: []FlexTreeNode{
			{
				Kind: "row",
				ContainerOptions: &ContainerOptions{
					Height: "200px",
				},
				Children: []FlexTreeNode{
					{
						Kind:        "rect",
						ItemOptions: &ItemOptions{Grow: "1"},
					},
					{
						Kind:        "rect",
						ItemOptions: &ItemOptions{Grow: "1"},
					},
				},
			},
		},
	}
	n, err := BuildFlexTree(tree)
	if err != nil {
		t.Fatalf("BuildFlexTree failed: %v", err)
	}
	if n == nil {
		t.Fatal("expected non-nil render node")
	}
	if len(n.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(n.Children))
	}
	inner := n.Children[0]
	if len(inner.Children) != 2 {
		t.Fatalf("expected inner container to have 2 children, got %d", len(inner.Children))
	}
}

func TestTemplateFor_BasicFixture(t *testing.T) {
	fx := FixtureEntry{
		ID:       "test-template",
		Source:   "local:t",
		Status:   StatusSupported,
		Viewport: Viewport{Width: 400, Height: 200},
		Tree: json.RawMessage(`{
			"kind": "row",
			"containerOptions": {
				"width": "400px",
				"height": "200px"
			},
			"children": [
				{
					"kind": "rect",
					"itemOptions": { "grow": "1" }
				},
				{
					"kind": "rect",
					"itemOptions": { "grow": "1" }
				}
			]
		}`),
		ExpectedRects: []ExpectedRect{
			{X: 0, Y: 0, Width: 200, Height: 200},
			{X: 200, Y: 0, Width: 200, Height: 200},
		},
		GoldenPath: "testdata/golden/flex_compat/test-template.png",
		X11Parity:  true,
	}

	n, err := TemplateFor(fx)
	if err != nil {
		t.Fatalf("TemplateFor failed: %v", err)
	}
	if n == nil {
		t.Fatal("expected non-nil render node")
	}
	if len(n.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(n.Children))
	}
}

func TestTemplateFor_InvalidTreeJSON(t *testing.T) {
	fx := FixtureEntry{
		ID:            "bad-tree",
		Source:        "local:t",
		Status:        StatusSupported,
		Viewport:      Viewport{Width: 100, Height: 100},
		Tree:          json.RawMessage(`{invalid`),
		ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 50, Height: 50}},
		GoldenPath:    "bad.png",
	}
	_, err := TemplateFor(fx)
	if err == nil {
		t.Fatal("expected error for invalid tree JSON, got nil")
	}
}

func TestBuildFromFixture_Valid(t *testing.T) {
	fx := FixtureEntry{
		ID:       "build-test",
		Source:   "local:t",
		Status:   StatusSupported,
		Viewport: Viewport{Width: 200, Height: 100},
		Tree: json.RawMessage(`{
			"kind": "row",
			"containerOptions": {
				"width": "200px",
				"height": "100px"
			},
			"children": [
				{
					"kind": "rect",
					"itemOptions": { "grow": "1" }
				}
			]
		}`),
		ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 200, Height: 100}},
		GoldenPath:    "testdata/golden/flex_compat/build-test.png",
		X11Parity:     true,
	}
	n, err := BuildFromFixture(fx)
	if err != nil {
		t.Fatalf("BuildFromFixture failed: %v", err)
	}
	if n == nil {
		t.Fatal("expected non-nil render node")
	}
	if len(n.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(n.Children))
	}
}

func TestBuildFlexTree_WithItemOptions(t *testing.T) {
	tree := FlexTreeNode{
		Kind: "row",
		ContainerOptions: &ContainerOptions{
			Width:  "300px",
			Height: "100px",
		},
		Children: []FlexTreeNode{
			{
				Kind: "rect",
				ItemOptions: &ItemOptions{
					Width:  "100px",
					Height: "100px",
				},
			},
			{
				Kind: "text",
				Text: "hello",
				ItemOptions: &ItemOptions{
					Width:  "100px",
					Height: "100px",
				},
			},
		},
	}

	n, err := BuildFlexTree(tree)
	if err != nil {
		t.Fatalf("BuildFlexTree failed: %v", err)
	}
	if n == nil {
		t.Fatal("expected non-nil render node")
	}
	if len(n.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(n.Children))
	}
}

func TestBuildFlexTree_WithContainerOptions(t *testing.T) {
	tree := FlexTreeNode{
		Kind: "row",
		ContainerOptions: &ContainerOptions{
			Width:          "400px",
			Height:         "200px",
			JustifyContent: "center",
			AlignItems:     "center",
			Direction:      "row",
			Wrap:           "nowrap",
			Gap:            "0px",
		},
		Children: []FlexTreeNode{
			{
				Kind: "rect",
				ItemOptions: &ItemOptions{
					Width:  "100px",
					Height: "100px",
				},
			},
		},
	}

	n, err := BuildFlexTree(tree)
	if err != nil {
		t.Fatalf("BuildFlexTree failed: %v", err)
	}
	if n == nil {
		t.Fatal("expected non-nil render node")
	}
	if len(n.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(n.Children))
	}
}

func TestBuildFlexTree_BareLeaf(t *testing.T) {
	// A leaf node without a container should still build.
	tree := FlexTreeNode{
		Kind: "rect",
	}
	n, err := BuildFlexTree(tree)
	if err != nil {
		t.Fatalf("BuildFlexTree failed for bare leaf: %v", err)
	}
	if n == nil {
		t.Fatal("expected non-nil render node")
	}
}

func TestBuildFlexTree_BareLeafWithItemOptions(t *testing.T) {
	// A leaf node with item options but no container.
	tree := FlexTreeNode{
		Kind: "rect",
		ItemOptions: &ItemOptions{
			Grow:  "1",
			Order: "1",
		},
	}
	n, err := BuildFlexTree(tree)
	if err != nil {
		t.Fatalf("BuildFlexTree failed for bare leaf with options: %v", err)
	}
	if n == nil {
		t.Fatal("expected non-nil render node")
	}
}
