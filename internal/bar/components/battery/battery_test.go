package battery

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	module "my_bar/internal/bar/components"

	module_test "my_bar/internal/bar/components/testing"
)

func TestBatteryModuleOutput(t *testing.T) {
	m := New()
	ctx := context.Background()

	tree, err := m.Render(ctx)
	if err != nil {
		t.Fatalf("Output() error: %v", err)
	}

	if tree.Root == nil {
		t.Fatal("Output() returned nil root")
	}
}

func TestBatteryModuleStartStop(t *testing.T) {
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

func TestGetBatteryIcon(t *testing.T) {
	tests := []struct {
		name     string
		capacity int
		status   string
	}{
		{"full", 100, "Full"},
		{"charging high", 80, "Charging"},
		{"discharging medium", 50, "Discharging"},
		{"low battery", 10, "Discharging"},
	}

	m := New().(*BatteryModule)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			icon := m.getBatteryIcon(tt.capacity, tt.status)
			_ = icon
		})
	}
}

func TestGetBatteryColor(t *testing.T) {
	tests := []struct {
		name     string
		capacity int
		status   string
		wantR    uint8
		wantG    uint8
		wantB    uint8
	}{
		{"full white", 100, "Full", 255, 255, 255},
		{"charging green", 50, "Charging", 120, 210, 120},
		{"low red", 10, "Discharging", 255, 100, 100},
		{"warning amber", 20, "Discharging", 255, 190, 110},
		{"normal white", 60, "Discharging", 255, 255, 255},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			color := getBatteryColor(tt.capacity, tt.status)
			if color.R != tt.wantR || color.G != tt.wantG || color.B != tt.wantB {
				t.Errorf("getBatteryColor() = R:%d G:%d B:%d, want R:%d G:%d B:%d",
					color.R, color.G, color.B, tt.wantR, tt.wantG, tt.wantB)
			}
		})
	}
}

func TestBatteryColorStructure(t *testing.T) {
	color := &module.Color{R: 100, G: 200, B: 100, A: 255}
	if color.R != 100 || color.G != 200 || color.B != 100 || color.A != 255 {
		t.Errorf("color structure incorrect: %v", color)
	}
}

func TestBatteryModuleTriggerStopsAndRestarts(t *testing.T) {
	m := New().(*BatteryModule)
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
