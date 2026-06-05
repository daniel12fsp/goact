package app_test

import (
	"testing"

	barapp "toolkit/apps/bar/app"
	"toolkit/flex"
	toolkitimage "toolkit/image"
	"toolkit/ui"
)

func testImgProvider() {
	toolkitimage.SetDefaultProvider(toolkitimage.NewSVGAdapter())
}

func TestIconSourcesLoadSVG(t *testing.T) {
	t.Parallel()
	provider := toolkitimage.NewSVGAdapter()
	for _, src := range []string{
		barapp.IconCPUSource,
		barapp.IconVolumeMutedSource,
		barapp.IconVolumeLowSource,
		barapp.IconVolumeMediumSource,
		barapp.IconVolumeHighSource,
	} {
		pixels, w, h, err := provider.Load(src)
		if err != nil {
			t.Fatalf("Load(%q): %v", src, err)
		}
		if w <= 0 || h <= 0 || len(pixels) == 0 {
			t.Fatalf("Load(%q) = %dx%d len=%d, want visible pixels", src, w, h, len(pixels))
		}
	}
}

func TestCPU_New(t *testing.T) {
	t.Parallel()
	c := barapp.NewCPU(&fakeCPUService{}, barapp.DefaultCPUPollInterval)
	if c == nil {
		t.Fatal("NewCPU returned nil")
	}
}

func TestCPU_Usage(t *testing.T) {
	t.Parallel()
	c := barapp.NewCPU(&fakeCPUService{}, barapp.DefaultCPUPollInterval)
	c.Signals().Usage.Set(75.0)
	if u := c.Signals().Usage.Get(); u != 75.0 {
		t.Errorf("Usage = %f, want 75.0", u)
	}
}

func TestCPU_HasErr(t *testing.T) {
	t.Parallel()
	c := barapp.NewCPU(&fakeCPUService{}, barapp.DefaultCPUPollInterval)
	c.Signals().Err.Set(true)
	if !c.Signals().Err.Get() {
		t.Error("HasErr should be true")
	}
	c.Signals().Err.Set(false)
	if c.Signals().Err.Get() {
		t.Error("HasErr should be false after set")
	}
}

func TestCPU_Render_Normal(t *testing.T) {
	t.Parallel()
	c := barapp.NewCPU(&fakeCPUService{}, barapp.DefaultCPUPollInterval)
	c.Signals().Usage.Set(42.0)
	c.Signals().Err.Set(false)

	node := c.Render()
	assertVisibleSegment(t, node)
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

func TestCPU_Render_Error(t *testing.T) {
	t.Parallel()
	c := barapp.NewCPU(&fakeCPUService{}, barapp.DefaultCPUPollInterval)
	c.Signals().Err.Set(true)

	node := c.Render()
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

// ── Volume ──

func TestVolume_New(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(&fakeVolumeService{level: 50}, barapp.DefaultVolumePollInterval)
	if v == nil {
		t.Fatal("NewVolume returned nil")
	}
}

func TestVolume_Level(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(&fakeVolumeService{level: 50}, barapp.DefaultVolumePollInterval)
	v.Signals().Level.Set(75.0)
	if l := v.Signals().Level.Get(); l != 75.0 {
		t.Errorf("Level = %f, want 75.0", l)
	}
}

func TestVolume_Muted(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(&fakeVolumeService{level: 50}, barapp.DefaultVolumePollInterval)
	v.Signals().Muted.Set(true)
	if !v.Signals().Muted.Get() {
		t.Error("Muted should be true")
	}
}

func TestVolume_HasErr(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(&fakeVolumeService{level: 50}, barapp.DefaultVolumePollInterval)
	v.Signals().Err.Set(true)
	if !v.Signals().Err.Get() {
		t.Error("HasErr should be true")
	}
}

func TestVolume_Render_Muted(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(&fakeVolumeService{level: 50}, barapp.DefaultVolumePollInterval)
	v.Signals().Level.Set(50.0)
	v.Signals().Muted.Set(true)
	v.Signals().Err.Set(false)

	node := v.Render()
	assertVisibleSegment(t, node)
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

func TestVolume_Render_Error(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(&fakeVolumeService{level: 50}, barapp.DefaultVolumePollInterval)
	v.Signals().Err.Set(true)

	node := v.Render()
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "ERR" {
			t.Errorf("Text content = %q, want %q", tp.Content, "ERR")
		}
	}
}

// ── DateTime ──

func TestDateTime_New(t *testing.T) {
	t.Parallel()
	d := barapp.NewDateTime(&fakeClockService{time: "12:00PM"}, barapp.DefaultClockTickInterval)
	if d == nil {
		t.Fatal("NewDateTime returned nil")
	}
}

func TestDateTime_TimeStr(t *testing.T) {
	t.Parallel()
	d := barapp.NewDateTime(&fakeClockService{time: "3:45PM"}, barapp.DefaultClockTickInterval)
	d.Signals().Time.Set("3:45PM")
	if got := d.Signals().Time.Get(); got != "3:45PM" {
		t.Errorf("TimeStr = %q, want %q", got, "3:45PM")
	}
}

func TestDateTime_Render(t *testing.T) {
	t.Parallel()
	d := barapp.NewDateTime(&fakeClockService{time: "4:20PM"}, barapp.DefaultClockTickInterval)
	d.Signals().Time.Set("4:20PM")

	node := d.Render()
	assertVisibleSegment(t, node)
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
	bar := barapp.NewBar(&fakeCPUService{usage: 50}, &fakeVolumeService{level: 75, muted: false}, &fakeClockService{time: "12:00PM"})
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

func TestBar_ComponentAccessors(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(&fakeCPUService{}, &fakeVolumeService{}, &fakeClockService{})
	if c := bar.CPU(); c == nil {
		t.Error("CPU returned nil")
	}
	if v := bar.Volume(); v == nil {
		t.Error("Volume returned nil")
	}
	if d := bar.DateTime(); d == nil {
		t.Error("DateTime returned nil")
	}
}

func TestBar_SignalAccessors(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(&fakeCPUService{}, &fakeVolumeService{}, &fakeClockService{})
	if sig := bar.CPU().Signals(); sig.Usage == nil {
		t.Error("CPU Usage signal is nil")
	}
	if sig := bar.Volume().Signals(); sig.Level == nil {
		t.Error("Volume Level signal is nil")
	}
	if sig := bar.DateTime().Signals(); sig.Time == nil {
		t.Error("Datetime Time signal is nil")
	}
}

func TestBar_NodeIdentity(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(&fakeCPUService{}, &fakeVolumeService{}, &fakeClockService{})
	if id := bar.NodeIdentity(); id != "bar" {
		t.Errorf("NodeIdentity = %q, want %q", id, "bar")
	}
}

func TestBar_Render(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(&fakeCPUService{usage: 42}, &fakeVolumeService{level: 50, muted: false}, &fakeClockService{time: "3:00PM"})
	vp := flex.Rect{Width: 800, Height: 32}
	node := bar.Render(vp)
	if node == nil {
		t.Fatal("Render returned nil")
	}
	if node.Kind != ui.KindRow {
		t.Errorf("expected root KindRow, got %v", node.Kind)
	}
	if len(node.Children) != 3 {
		t.Fatalf("expected 3 visible bar segments, got %d", len(node.Children))
	}
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok {
		t.Fatalf("expected FlexProps, got %T", node.Props)
	}
	_, _, _, bgA := fp.Style.Background.RGBA()
	if bgA == 0 {
		t.Error("bar root background is transparent")
	}
	for i, child := range node.Children {
		childNode, ok := child.(*ui.Node)
		if !ok {
			t.Fatalf("child %d is %T, want *ui.Node", i, child)
		}
		assertVisibleSegment(t, childNode)
	}
}

func assertVisibleSegment(t *testing.T, node *ui.Node) {
	t.Helper()
	if node.Kind != ui.KindRow {
		t.Errorf("expected visible segment KindRow, got %v", node.Kind)
	}
	if node.Item == nil {
		t.Fatal("visible segment has no flex item sizing")
	}
	if node.Item.Width <= 0 || node.Item.Height <= 0 {
		t.Fatalf("visible segment size = (%v,%v), want positive", node.Item.Width, node.Item.Height)
	}
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok {
		t.Fatalf("expected FlexProps, got %T", node.Props)
	}
	_, _, _, bgA := fp.Style.Background.RGBA()
	if bgA == 0 && !fp.Style.Gradient.Enabled {
		t.Error("visible segment has no background or gradient")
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
func (f *fakeVolumeService) ToggleMute()                    { f.muted = !f.muted }
func (f *fakeVolumeService) AdjustVolume(delta float64)     { f.level += delta }

type fakeClockService struct{ time string }

func (f *fakeClockService) Now() string { return f.time }
