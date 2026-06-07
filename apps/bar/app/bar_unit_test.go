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
		barapp.IconRAMSource,
		barapp.IconDiskSource,
		barapp.IconBatteryCharging,
		barapp.IconBatteryDischarging,
		barapp.IconBatteryFull,
		barapp.IconBatteryLow,
		barapp.IconMicMutedSource,
		barapp.IconMicActiveSource,
		barapp.IconErrorSource,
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

func TestCPU_HasUsage(t *testing.T) {
	t.Parallel()
	c := barapp.NewCPU(&fakeCPUService{}, barapp.DefaultCPUPollInterval)
	c.Signals().HasUsage.Set(true)
	if !c.Signals().HasUsage.Get() {
		t.Error("HasUsage should be true")
	}
	c.Signals().HasUsage.Set(false)
	if c.Signals().HasUsage.Get() {
		t.Error("HasUsage should be false after set")
	}
}

func TestCPU_HasErr(t *testing.T) {
	t.Parallel()
	c := barapp.NewCPU(&fakeCPUService{}, barapp.DefaultCPUPollInterval)
	c.Signals().Err.Set(true)
	if !c.Signals().Err.Get() {
		t.Error("Err should be true")
	}
	c.Signals().Err.Set(false)
	if c.Signals().Err.Get() {
		t.Error("Err should be false after set")
	}
}

func TestCPU_Render_Normal(t *testing.T) {
	t.Parallel()
	c := barapp.NewCPU(&fakeCPUService{}, barapp.DefaultCPUPollInterval)
	c.Signals().Usage.Set(42.0)
	c.Signals().HasUsage.Set(true)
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

func TestCPU_Render_NoUsage(t *testing.T) {
	t.Parallel()
	c := barapp.NewCPU(&fakeCPUService{}, barapp.DefaultCPUPollInterval)
	c.Signals().Usage.Set(0.0)
	c.Signals().HasUsage.Set(false)
	c.Signals().Err.Set(false)

	// First poll (no HasUsage) — should show error.
	node := c.Render()
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "ERR" {
			t.Errorf("Text content = %q, want ERR (no usage yet)", tp.Content)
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
	textNode := node.Children[1].(*ui.Node)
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

// ── RAM ──

func TestRAM_New(t *testing.T) {
	t.Parallel()
	r := barapp.NewRAM(&fakeRAMService{}, barapp.DefaultRAMPollInterval)
	if r == nil {
		t.Fatal("NewRAM returned nil")
	}
}

func TestRAM_Signals(t *testing.T) {
	t.Parallel()
	r := barapp.NewRAM(&fakeRAMService{}, barapp.DefaultRAMPollInterval)
	r.Signals().UsedGB.Set(7.2)
	r.Signals().TotalGB.Set(15.6)
	r.Signals().Percentage.Set(46)
	r.Signals().HasMetrics.Set(true)
	r.Signals().Err.Set(false)

	if r.Signals().UsedGB.Get() != 7.2 {
		t.Error("UsedGB mismatch")
	}
	if r.Signals().Percentage.Get() != 46 {
		t.Error("Percentage mismatch")
	}
}

func TestRAM_Render_Normal(t *testing.T) {
	t.Parallel()
	r := barapp.NewRAM(&fakeRAMService{}, barapp.DefaultRAMPollInterval)
	r.Signals().UsedGB.Set(7.2)
	r.Signals().TotalGB.Set(15.6)
	r.Signals().Percentage.Set(46)
	r.Signals().HasMetrics.Set(true)
	r.Signals().Err.Set(false)

	node := r.Render()
	assertVisibleSegment(t, node)
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "7.2G/15.6G 46%" {
			t.Errorf("Text content = %q, want %q", tp.Content, "7.2G/15.6G 46%")
		}
	}
}

func TestRAM_Render_Error(t *testing.T) {
	t.Parallel()
	r := barapp.NewRAM(&fakeRAMService{}, barapp.DefaultRAMPollInterval)
	r.Signals().Err.Set(true)

	node := r.Render()
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "ERR" {
			t.Errorf("Text content = %q, want ERR", tp.Content)
		}
	}
}

func TestRAM_Render_Blink(t *testing.T) {
	t.Parallel()
	r := barapp.NewRAM(&fakeRAMService{}, barapp.DefaultRAMPollInterval)
	r.Signals().UsedGB.Set(12.2)
	r.Signals().TotalGB.Set(15.6)
	r.Signals().Percentage.Set(82)
	r.Signals().HasMetrics.Set(true)
	r.Signals().Err.Set(false)

	node := r.Render()
	assertVisibleSegment(t, node)
	// At >=80%, should render with blink text (either BlinkOn or BlinkOff state).
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}
}

// ── Disk ──

func TestDisk_New(t *testing.T) {
	t.Parallel()
	d := barapp.NewDisk(&fakeDiskService{}, "/", barapp.DefaultDiskPollInterval)
	if d == nil {
		t.Fatal("NewDisk returned nil")
	}
}

func TestDisk_Render_Normal(t *testing.T) {
	t.Parallel()
	d := barapp.NewDisk(&fakeDiskService{}, "/", barapp.DefaultDiskPollInterval)
	d.Signals().UsedGB.Set(120.5)
	d.Signals().TotalGB.Set(500.0)
	d.Signals().Percentage.Set(24)
	d.Signals().HasMetrics.Set(true)
	d.Signals().Err.Set(false)

	node := d.Render()
	assertVisibleSegment(t, node)
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "120.5G/500.0G 24%" {
			t.Errorf("Text content = %q, want %q", tp.Content, "120.5G/500.0G 24%")
		}
	}
}

func TestDisk_Render_Error(t *testing.T) {
	t.Parallel()
	d := barapp.NewDisk(&fakeDiskService{}, "/", barapp.DefaultDiskPollInterval)
	d.Signals().Err.Set(true)

	node := d.Render()
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "ERR" {
			t.Errorf("Text content = %q, want ERR", tp.Content)
		}
	}
}

// ── Battery ──

func TestBattery_New(t *testing.T) {
	t.Parallel()
	b := barapp.NewBattery(&fakeBatteryService{}, barapp.DefaultBatteryPollInterval)
	if b == nil {
		t.Fatal("NewBattery returned nil")
	}
}

func TestBattery_Render_Unavailable(t *testing.T) {
	t.Parallel()
	b := barapp.NewBattery(&fakeBatteryService{}, barapp.DefaultBatteryPollInterval)
	b.Signals().HasInfo.Set(false)
	b.Signals().Err.Set(false)

	node := b.Render()
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "N/A" {
			t.Errorf("Text content = %q, want %q", tp.Content, "N/A")
		}
	}
}

func TestBattery_Render_Full(t *testing.T) {
	t.Parallel()
	b := barapp.NewBattery(&fakeBatteryService{}, barapp.DefaultBatteryPollInterval)
	b.Signals().Capacity.Set(100)
	b.Signals().Status.Set("Full")
	b.Signals().HasInfo.Set(true)
	b.Signals().Err.Set(false)

	node := b.Render()
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}
}

func TestBattery_Render_Charging(t *testing.T) {
	t.Parallel()
	b := barapp.NewBattery(&fakeBatteryService{}, barapp.DefaultBatteryPollInterval)
	b.Signals().Capacity.Set(75)
	b.Signals().Status.Set("Charging")
	b.Signals().HasInfo.Set(true)
	b.Signals().Err.Set(false)

	node := b.Render()
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}
}

func TestBattery_Render_Warning(t *testing.T) {
	t.Parallel()
	b := barapp.NewBattery(&fakeBatteryService{}, barapp.DefaultBatteryPollInterval)
	b.Signals().Capacity.Set(20)
	b.Signals().Status.Set("Discharging")
	b.Signals().HasInfo.Set(true)
	b.Signals().Err.Set(false)

	node := b.Render()
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}
}

// ── Microphone ──

func TestMicrophone_New(t *testing.T) {
	t.Parallel()
	m := barapp.NewMicrophone(&fakeMicService{level: 50}, barapp.DefaultMicPollInterval)
	if m == nil {
		t.Fatal("NewMicrophone returned nil")
	}
}

func TestMicrophone_Render_Active(t *testing.T) {
	t.Parallel()
	m := barapp.NewMicrophone(&fakeMicService{level: 50}, barapp.DefaultMicPollInterval)
	m.Signals().Level.Set(75.0)
	m.Signals().Muted.Set(false)
	m.Signals().Err.Set(false)

	node := m.Render()
	assertVisibleSegment(t, node)
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "75%" {
			t.Errorf("Text content = %q, want %q", tp.Content, "75%")
		}
	}
}

func TestMicrophone_Render_Muted(t *testing.T) {
	t.Parallel()
	m := barapp.NewMicrophone(&fakeMicService{level: 50}, barapp.DefaultMicPollInterval)
	m.Signals().Level.Set(50.0)
	m.Signals().Muted.Set(true)
	m.Signals().Err.Set(false)

	node := m.Render()
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "50%" {
			t.Errorf("Text content = %q, want %q", tp.Content, "50%")
		}
	}
}

func TestMicrophone_Render_Error(t *testing.T) {
	t.Parallel()
	m := barapp.NewMicrophone(&fakeMicService{level: 50}, barapp.DefaultMicPollInterval)
	m.Signals().Err.Set(true)

	node := m.Render()
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "ERR" {
			t.Errorf("Text content = %q, want ERR", tp.Content)
		}
	}
}

// ── Workspace ──

func TestWorkspace_New(t *testing.T) {
	t.Parallel()
	w := barapp.NewWorkspace(&fakeWMService{}, barapp.DefaultWorkspacePollInterval)
	if w == nil {
		t.Fatal("NewWorkspace returned nil")
	}
}

func TestWorkspace_Render_NotDetected(t *testing.T) {
	t.Parallel()
	w := barapp.NewWorkspace(&fakeWMService{}, barapp.DefaultWorkspacePollInterval)
	w.Signals().WMDetected.Set(false)

	node := w.Render()
	if node == nil {
		t.Fatal("expected non-nil node for NotDetected")
	}
	if len(node.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(node.Children))
	}
	textNode := node.Children[0].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "No WM" {
			t.Errorf("Text content = %q, want %q", tp.Content, "No WM")
		}
	}
}

func TestWorkspace_Render_TransientError(t *testing.T) {
	t.Parallel()
	w := barapp.NewWorkspace(&fakeWMService{}, barapp.DefaultWorkspacePollInterval)
	w.Signals().WMDetected.Set(true)
	w.Signals().Err.Set(true)
	w.Signals().ErrTransient.Set(true)

	node := w.Render()
	if node != nil {
		t.Error("expected nil (null_tree) for transient error")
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
	bar := barapp.NewBar(barapp.BarConfig{
		CPUService:    &fakeCPUService{usage: 50},
		VolumeService: &fakeVolumeService{level: 75, muted: false},
		ClockService:  &fakeClockService{time: "12:00PM"},
	})
	if bar == nil {
		t.Fatal("NewBar returned nil")
	}
}

func TestBar_DefaultSize(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(barapp.BarConfig{})
	w, h := bar.DefaultSize()
	if w != "100%" || h != "32px" {
		t.Errorf("DefaultSize = (%q, %q), want (%q, %q)", w, h, "100%", "32px")
	}
}

func TestBar_ComponentAccessors(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(barapp.BarConfig{})
	if c := bar.CPU(); c == nil {
		t.Error("CPU returned nil")
	}
	if v := bar.Volume(); v == nil {
		t.Error("Volume returned nil")
	}
	if d := bar.DateTime(); d == nil {
		t.Error("DateTime returned nil")
	}
	if r := bar.RAM(); r == nil {
		t.Error("RAM returned nil")
	}
	if d := bar.Disk(); d == nil {
		t.Error("Disk returned nil")
	}
	if b := bar.Battery(); b == nil {
		t.Error("Battery returned nil")
	}
	if m := bar.Microphone(); m == nil {
		t.Error("Microphone returned nil")
	}
	if w := bar.Workspace(); w == nil {
		t.Error("Workspace returned nil")
	}
}

func TestBar_NodeIdentity(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(barapp.BarConfig{})
	if id := bar.NodeIdentity(); id != "bar" {
		t.Errorf("NodeIdentity = %q, want %q", id, "bar")
	}
}

func TestBar_Render(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(barapp.BarConfig{
		CPUService:     &fakeCPUService{usage: 42},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "3:00PM"},
		WMService:      &fakeWMService{},
	})

	// Setup all component signals for a valid render.
	bar.CPU().Signals().Usage.Set(42)
	bar.CPU().Signals().HasUsage.Set(true)
	bar.CPU().Signals().Err.Set(false)

	bar.RAM().Signals().UsedGB.Set(7.2)
	bar.RAM().Signals().TotalGB.Set(15.6)
	bar.RAM().Signals().Percentage.Set(46)
	bar.RAM().Signals().HasMetrics.Set(true)
	bar.RAM().Signals().Err.Set(false)

	bar.Disk().Signals().UsedGB.Set(120.5)
	bar.Disk().Signals().TotalGB.Set(500.0)
	bar.Disk().Signals().Percentage.Set(24)
	bar.Disk().Signals().HasMetrics.Set(true)
	bar.Disk().Signals().Err.Set(false)

	bar.Battery().Signals().Capacity.Set(85)
	bar.Battery().Signals().Status.Set("Discharging")
	bar.Battery().Signals().HasInfo.Set(true)
	bar.Battery().Signals().Err.Set(false)

	bar.Volume().Signals().Level.Set(50)
	bar.Volume().Signals().Muted.Set(false)
	bar.Volume().Signals().Err.Set(false)

	bar.Microphone().Signals().Level.Set(30)
	bar.Microphone().Signals().Muted.Set(false)
	bar.Microphone().Signals().Err.Set(false)

	bar.Workspace().Signals().WMDetected.Set(true)
	bar.Workspace().Signals().Err.Set(false)

	vp := flex.Rect{Width: 1200, Height: 32}
	node := bar.Render(vp)
	if node == nil {
		t.Fatal("Render returned nil")
	}
	if node.Kind != ui.KindRow {
		t.Errorf("expected root KindRow, got %v", node.Kind)
	}
	// Two children: workspace (left zone) and center row.
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children (left workspace + center row), got %d", len(node.Children))
	}
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok {
		t.Fatalf("expected FlexProps, got %T", node.Props)
	}
	_, _, _, bgA := fp.Style.Background.RGBA()
	if bgA == 0 {
		t.Error("bar root background is transparent")
	}
	// Center row should contain 7 metrics.
	centerRow, ok := node.Children[1].(*ui.Node)
	if !ok {
		t.Fatalf("center child is %T, want *ui.Node", node.Children[1])
	}
	if centerRow.Kind != ui.KindRow {
		t.Errorf("center row kind = %v, want KindRow", centerRow.Kind)
	}
	if len(centerRow.Children) != 7 {
		t.Fatalf("expected 7 center metrics, got %d", len(centerRow.Children))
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

type fakeRAMService struct{}

func (f *fakeRAMService) RAM() (float64, float64, int, error) { return 7.2, 15.6, 46, nil }

type fakeDiskService struct{}

func (f *fakeDiskService) Disk(mountPoint string) (float64, float64, int, error) {
	return 120.5, 500.0, 24, nil
}

type fakeBatteryService struct{}

func (f *fakeBatteryService) Battery() (int, string, error) { return 85, "Discharging", nil }

type fakeMicService struct{ level float64 }

func (f *fakeMicService) Mic() (float64, bool, error) { return f.level, false, nil }
func (f *fakeMicService) ToggleMic()                  {}
func (f *fakeMicService) AdjustMic(delta float64)     { f.level += delta }

type fakeWMService struct{ detected bool }

func (f *fakeWMService) Detect() bool { return f.detected }
func (f *fakeWMService) GetWorkspaces() ([]barapp.WorkspaceInfo, error) {
	return nil, nil
}
func (f *fakeWMService) SwitchWorkspace(id string) error { return nil }
