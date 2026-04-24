package searchtower

import (
	"context"
	"testing"

	"my_bar_root/apps/search_tower/tabs"
	uicomponent "ui_toolkit/ui/components"
)

func TestRuntime_RenderAndRoot(t *testing.T) {
	rt := NewRuntime(DefaultConfig(), nil, nil)
	if rt == nil {
		t.Fatal("expected runtime")
	}
	if rt.Controller() == nil {
		t.Fatal("expected runtime controller")
	}

	root := rt.RuntimeRoot()
	if root.Type != "window" {
		t.Fatalf("root type = %q, want window", root.Type)
	}

	if err := rt.Start(context.Background()); err != nil {
		t.Fatalf("start error: %v", err)
	}
	defer func() {
		_ = rt.Stop()
	}()

	tree, err := rt.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil render tree")
	}
}

func TestRuntime_WindowGeometryFromDropdownContent(t *testing.T) {
	rt := NewRuntime(DefaultConfig(), nil, map[string]tabs.TabSource{
		"drun": &fakeSource{items: []tabs.TabItem{{ID: "firefox", Label: "Firefox", Exec: "firefox"}}},
	})
	if err := rt.Start(context.Background()); err != nil {
		t.Fatalf("start error: %v", err)
	}
	defer func() { _ = rt.Stop() }()

	tree, err := rt.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	w, h, center := rt.RuntimeWindowGeometry(tree)
	if w != 100 || h != 600 || !center {
		t.Fatalf("geometry = (%d,%d,%v), want (100,600,true)", w, h, center)
	}

	emptyTree := &uicomponent.RenderTree{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeContainer, Children: []*uicomponent.RenderNode{{Type: uicomponent.RenderNodeText}, {Type: uicomponent.RenderNodeText}}}}
	w, h, center = rt.RuntimeWindowGeometry(emptyTree)
	if w != 100 || h != 300 || !center {
		t.Fatalf("empty geometry = (%d,%d,%v), want (100,300,true)", w, h, center)
	}

	delete(rt.root.Props, "expandedHeight")
	w, h, center = rt.RuntimeWindowGeometry(tree)
	if w != 100 || h != 300 || !center {
		t.Fatalf("without expandedHeight geometry = (%d,%d,%v), want (100,300,true)", w, h, center)
	}
}
