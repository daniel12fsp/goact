package components

import (
	"context"
	"errors"
	"testing"

	flex "my_bar/internal/ui_toolkit/flex"
)

type renderTreeComponent struct {
	tree *RenderTree
	err  error
}

func (c *renderTreeComponent) Trigger(_ context.Context, _ func()) {}

func (c *renderTreeComponent) Render(_ context.Context) (*RenderTree, error) {
	return c.tree, c.err
}

func (c *renderTreeComponent) GetLayout() flex.Item { return flex.Item{} }

func (c *renderTreeComponent) Handle(_ context.Context, _ Event) bool { return false }

func TestRenderNodeTree_UsesComponentRoot(t *testing.T) {
	root := NewNode("root", "module", &renderTreeComponent{tree: &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: "ok"}}})

	tree := RenderNodeTree(context.Background(), nil, root)
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil render tree")
	}
	if tree.Root.Type != RenderNodeText || tree.Root.Text != "ok" {
		t.Fatalf("unexpected root: type=%v text=%q", tree.Root.Type, tree.Root.Text)
	}
}

func TestRenderNodeTree_FallsBackToChildren(t *testing.T) {
	root := NewNode("root", "container", nil)
	root.AddChild(NewNode("child", "text", &renderTreeComponent{tree: &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: "child"}}}))

	tree := RenderNodeTree(context.Background(), nil, root)
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil render tree")
	}
	if tree.Root.Type != RenderNodeContainer {
		t.Fatalf("expected container root, got %v", tree.Root.Type)
	}
	if len(tree.Root.Children) != 1 || tree.Root.Children[0].Text != "child" {
		t.Fatalf("expected one child text node, got %+v", tree.Root.Children)
	}
}

func TestRenderNodeTree_MapsRenderError(t *testing.T) {
	root := NewNode("root", "module", &renderTreeComponent{err: errors.New("boom")})

	tree := RenderNodeTree(context.Background(), nil, root)
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil render tree")
	}
	if tree.Root.Type != RenderNodeText || tree.Root.Text != "component render error" {
		t.Fatalf("unexpected error node: type=%v text=%q", tree.Root.Type, tree.Root.Text)
	}
}
