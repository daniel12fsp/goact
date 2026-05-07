package components

import (
	"context"
	"testing"
)

type styleTestModule struct {
	tree *RenderTree
}

func (m *styleTestModule) Render(context.Context) (*RenderTree, error) { return m.tree, nil }
func (m *styleTestModule) Start(context.Context, ModuleHost) error     { return nil }
func (m *styleTestModule) Stop() error                                 { return nil }
func (m *styleTestModule) HandleEvent(context.Context, UIEvent) bool   { return false }

// assertColorPtr checks that a *RenderColor matches expected RGBA values.
func assertColorPtr(t *testing.T, label string, c *RenderColor, r, g, b, a uint8) {
	t.Helper()
	if c == nil {
		t.Fatalf("expected %s color", label)
		return
	}
	if c.R != r || c.G != g || c.B != b || c.A != a {
		t.Fatalf("unexpected %s color %+v", label, *c)
	}
}

func TestModuleRootStyleOverridesAppliedFromProps(t *testing.T) {
	mod := &styleTestModule{tree: &RenderTree{Root: &RenderNode{
		Type: RenderNodeContainer,
		Style: RenderStyle{
			Padding:      [4]int{1, 1, 1, 1},
			BorderRadius: 2,
		},
	}}}

	props := map[string]any{
		"name": "datetime",
		"style": map[string]any{
			"padding":      [4]int{0, 5, 0, 5},
			"margin":       3,
			"borderRadius": 0,
			"background":   "#112233",
		},
	}

	c := NewModuleComponent(props, nil, nil, mod, "")
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected rendered tree")
	}

	if tree.Root.Style.Padding != [4]int{0, 5, 0, 5} {
		t.Fatalf("expected padding [0 5 0 5], got %v", tree.Root.Style.Padding)
	}
	if tree.Root.Style.Margin != [4]int{3, 3, 3, 3} {
		t.Fatalf("expected margin [3 3 3 3], got %v", tree.Root.Style.Margin)
	}
	if tree.Root.Style.BorderRadius != 0 {
		t.Fatalf("expected borderRadius 0, got %d", tree.Root.Style.BorderRadius)
	}
	assertColorPtr(t, "background", tree.Root.Style.Background, 0x11, 0x22, 0x33, 0xff)
}

func TestModuleStyleOverridesRootOnly(t *testing.T) {
	mod := &styleTestModule{tree: &RenderTree{Root: &RenderNode{
		Type:  RenderNodeContainer,
		Style: RenderStyle{BorderRadius: 2},
		Children: []*RenderNode{{
			Type:  RenderNodeContainer,
			Style: RenderStyle{BorderRadius: 7},
		}},
	}}}

	props := map[string]any{
		"name": "datetime",
		"style": map[string]any{
			"borderRadius": 0,
		},
	}

	c := NewModuleComponent(props, nil, nil, mod, "")
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}

	if tree.Root.Style.BorderRadius != 0 {
		t.Fatalf("expected root border radius override, got %d", tree.Root.Style.BorderRadius)
	}
	if len(tree.Root.Children) != 1 {
		t.Fatalf("expected one child, got %d", len(tree.Root.Children))
	}
	if tree.Root.Children[0].Style.BorderRadius != 7 {
		t.Fatalf("expected child border radius unchanged, got %d", tree.Root.Children[0].Style.BorderRadius)
	}
}

func TestModuleRootStyleSupportsCSSLikeValues(t *testing.T) {
	mod := &styleTestModule{tree: &RenderTree{Root: &RenderNode{Type: RenderNodeContainer}}}

	props := map[string]any{
		"name": "datetime",
		"style": map[string]any{
			"padding":       "0 5px 0 5px",
			"margin-left":   "8px",
			"border-radius": "0",
			"border-width":  "1px",
		},
	}

	c := NewModuleComponent(props, nil, nil, mod, "")
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}

	if tree.Root.Style.Padding != [4]int{0, 5, 0, 5} {
		t.Fatalf("expected padding [0 5 0 5], got %v", tree.Root.Style.Padding)
	}
	if tree.Root.Style.Margin[3] != 8 {
		t.Fatalf("expected margin-left 8, got %d", tree.Root.Style.Margin[3])
	}
	if tree.Root.Style.BorderRadius != 0 {
		t.Fatalf("expected border radius 0, got %d", tree.Root.Style.BorderRadius)
	}
	if tree.Root.Style.BorderWidth != 1 {
		t.Fatalf("expected border width 1, got %d", tree.Root.Style.BorderWidth)
	}
}
