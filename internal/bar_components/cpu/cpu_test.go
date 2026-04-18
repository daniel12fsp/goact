package cpu

import (
	"context"
	"testing"

	module_test "my_bar/internal/bar_components/testing"
)

func TestCPUModuleName(t *testing.T) {
	m := New()
	if m.Name() != "cpu" {
		t.Errorf("expected name 'cpu', got %s", m.Name())
	}
}

func TestCPUModuleCapabilities(t *testing.T) {
	m := New()
	caps := m.Capabilities()
	if len(caps) != 0 {
		t.Errorf("expected no capabilities, got %v", caps)
	}
}

func TestCPUModuleOutput(t *testing.T) {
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
}

func TestCPUModuleStartStop(t *testing.T) {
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
