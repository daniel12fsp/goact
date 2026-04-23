package searchtower

import (
	"context"
	"testing"
)

func TestRuntime_RenderAndRoot(t *testing.T) {
	rt := NewRuntime(DefaultConfig(), nil, nil)
	if rt == nil {
		t.Fatal("expected runtime")
	}

	root := rt.RuntimeRoot()
	if root.Type != "window" {
		t.Fatalf("root type = %q, want window", root.Type)
	}

	if err := rt.Start(context.Background()); err != nil {
		t.Fatalf("start error: %v", err)
	}
	defer rt.Stop()

	tree, err := rt.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil render tree")
	}
}
