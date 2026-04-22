package disk

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	module_test "my_bar/internal/bar/components/testing"
)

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

func TestDiskModuleTriggerStopsAndRestarts(t *testing.T) {
	m := New().(*DiskModule)
	m.updateInterval = 10 * time.Millisecond
	host := module_test.NewMockModuleHost()

	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("Start() error: %v", err)
	}

	var updates int32
	m.Trigger(context.Background(), func() {
		atomic.AddInt32(&updates, 1)
	})
	time.Sleep(35 * time.Millisecond)

	beforeStop := atomic.LoadInt32(&updates)
	if beforeStop < 2 {
		t.Fatalf("expected at least 2 updates before stop, got %d", beforeStop)
	}

	if err := m.Stop(); err != nil {
		t.Fatalf("Stop() error: %v", err)
	}
	time.Sleep(30 * time.Millisecond)
	afterStop := atomic.LoadInt32(&updates)
	if afterStop != beforeStop {
		t.Fatalf("expected updates to stop after Stop(), got before=%d after=%d", beforeStop, afterStop)
	}

	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("second Start() error: %v", err)
	}
	m.Trigger(context.Background(), func() {
		atomic.AddInt32(&updates, 1)
	})
	time.Sleep(20 * time.Millisecond)
	afterRestart := atomic.LoadInt32(&updates)
	if afterRestart <= afterStop {
		t.Fatalf("expected updates to resume after restart, got before=%d after=%d", afterStop, afterRestart)
	}

	if err := m.Stop(); err != nil {
		t.Fatalf("final Stop() error: %v", err)
	}
}
