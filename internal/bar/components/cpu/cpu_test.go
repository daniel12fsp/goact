package cpu

import (
	"context"
	"testing"
	"time"

	module_test "my_bar/internal/bar/components/testing"
)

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

func TestCPUModuleStartStopsAndRestartsPolling(t *testing.T) {
	m := New().(*CPUModule)
	host := module_test.NewMockModuleHost()

	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("Start() error: %v", err)
	}

	if err := m.Stop(); err != nil {
		t.Fatalf("Stop() error: %v", err)
	}

	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("second Start() error: %v", err)
	}

	if err := m.Stop(); err != nil {
		t.Fatalf("final Stop() error: %v", err)
	}
}

func TestCPUModuleWithConfigOption(t *testing.T) {
	m := New(WithConfig(componentConfig{UpdateInterval: 5 * time.Second, Icon: "cpuX", ImageSrc: "cpuX.svg", Padding: [4]int{1, 2, 3, 4}})).(*CPUModule)

	if m.updateInterval != 5*time.Second {
		t.Fatalf("expected update interval to be set by option")
	}
	if m.icon != "cpuX" {
		t.Fatalf("expected icon to be set by option")
	}
	if m.iconSrc != "cpuX.svg" {
		t.Fatalf("expected image src to be set by option")
	}
}
