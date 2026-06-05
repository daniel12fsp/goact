package app_test

import (
	"testing"

	barapp "toolkit/apps/bar/app"
	"toolkit/flex"
	"toolkit/ui"
)

// fakePixelProvider implements toolkit/image.PixelProvider for tests.
type fakePixelProvider struct {
	pixels []byte
	w, h   int
}

func (p *fakePixelProvider) Load(src string) ([]byte, int, int, error) {
	return p.pixels, p.w, p.h, nil
}

func testImgProvider() *fakePixelProvider {
	return &fakePixelProvider{
		w: 2, h: 2,
		pixels: []byte{255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255, 255, 255, 255, 255},
	}
}

func TestCPUSegment_New(t *testing.T) {
	t.Parallel()
	seg := barapp.NewCPUSegment(&fakeCPUService{}, testImgProvider(), barapp.DefaultCPUPollInterval)
	if seg == nil {
		t.Fatal("NewCPUSegment returned nil")
	}
}

func TestCPUSegment_Usage(t *testing.T) {
	t.Parallel()
	seg := barapp.NewCPUSegment(&fakeCPUService{}, testImgProvider(), barapp.DefaultCPUPollInterval)
	seg.Signals().Usage.Set(75.0)
	if u := seg.Usage(); u != 75.0 {
		t.Errorf("Usage = %f, want 75.0", u)
	}
}

func TestCPUSegment_HasErr(t *testing.T) {
	t.Parallel()
	seg := barapp.NewCPUSegment(&fakeCPUService{}, testImgProvider(), barapp.DefaultCPUPollInterval)
	seg.Signals().Err.Set(true)
	if !seg.HasErr() {
		t.Error("HasErr should be true")
	}
	seg.Signals().Err.Set(false)
	if seg.HasErr() {
		t.Error("HasErr should be false after set")
	}
}

func TestCPUSegment_Render_Normal(t *testing.T) {
	t.Parallel()
	seg := barapp.NewCPUSegment(&fakeCPUService{}, testImgProvider(), barapp.DefaultCPUPollInterval)
	seg.Signals().Usage.Set(42.0)
	seg.Signals().Err.Set(false)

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
		if tp.Content != "42%" {
			t.Errorf("Text content = %q, want %q", tp.Content, "42%")
		}
	}
}

func TestCPUSegment_Render_Error(t *testing.T) {
	t.Parallel()
	seg := barapp.NewCPUSegment(&fakeCPUService{}, testImgProvider(), barapp.DefaultCPUPollInterval)
	seg.Signals().Err.Set(true)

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
	seg := barapp.NewVolumeSegment(&fakeVolumeService{}, testImgProvider(), barapp.DefaultVolumePollInterval)
	if seg == nil {
		t.Fatal("NewVolumeSegment returned nil")
	}
}

func TestVolumeSegment_Level(t *testing.T) {
	t.Parallel()
	seg := barapp.NewVolumeSegment(&fakeVolumeService{}, testImgProvider(), barapp.DefaultVolumePollInterval)
	seg.Signals().Level.Set(75.0)
	if l := seg.Level(); l != 75.0 {
		t.Errorf("Level = %f, want 75.0", l)
	}
}

func TestVolumeSegment_Muted(t *testing.T) {
	t.Parallel()
	seg := barapp.NewVolumeSegment(&fakeVolumeService{level: 50}, testImgProvider(), barapp.DefaultVolumePollInterval)
	seg.Signals().Muted.Set(true)
	if !seg.Muted() {
		t.Error("Muted should be true")
	}
}

func TestVolumeSegment_HasErr(t *testing.T) {
	t.Parallel()
	seg := barapp.NewVolumeSegment(&fakeVolumeService{}, testImgProvider(), barapp.DefaultVolumePollInterval)
	seg.Signals().Err.Set(true)
	if !seg.HasErr() {
		t.Error("HasErr should be true")
	}
}

func TestVolumeSegment_Render_Muted(t *testing.T) {
	t.Parallel()
	seg := barapp.NewVolumeSegment(&fakeVolumeService{level: 50}, testImgProvider(), barapp.DefaultVolumePollInterval)
	seg.Signals().Level.Set(50.0)
	seg.Signals().Muted.Set(true)
	seg.Signals().Err.Set(false)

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
	seg := barapp.NewVolumeSegment(&fakeVolumeService{}, testImgProvider(), barapp.DefaultVolumePollInterval)
	seg.Signals().Err.Set(true)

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
	seg := barapp.NewDatetimeSegment(&fakeClockService{time: "12:00PM"}, barapp.DefaultClockTickInterval)
	if seg == nil {
		t.Fatal("NewDatetimeSegment returned nil")
	}
}

func TestDatetimeSegment_TimeStr(t *testing.T) {
	t.Parallel()
	seg := barapp.NewDatetimeSegment(&fakeClockService{time: "3:45PM"}, barapp.DefaultClockTickInterval)
	seg.Signals().Time.Set("3:45PM")
	if got := seg.TimeStr(); got != "3:45PM" {
		t.Errorf("TimeStr = %q, want %q", got, "3:45PM")
	}
}

func TestDatetimeSegment_Render(t *testing.T) {
	t.Parallel()
	seg := barapp.NewDatetimeSegment(&fakeClockService{time: "4:20PM"}, barapp.DefaultClockTickInterval)
	seg.Signals().Time.Set("4:20PM")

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
	bar := barapp.NewBar(&fakeCPUService{usage: 50}, &fakeVolumeService{level: 75, muted: false}, &fakeClockService{time: "12:00PM"}, testImgProvider())
	if bar == nil {
		t.Fatal("NewBar returned nil")
	}
}

func TestBar_DefaultSize(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(&fakeCPUService{}, &fakeVolumeService{}, &fakeClockService{}, testImgProvider())
	w, h := bar.DefaultSize()
	if w != "100%" || h != "32px" {
		t.Errorf("DefaultSize = (%q, %q), want (%q, %q)", w, h, "100%", "32px")
	}
}

func TestBar_SegmentAccessors(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(&fakeCPUService{}, &fakeVolumeService{}, &fakeClockService{}, testImgProvider())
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
	bar := barapp.NewBar(&fakeCPUService{}, &fakeVolumeService{}, &fakeClockService{}, testImgProvider())
	if sig := bar.CPUSegment().Signals(); sig.Usage == nil {
		t.Error("CPU Usage signal is nil")
	}
	if sig := bar.VolumeSegment().Signals(); sig.Level == nil {
		t.Error("Volume Level signal is nil")
	}
	if sig := bar.DatetimeSegment().Signals(); sig.Time == nil {
		t.Error("Datetime Time signal is nil")
	}
}

func TestBar_NodeIdentity(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(&fakeCPUService{}, &fakeVolumeService{}, &fakeClockService{}, testImgProvider())
	if id := bar.NodeIdentity(); id != "bar" {
		t.Errorf("NodeIdentity = %q, want %q", id, "bar")
	}
}

func TestBar_StartStop(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(&fakeCPUService{}, &fakeVolumeService{}, &fakeClockService{}, testImgProvider())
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
	bar := barapp.NewBar(&fakeCPUService{usage: 42}, &fakeVolumeService{level: 50, muted: false}, &fakeClockService{time: "3:00PM"}, testImgProvider())
	vp := flex.Rect{Width: 800, Height: 32}
	tree := bar.Render(vp)
	if tree == nil {
		t.Fatal("Render returned nil")
	}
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
