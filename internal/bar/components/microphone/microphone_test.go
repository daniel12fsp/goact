package microphone

import (
	"context"
	"testing"

	module_test "my_bar/internal/bar/components/testing"
)

func TestMicrophoneModuleOutput(t *testing.T) {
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

func TestMicrophoneModuleStartStop(t *testing.T) {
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

func TestGetMicIcon(t *testing.T) {
	tests := []struct {
		name   string
		volume int
		muted  bool
	}{
		{"muted", 50, true},
		{"active low", 30, false},
		{"active high", 80, false},
	}

	m := New().(*MicrophoneModule)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			icon := m.getMicIcon(tt.volume, tt.muted)
			_ = icon
		})
	}
}

func TestMicrophoneModuleStartStopsAndRestartsPolling(t *testing.T) {
	m := New().(*MicrophoneModule)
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
