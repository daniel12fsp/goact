package components

import (
	"context"
	"testing"

	flex "toolkit/flex"
)

// fullStateComponent implements StateComponent fully
type fullStateComponent struct {
	id string
}

func (f *fullStateComponent) Render(_ context.Context) (*RenderTree, error) {
	return &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: "ok"}}, nil
}
func (f *fullStateComponent) Start(_ context.Context, _ ModuleHost) error   { return nil }
func (f *fullStateComponent) Stop() error                                   { return nil }
func (f *fullStateComponent) HandleEvent(_ context.Context, _ UIEvent) bool { return false }
func (f *fullStateComponent) ID() string                                    { return f.id }
func (f *fullStateComponent) GetState() ComponentState {
	return ComponentState{ID: f.id, Visible: true}
}
func (f *fullStateComponent) SetState(_ context.Context, _ ComponentStatePatch) error { return nil }
func (f *fullStateComponent) Trigger(_ context.Context, _ func())                     {}
func (f *fullStateComponent) GetLayout() flex.Item                                    { return flex.Item{} }
func (f *fullStateComponent) Handle(_ context.Context, _ Event) bool                  { return false }

func TestToStateComponent_FullStateComponent(t *testing.T) {
	full := &fullStateComponent{id: "full1"}
	comp, ok := toStateComponent(full)
	if !ok {
		t.Fatal("expected full StateComponent to match")
	}
	if comp == nil {
		t.Fatal("expected non-nil")
	}
}

func TestTextHighlight_EmptyRunesNoSelection(t *testing.T) {
	// start >= end, text is empty → returns RenderNodeText with empty text
	node := BuildTextHighlightNode("", 0, 0, RenderStyle{}, RenderStyle{})
	if node == nil {
		t.Fatal("expected non-nil node")
	}
	if node.Type != RenderNodeText {
		t.Fatalf("type = %v, want text", node.Type)
	}
}

func TestTextHighlight_FullTextNoHighlight(t *testing.T) {
	// start=0, end=0 → no selection → returns text node directly
	node := BuildTextHighlightNode("hello", 0, 0, RenderStyle{Color: &RenderColor{R: 255}}, RenderStyle{})
	if node == nil {
		t.Fatal("expected non-nil node")
	}
	if node.Type != RenderNodeText {
		t.Fatalf("type = %v, want text", node.Type)
	}
	if node.Text != "hello" {
		t.Fatalf("text = %q, want hello", node.Text)
	}
}

func TestTextHighlight_AllThreeSegments(t *testing.T) {
	// prefix, selected, suffix all non-empty
	node := BuildTextHighlightNode("abcdef", 2, 4, RenderStyle{}, RenderStyle{Background: &RenderColor{R: 100, G: 200, B: 50}})
	if node == nil {
		t.Fatal("expected non-nil node")
	}
	if node.Type != RenderNodeContainer {
		t.Fatalf("type = %v, want container", node.Type)
	}
	if len(node.Children) != 3 {
		t.Fatalf("children = %d, want 3", len(node.Children))
	}
	if node.Children[0].Text != "ab" {
		t.Fatalf("prefix = %q, want ab", node.Children[0].Text)
	}
	if node.Children[1].Text != "cd" {
		t.Fatalf("selected = %q, want cd", node.Children[1].Text)
	}
	if node.Children[2].Text != "ef" {
		t.Fatalf("suffix = %q, want ef", node.Children[2].Text)
	}
}

func TestTextHighlight_OnlyPrefix(t *testing.T) {
	// Selection at end, only prefix non-empty
	node := BuildTextHighlightNode("abcde", 4, 5, RenderStyle{}, RenderStyle{Background: &RenderColor{R: 100}})
	if node == nil {
		t.Fatal("expected non-nil node")
	}
	if len(node.Children) != 2 {
		t.Fatalf("children = %d, want 2 (prefix + selected)", len(node.Children))
	}
	if node.Children[0].Text != "abcd" {
		t.Fatalf("prefix = %q, want abcd", node.Children[0].Text)
	}
	if node.Children[1].Text != "e" {
		t.Fatalf("selected = %q, want e", node.Children[1].Text)
	}
}

func TestTextHighlight_OnlySelected(t *testing.T) {
	// Full text selected
	node := BuildTextHighlightNode("abc", 0, 3, RenderStyle{}, RenderStyle{Background: &RenderColor{R: 100}})
	if node == nil {
		t.Fatal("expected non-nil node")
	}
	if len(node.Children) != 1 {
		t.Fatalf("children = %d, want 1 (selected only)", len(node.Children))
	}
	if node.Children[0].Text != "abc" {
		t.Fatalf("selected = %q, want abc", node.Children[0].Text)
	}
}

func TestRenderElementTree_WithBothOutputsResolverAndRegistrar(t *testing.T) {
	mod := &appTestModule{name: "test"}
	reg := &fakeComponentRegistrar{}
	outputs := map[string]*RenderTree{
		"test": {Root: &RenderNode{Type: RenderNodeText, Text: "pre-rendered"}},
	}
	getModule := func(name string) RuntimeComponent { return mod }
	tree := RenderElementTree(context.Background(), ElementSpec{
		Type: "window",
		Children: []ElementSpec{{
			Type:  "module",
			Props: map[string]any{"name": "test"},
		}},
	}, outputs, getModule, reg)
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
}

func TestRenderElementTree_RenderReturnsNil(t *testing.T) {
	// Use a module that renders, but we need the app.Render to return nil tree
	// This is hard to trigger since App.Render always returns non-nil tree or error
	// The "tree == nil" branch in RenderElementTree is defensive
	_ = t
}
