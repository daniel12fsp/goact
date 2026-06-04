package app_test

import (
	"testing"

	barapp "toolkit/apps/bar/app"
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

func TestCPUSegment_New(t *testing.T) {
	t.Parallel()
	usage := signal.New("cpu.usage", 0.0)
	errSig := signal.New("cpu.err", false)

	seg := barapp.NewCPUSegment(usage, errSig)
	if seg == nil {
		t.Fatal("NewCPUSegment returned nil")
	}
}

func TestCPUSegment_Usage(t *testing.T) {
	t.Parallel()
	usage := signal.New("cpu.usage", 75.0)
	errSig := signal.New("cpu.err", false)

	seg := barapp.NewCPUSegment(usage, errSig)
	if u := seg.Usage(); u != 75.0 {
		t.Errorf("Usage = %f, want 75.0", u)
	}
}

func TestCPUSegment_HasErr(t *testing.T) {
	t.Parallel()
	usage := signal.New("cpu.usage", 0.0)
	errSig := signal.New("cpu.err", true)

	seg := barapp.NewCPUSegment(usage, errSig)
	if !seg.HasErr() {
		t.Error("HasErr should be true")
	}

	errSig.Set(false)
	if seg.HasErr() {
		t.Error("HasErr should be false after set")
	}
}

func TestCPUSegment_Render_Normal(t *testing.T) {
	t.Parallel()
	usage := signal.New("cpu.usage", 42.0)
	errSig := signal.New("cpu.err", false)

	seg := barapp.NewCPUSegment(usage, errSig)
	node := seg.Render()

	if node.Kind != ui.KindView {
		t.Errorf("expected KindView, got %v", node.Kind)
	}
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}

	// First child: icon image
	iconNode := node.Children[0].(*ui.Node)
	if iconNode.Kind != ui.KindImage {
		t.Errorf("expected KindImage for icon, got %v", iconNode.Kind)
	}

	// Second child: text "42%"
	textNode := node.Children[1].(*ui.Node)
	if textNode.Kind != ui.KindText {
		t.Errorf("expected KindText, got %v", textNode.Kind)
	}
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "42%" {
			t.Errorf("Text content = %q, want %q", tp.Content, "42%")
		}
	}
}

func TestCPUSegment_Render_Error(t *testing.T) {
	t.Parallel()
	usage := signal.New("cpu.usage", 0.0)
	errSig := signal.New("cpu.err", true)

	seg := barapp.NewCPUSegment(usage, errSig)
	node := seg.Render()

	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}

	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "ERR" {
			t.Errorf("Text content = %q, want %q", tp.Content, "ERR")
		}
	}
}

// ── VolumeSegment ──

func TestVolumeSegment_New(t *testing.T) {
	t.Parallel()
	level := signal.New("vol.level", 50.0)
	muted := signal.New("vol.muted", false)
	errSig := signal.New("vol.err", false)

	seg := barapp.NewVolumeSegment(level, muted, errSig)
	if seg == nil {
		t.Fatal("NewVolumeSegment returned nil")
	}
}

func TestVolumeSegment_Level(t *testing.T) {
	t.Parallel()
	level := signal.New("vol.level", 75.0)
	seg := barapp.NewVolumeSegment(level, signal.New("vol.muted", false), signal.New("vol.err", false))
	if l := seg.Level(); l != 75.0 {
		t.Errorf("Level = %f, want 75.0", l)
	}
}

func TestVolumeSegment_Muted(t *testing.T) {
	t.Parallel()
	muted := signal.New("vol.muted", true)
	seg := barapp.NewVolumeSegment(signal.New("vol.level", 50.0), muted, signal.New("vol.err", false))
	if !seg.Muted() {
		t.Error("Muted should be true")
	}
}

func TestVolumeSegment_HasErr(t *testing.T) {
	t.Parallel()
	errSig := signal.New("vol.err", true)
	seg := barapp.NewVolumeSegment(signal.New("vol.level", 0.0), signal.New("vol.muted", false), errSig)
	if !seg.HasErr() {
		t.Error("HasErr should be true")
	}
}

func TestVolumeSegment_Render_Muted(t *testing.T) {
	t.Parallel()
	level := signal.New("vol.level", 50.0)
	muted := signal.New("vol.muted", true)
	errSig := signal.New("vol.err", false)

	seg := barapp.NewVolumeSegment(level, muted, errSig)
	node := seg.Render()

	if node.Kind != ui.KindView {
		t.Errorf("expected KindView, got %v", node.Kind)
	}
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}

	iconNode := node.Children[0].(*ui.Node)
	if iconNode.Kind != ui.KindImage {
		t.Errorf("expected KindImage for icon, got %v", iconNode.Kind)
	}

	textNode := node.Children[1].(*ui.Node)
	if textNode.Kind != ui.KindText {
		t.Errorf("expected KindText, got %v", textNode.Kind)
	}
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "50%" {
			t.Errorf("Text content = %q, want %q", tp.Content, "50%")
		}
	}
}

func TestVolumeSegment_Render_Error(t *testing.T) {
	t.Parallel()
	level := signal.New("vol.level", 0.0)
	muted := signal.New("vol.muted", false)
	errSig := signal.New("vol.err", true)

	seg := barapp.NewVolumeSegment(level, muted, errSig)
	node := seg.Render()

	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "ERR" {
			t.Errorf("Text content = %q, want %q", tp.Content, "ERR")
		}
	}
}

// ── DatetimeSegment ──

func TestDatetimeSegment_New(t *testing.T) {
	t.Parallel()
	timeSig := signal.New("clock.time", "12:00PM")
	seg := barapp.NewDatetimeSegment(timeSig)
	if seg == nil {
		t.Fatal("NewDatetimeSegment returned nil")
	}
}

func TestDatetimeSegment_TimeStr(t *testing.T) {
	t.Parallel()
	expected := "3:45PM"
	timeSig := signal.New("clock.time", expected)
	seg := barapp.NewDatetimeSegment(timeSig)
	if got := seg.TimeStr(); got != expected {
		t.Errorf("TimeStr = %q, want %q", got, expected)
	}
}

func TestDatetimeSegment_Render(t *testing.T) {
	t.Parallel()
	timeSig := signal.New("clock.time", "4:20PM")
	seg := barapp.NewDatetimeSegment(timeSig)
	node := seg.Render()

	if node.Kind != ui.KindView {
		t.Errorf("expected KindView, got %v", node.Kind)
	}
	if len(node.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(node.Children))
	}

	textNode := node.Children[0].(*ui.Node)
	if textNode.Kind != ui.KindText {
		t.Errorf("expected KindText, got %v", textNode.Kind)
	}
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "4:20PM" {
			t.Errorf("Text content = %q, want %q", tp.Content, "4:20PM")
		}
	}
}

// ── Bar ──

func TestBar_New(t *testing.T) {
	t.Parallel()
	cpu := &fakeCPUService{usage: 50}
	vol := &fakeVolumeService{level: 75, muted: false}
	clk := &fakeClockService{time: "12:00PM"}

	bar := barapp.NewBar(cpu, vol, clk)
	if bar == nil {
		t.Fatal("NewBar returned nil")
	}
}

func TestBar_DefaultSize(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(&fakeCPUService{}, &fakeVolumeService{}, &fakeClockService{})
	w, h := bar.DefaultSize()
	if w != "100%" || h != "32px" {
		t.Errorf("DefaultSize = (%q, %q), want (%q, %q)", w, h, "100%", "32px")
	}
}

func TestBar_SegmentAccessors(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(&fakeCPUService{}, &fakeVolumeService{}, &fakeClockService{})

	if seg := bar.CPUSegment(); seg == nil {
		t.Error("CPUSegment returned nil")
	}
	if seg := bar.VolumeSegment(); seg == nil {
		t.Error("VolumeSegment returned nil")
	}
	if seg := bar.DatetimeSegment(); seg == nil {
		t.Error("DatetimeSegment returned nil")
	}
}

func TestBar_SignalAccessors(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(&fakeCPUService{}, &fakeVolumeService{}, &fakeClockService{})

	if sig := bar.CPUSignal(); sig == nil {
		t.Error("CPUSignal returned nil")
	}
	if sig := bar.CPUErrSignal(); sig == nil {
		t.Error("CPUErrSignal returned nil")
	}
	if sig := bar.VolLevelSignal(); sig == nil {
		t.Error("VolLevelSignal returned nil")
	}
	if sig := bar.VolMutedSignal(); sig == nil {
		t.Error("VolMutedSignal returned nil")
	}
	if sig := bar.VolErrSignal(); sig == nil {
		t.Error("VolErrSignal returned nil")
	}
	if sig := bar.ClockTimeSignal(); sig == nil {
		t.Error("ClockTimeSignal returned nil")
	}
}

func TestBar_NodeIdentity(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(&fakeCPUService{}, &fakeVolumeService{}, &fakeClockService{})
	if id := bar.NodeIdentity(); id != "bar" {
		t.Errorf("NodeIdentity = %q, want %q", id, "bar")
	}
}

func TestBar_StartStop(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(&fakeCPUService{}, &fakeVolumeService{}, &fakeClockService{})
	if err := bar.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := bar.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Second close should be safe.
	if err := bar.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}

func TestBar_Render(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(&fakeCPUService{usage: 42}, &fakeVolumeService{level: 50, muted: false}, &fakeClockService{time: "3:00PM"})

	vp := flex.Rect{Width: 800, Height: 32}
	tree := bar.Render(vp)
	if tree == nil {
		t.Fatal("Render returned nil")
	}
	// Should have a root with children.
	if len(tree.Root.Children) == 0 {
		t.Error("Render tree root has no children")
	}
}

// ── Fake service implementations ──

type fakeCPUService struct{ usage float64 }

func (f *fakeCPUService) CPU() (float64, error) { return f.usage, nil }

type fakeVolumeService struct {
	level float64
	muted bool
}

func (f *fakeVolumeService) Volume() (float64, bool, error) { return f.level, f.muted, nil }

type fakeClockService struct{ time string }

func (f *fakeClockService) Now() string { return f.time }
