package battery

import (
	"context"
	"testing"

	"my_bar/internal/bar_components"

	module_test "my_bar/internal/bar_components/testing"
)

func TestBatteryModuleName(t *testing.T) {
	m := New()
	if m.Name() != "battery" {
		t.Errorf("expected name 'battery', got %s", m.Name())
	}
}

func TestBatteryModuleCapabilities(t *testing.T) {
	m := New()
	caps := m.Capabilities()
	if len(caps) != 0 {
		t.Errorf("expected no capabilities, got %v", caps)
	}
}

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
		{"full blue", 100, "Full", 100, 149, 237},
		{"charging green", 50, "Charging", 100, 200, 100},
		{"low red", 10, "Discharging", 255, 100, 100},
		{"normal green", 60, "Discharging", 100, 200, 100},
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
