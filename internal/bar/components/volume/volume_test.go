package volume

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	module_test "my_bar/internal/bar/components/testing"
)

func TestVolumeModuleOutput(t *testing.T) {
	m := New()
	ctx := context.Background()

	tree, err := m.Render(ctx)
	if err != nil {
		t.Fatalf("Output() error: %v", err)
	}

	if tree.Root == nil {
		t.Fatal("Output() returned nil root")
	}

	if len(tree.Root.Children) < 2 {
		t.Fatal("Output() missing children nodes")
	}
}

func TestVolumeModuleStartStop(t *testing.T) {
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

func TestGetVolumeIcon(t *testing.T) {
	tests := []struct {
		name   string
		volume int
		muted  bool
	}{
		{"muted", 50, true},
		{"zero", 0, false},
		{"low", 20, false},
		{"medium", 50, false},
		{"high", 80, false},
	}

	m := New().(*VolumeModule)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			icon := m.getVolumeIcon(tt.volume, tt.muted)
			_ = icon
		})
	}
}

func TestVolumeModuleTriggerStopsAndRestarts(t *testing.T) {
	m := New().(*VolumeModule)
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
	if afterStop > beforeStop+1 {
		t.Fatalf("expected at most one in-flight update after Stop(), got before=%d after=%d", beforeStop, afterStop)
	}
	time.Sleep(30 * time.Millisecond)
	afterSettled := atomic.LoadInt32(&updates)
	if afterSettled != afterStop {
		t.Fatalf("expected updates to settle after Stop(), got %d then %d", afterStop, afterSettled)
	}

	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("second Start() error: %v", err)
	}
	m.Trigger(context.Background(), func() {
		atomic.AddInt32(&updates, 1)
	})
	time.Sleep(20 * time.Millisecond)
	afterRestart := atomic.LoadInt32(&updates)
	if afterRestart <= afterSettled {
		t.Fatalf("expected updates to resume after restart, got before=%d after=%d", afterSettled, afterRestart)
	}

	if err := m.Stop(); err != nil {
		t.Fatalf("final Stop() error: %v", err)
	}
}
