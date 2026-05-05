package searchtower

import (
	"context"
	"testing"

	"ui_toolkit_root/apps/search_tower/tabs"
	uicomponent "toolkit/ui/components"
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
		if err := rt.Stop(); err != nil {
			t.Logf("stop error: %v", err)
		}
	}()

	tree, err := rt.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil render tree")
	}
}

func TestRuntime_WindowGeometry(t *testing.T) {
	rt := NewRuntime(DefaultConfig(), nil, map[string]tabs.TabSource{
		"drun": &fakeSource{items: []tabs.TabItem{{ID: "firefox", Label: "Firefox", Exec: "firefox"}}},
	})
	if err := rt.Start(context.Background()); err != nil {
		t.Fatalf("start error: %v", err)
	}
	defer func() {
		if err := rt.Stop(); err != nil {
			t.Logf("stop error: %v", err)
		}
	}()

	tree, err := rt.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	w, h, center := rt.RuntimeWindowGeometry(tree)
	if w != 100 || h != 800 || !center {
		t.Fatalf("geometry = (%d,%d,%v), want (100,800,true)", w, h, center)
	}

	emptyTree := &uicomponent.RenderTree{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeContainer, Children: []*uicomponent.RenderNode{{Type: uicomponent.RenderNodeText}, {Type: uicomponent.RenderNodeText}}}}
	w, h, center = rt.RuntimeWindowGeometry(emptyTree)
	if w != 100 || h != 800 || !center {
		t.Fatalf("empty geometry = (%d,%d,%v), want (100,800,true)", w, h, center)
	}
}
