package volume

import (
	"context"
	"testing"

	module_test "my_bar/internal/bar_components/testing"
)

func TestVolumeModuleName(t *testing.T) {
	m := New()
	if m.Name() != "volume" {
		t.Errorf("expected name 'volume', got %s", m.Name())
	}
}

func TestVolumeModuleCapabilities(t *testing.T) {
	m := New()
	caps := m.Capabilities()
	if len(caps) == 0 {
		t.Fatal("expected capabilities")
	}
	found := false
	for _, cap := range caps {
		if cap == "exec" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected exec capability")
	}
}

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
