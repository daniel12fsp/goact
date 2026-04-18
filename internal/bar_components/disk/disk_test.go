package disk

import (
	"context"
	"testing"

	module_test "my_bar/internal/bar_components/testing"
)

func TestDiskModuleName(t *testing.T) {
	m := New()
	if m.Name() != "disk" {
		t.Errorf("expected name 'disk', got %s", m.Name())
	}
}

func TestDiskModuleCapabilities(t *testing.T) {
	m := New()
	caps := m.Capabilities()
	if len(caps) != 0 {
		t.Errorf("expected no capabilities, got %v", caps)
	}
}

func TestDiskModuleOutput(t *testing.T) {
	m := New()
	ctx := context.Background()

	tree, err := m.Render(ctx)
	if err != nil {
		t.Fatalf("Output() error: %v", err)
	}

	if tree.Root == nil {
		t.Fatal("Output() returned nil root")
	}

	if tree.Root.Type != 0 {
		t.Errorf("expected container node type, got %v", tree.Root.Type)
	}

	if len(tree.Root.Children) < 2 {
		t.Fatal("Output() missing children nodes")
	}

	if tree.Root.Children[0].Type != 2 {
		t.Errorf("expected icon node, got %v", tree.Root.Children[0].Type)
	}

	if tree.Root.Children[1].Type != 1 {
		t.Errorf("expected text node, got %v", tree.Root.Children[1].Type)
	}
}

func TestDiskModuleStartStop(t *testing.T) {
	m := New()
	ctx := context.Background()
	host := module_test.NewMockModuleHost()

	err := m.Start(ctx, host)
	if err != nil {
		t.Fatalf("Start() error: %v", err)
	}

	err = m.Stop()
	if err != nil {
		t.Fatalf("Stop() error: %v", err)
	}
}
