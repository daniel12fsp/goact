package core

import (
	"testing"
	"time"
)

// mockTarget is a bare-minimum Target for tests.
type mockTarget struct{}

func (mockTarget) HandleEvent(Event)    {}
func (mockTarget) NodeIdentity() string { return "" }

func TestEventDefaultPrevented(t *testing.T) {
	t.Parallel()
	e := &Event{Type: EventClick, Target: mockTarget{}}
	if e.DefaultPrevented() {
		t.Error("expected DefaultPrevented() == false on zero event")
	}
	e.PreventDefault()
	if !e.DefaultPrevented() {
		t.Error("expected DefaultPrevented() == true after PreventDefault()")
	}
}

func TestEventPropagationStopped(t *testing.T) {
	t.Parallel()
	e := &Event{Type: EventClick, Target: mockTarget{}}
	if e.PropagationStopped() {
		t.Error("expected PropagationStopped() == false on zero event")
	}
	e.StopPropagation()
	if !e.PropagationStopped() {
		t.Error("expected PropagationStopped() == true after StopPropagation()")
	}
}

func TestEventFlagsIndependent(t *testing.T) {
	t.Parallel()
	e := &Event{Type: EventClick, Target: mockTarget{}}
	e.PreventDefault()
	if e.PropagationStopped() {
		t.Error("PreventDefault should not set PropagationStopped")
	}
	e.StopPropagation()
	if !e.DefaultPrevented() || !e.PropagationStopped() {
		t.Error("both flags should be set after both calls")
	}
}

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

// ──────────────────────────────────────────────
// Diagnostics / Metrics boundary tests
// ──────────────────────────────────────────────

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

// TestCapabilityAllFieldsCompile ensures all Capabilities fields are
// accessible from test code (no removed or renamed fields).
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

// TestRasterTargetContract verifies that the RasterTarget interface is
// usable without any platform-specific imports (pure contract test).
func TestRasterTargetContract(t *testing.T) {
	t.Parallel()
	// Only verify the interface compiles in tests.
	var _ RasterTarget = &rasterTargetMock{}
}

// rasterTargetMock implements RasterTarget for contract testing.
type rasterTargetMock struct{}

func (r rasterTargetMock) Image() (width, height int, pixels []byte) {
	return 4, 4, make([]byte, 64)
}

func TestRasterTargetMockBasic(t *testing.T) {
	t.Parallel()
	var rt RasterTarget = rasterTargetMock{}
	w, h, pixels := rt.Image()
	if w != 4 || h != 4 {
		t.Errorf("Image() size = (%d,%d), want (4,4)", w, h)
	}
	if len(pixels) != 64 {
		t.Errorf("pixel buffer len = %d, want 64", len(pixels))
	}
}

// TestPixelImageProviderContract verifies the PixelImageProvider interface
// is usable in pure Go tests without platform dependencies.
func TestPixelImageProviderContract(t *testing.T) {
	t.Parallel()
	// compile-time check
	var _ PixelImageProvider = &pixelProviderMock{}
}

type pixelProviderMock struct{}

func (p pixelProviderMock) Size() (int, int) { return 1, 1 }
func (p pixelProviderMock) Pixels() []byte   { return []byte{255, 0, 0, 255} }

func TestPixelProviderMockValues(t *testing.T) {
	t.Parallel()
	p := pixelProviderMock{}
	w, h := p.Size()
	if w != 1 || h != 1 {
		t.Errorf("Size() = (%d,%d), want (1,1)", w, h)
	}
	pixels := p.Pixels()
	if len(pixels) != 4 || pixels[0] != 255 || pixels[3] != 255 {
		t.Errorf("Pixels() = %v, want [255 0 0 255]", pixels)
	}
}
