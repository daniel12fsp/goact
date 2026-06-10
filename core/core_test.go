package core

import (
	"testing"
	"time"
)

func TestCapabilityZeroValues(t *testing.T) {
	t.Parallel()
	var c Capabilities
	if c.HardwareAccelerated {
		t.Error("expected HardwareAccelerated zero value to be false")
	}
	if c.HighDPI {
		t.Error("expected HighDPI zero value to be false")
	}
	if c.Touch {
		t.Error("expected Touch zero value to be false")
	}
	if c.Pointer {
		t.Error("expected Pointer zero value to be false")
	}
	if c.Keyboard {
		t.Error("expected Keyboard zero value to be false")
	}
	if c.Clipboard {
		t.Error("expected Clipboard zero value to be false")
	}
	if c.Accessibility {
		t.Error("expected Accessibility zero value to be false")
	}
}

func TestFrameBudgetConstant(t *testing.T) {
	t.Parallel()
	if FrameBudget > 17*time.Millisecond {
		t.Errorf("FrameBudget (%v) exceeds 17ms, want ~16.67ms", FrameBudget)
	}
	if FrameBudget < 16*time.Millisecond {
		t.Errorf("FrameBudget (%v) below 16ms, want ~16.67ms", FrameBudget)
	}
}

func TestFrameInfoOverBudget(t *testing.T) {
	t.Parallel()
	f := FrameInfo{Total: FrameBudget + time.Millisecond}
	if !f.OverBudget() {
		t.Error("expected OverBudget() == true when Total > FrameBudget")
	}
	f.Total = FrameBudget - time.Millisecond
	if f.OverBudget() {
		t.Error("expected OverBudget() == false when Total < FrameBudget")
	}
}

func TestMetricsAllFieldsPopulated(t *testing.T) {
	t.Parallel()
	frames := []FrameInfo{
		{Total: 10 * time.Millisecond, CPUDuration: 5 * time.Millisecond, GPUDuration: 3 * time.Millisecond},
		{Total: 20 * time.Millisecond, CPUDuration: 12 * time.Millisecond, GPUDuration: 6 * time.Millisecond},
	}
	m := MetricsFromFrames(frames)
	if len(m.Frames) != 2 {
		t.Fatalf("Frames: want 2, got %d", len(m.Frames))
	}
	if m.Frames[0].CPUDuration != 5*time.Millisecond {
		t.Errorf("Frames[0].CPUDuration: want 5ms, got %v", m.Frames[0].CPUDuration)
	}
}

func TestMetricsAggregateValues(t *testing.T) {
	t.Parallel()
	frames := []FrameInfo{
		{Total: 10 * time.Millisecond},
		{Total: 20 * time.Millisecond},
		{Total: 30 * time.Millisecond},
	}
	m := MetricsFromFrames(frames)
	if m.MinFrameTime != 10*time.Millisecond {
		t.Errorf("MinFrameTime: want 10ms, got %v", m.MinFrameTime)
	}
	if m.MaxFrameTime != 30*time.Millisecond {
		t.Errorf("MaxFrameTime: want 30ms, got %v", m.MaxFrameTime)
	}
	if m.AvgFrameTime != 20*time.Millisecond {
		t.Errorf("AvgFrameTime: want 20ms, got %v", m.AvgFrameTime)
	}
}

func TestCapabilityAllFieldsCompile(t *testing.T) {
	t.Parallel()
	c := Capabilities{
		HardwareAccelerated: true,
		HighDPI:             true,
		Touch:               true,
		Pointer:             true,
		Keyboard:            true,
		Clipboard:           true,
		Accessibility:       true,
	}
	if !c.HardwareAccelerated || !c.HighDPI || !c.Touch || !c.Pointer ||
		!c.Keyboard || !c.Clipboard || !c.Accessibility {
		t.Error("all Capabilities fields should be set to true")
	}
}
