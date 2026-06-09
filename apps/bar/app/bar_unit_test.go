package app_test

import (
	"testing"
	"unicode/utf8"

	barapp "toolkit/apps/bar/app"
	"toolkit/flex"
	"toolkit/font"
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
	assertIconTextSegmentWidth(t, node, "42%")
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

func TestCPU_UsageTransition(t *testing.T) {
	t.Parallel()
	c := barapp.NewCPU(&fakeCPUService{}, barapp.DefaultCPUPollInterval)
	// No usage yet → error.
	c.Signals().Usage.Set(0)
	c.Signals().HasUsage.Set(false)
	c.Signals().Err.Set(false)
	node := c.Render()
	if tp := node.Children[1].(*ui.Node).Props.(*ui.TextProps); tp.Content != "ERR" {
		t.Errorf("no usage: %q, want ERR", tp.Content)
	}

	// Now usage becomes available.
	c.Signals().Usage.Set(25.0)
	c.Signals().HasUsage.Set(true)
	node = c.Render()
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "25%" {
			t.Errorf("after hasUsage: %q, want %q", tp.Content, "25%")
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

func TestVolume_ToggleMuteOnClick(t *testing.T) {
	t.Parallel()
	svc := &fakeVolumeService{level: 50, muted: false}
	v := barapp.NewVolume(svc, barapp.DefaultVolumePollInterval)
	v.Signals().Level.Set(50)
	v.Signals().Muted.Set(false)
	v.Signals().Err.Set(false)

	node := v.Render()
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok || fp.OnClick == nil {
		t.Fatal("expected volume row to have OnClick handler")
	}
	fp.OnClick()
	if svc.toggleCount != 1 {
		t.Errorf("ToggleMute called %d times, want 1", svc.toggleCount)
	}
}

func TestVolume_AdjustOnScroll(t *testing.T) {
	t.Parallel()
	svc := &fakeVolumeService{level: 50}
	v := barapp.NewVolume(svc, barapp.DefaultVolumePollInterval)
	v.Signals().Level.Set(50)
	v.Signals().Muted.Set(false)
	v.Signals().Err.Set(false)

	node := v.Render()
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok || fp.OnScrollUp == nil || fp.OnScrollDown == nil {
		t.Fatal("expected scroll handlers")
	}
	fp.OnScrollUp()
	if len(svc.adjustDeltas) != 1 || svc.adjustDeltas[0] != 5 {
		t.Errorf("scroll up: got deltas %v, want [5]", svc.adjustDeltas)
	}
	fp.OnScrollDown()
	if len(svc.adjustDeltas) != 2 || svc.adjustDeltas[1] != -5 {
		t.Errorf("scroll down: got deltas %v, want [5, -5]", svc.adjustDeltas)
	}
}

func TestVolume_Render_LowVolume(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(&fakeVolumeService{level: 50}, barapp.DefaultVolumePollInterval)
	v.Signals().Level.Set(15.0)
	v.Signals().Muted.Set(false)
	v.Signals().Err.Set(false)

	node := v.Render()
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "15%" {
			t.Errorf("Text content = %q, want %q", tp.Content, "15%")
		}
	}
	// Low volume should use Low icon.
	iconNode := node.Children[0].(*ui.Node)
	if ip, ok := iconNode.Props.(*ui.ImageProps); ok {
		if ip.Source != barapp.IconVolumeLowSource {
			t.Errorf("icon = %q, want volume-low", ip.Source)
		}
	}
}

func TestVolume_Render_HighVolume(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(&fakeVolumeService{level: 50}, barapp.DefaultVolumePollInterval)
	v.Signals().Level.Set(85.0)
	v.Signals().Muted.Set(false)
	v.Signals().Err.Set(false)

	node := v.Render()
	iconNode := node.Children[0].(*ui.Node)
	if ip, ok := iconNode.Props.(*ui.ImageProps); ok {
		if ip.Source != barapp.IconVolumeHighSource {
			t.Errorf("icon = %q, want volume-high", ip.Source)
		}
	}
}

func TestVolume_Render_MutedShowsMutedIcon(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(&fakeVolumeService{level: 50}, barapp.DefaultVolumePollInterval)
	v.Signals().Level.Set(50.0)
	v.Signals().Muted.Set(true)
	v.Signals().Err.Set(false)

	node := v.Render()
	iconNode := node.Children[0].(*ui.Node)
	if ip, ok := iconNode.Props.(*ui.ImageProps); ok {
		if ip.Source != barapp.IconVolumeMutedSource {
			t.Errorf("icon = %q, want volume-muted", ip.Source)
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

func TestRAM_Render_BlinkToggles(t *testing.T) {
	r := barapp.NewRAM(&fakeRAMService{}, barapp.DefaultRAMPollInterval)
	r.Signals().UsedGB.Set(13.0)
	r.Signals().TotalGB.Set(15.6)
	r.Signals().Percentage.Set(85)
	r.Signals().HasMetrics.Set(true)
	r.Signals().Err.Set(false)

	// First render — should be one blink state.
	node1 := r.Render()
	text1 := node1.Children[1].(*ui.Node).Props.(*ui.TextProps).Content

	// Second render immediately — blink should NOT toggle (500ms not elapsed).
	node2 := r.Render()
	text2 := node2.Children[1].(*ui.Node).Props.(*ui.TextProps).Content

	if text1 != text2 {
		t.Errorf("blink toggled too quickly: %q -> %q", text1, text2)
	}
}

func TestRAM_Render_BlinkReturnsToNormal(t *testing.T) {
	r := barapp.NewRAM(&fakeRAMService{}, barapp.DefaultRAMPollInterval)
	r.Signals().UsedGB.Set(13.0)
	r.Signals().TotalGB.Set(15.6)
	r.Signals().Percentage.Set(85)
	r.Signals().HasMetrics.Set(true)
	r.Signals().Err.Set(false)

	// Render once in blink state.
	_ = r.Render()

	// Drop below 80%.
	r.Signals().Percentage.Set(70)
	node := r.Render()
	textNode := node.Children[1].(*ui.Node)
	if tp := textNode.Props.(*ui.TextProps); tp.Content != "13.0G/15.6G 70%" {
		t.Errorf("expected normal label after blink clears, got %q", tp.Content)
	}
}

func TestRAM_Render_ZeroTotal(t *testing.T) {
	t.Parallel()
	r := barapp.NewRAM(&fakeRAMService{}, barapp.DefaultRAMPollInterval)
	r.Signals().UsedGB.Set(0)
	r.Signals().TotalGB.Set(0)
	r.Signals().Percentage.Set(0)
	r.Signals().HasMetrics.Set(true)
	r.Signals().Err.Set(false)

	node := r.Render()
	// ZeroTotal state: should show "0%" as a text-only row.
	if len(node.Children) != 1 {
		t.Fatalf("expected 1 child (text only), got %d", len(node.Children))
	}
	textNode := node.Children[0].(*ui.Node)
	if textNode.Kind != ui.KindText {
		t.Errorf("expected KindText, got %v", textNode.Kind)
	}
	if tp := textNode.Props.(*ui.TextProps); tp.Content != "0%" {
		t.Errorf("Text content = %q, want %q", tp.Content, "0%")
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

func TestRAM_Render_SizesStorageLabelToContent(t *testing.T) {
	t.Parallel()
	r := barapp.NewRAM(&fakeRAMService{}, barapp.DefaultRAMPollInterval)
	r.Signals().UsedGB.Set(8.5)
	r.Signals().TotalGB.Set(31.2)
	r.Signals().Percentage.Set(27)
	r.Signals().HasMetrics.Set(true)
	r.Signals().Err.Set(false)

	node := r.Render()
	assertMetricLabelFits(t, node, "8.5G/31.2G 27%")
}

func TestDisk_Render_SizesStorageLabelToContent(t *testing.T) {
	t.Parallel()
	d := barapp.NewDisk(&fakeDiskService{}, "/", barapp.DefaultDiskPollInterval)
	d.Signals().UsedGB.Set(76.7)
	d.Signals().TotalGB.Set(91.9)
	d.Signals().Percentage.Set(83)
	d.Signals().HasMetrics.Set(true)
	d.Signals().Err.Set(false)

	node := d.Render()
	assertMetricLabelFits(t, node, "76.7G/91.9G 83%")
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

func TestDisk_Render_ZeroTotal(t *testing.T) {
	t.Parallel()
	d := barapp.NewDisk(&fakeDiskService{}, "/", barapp.DefaultDiskPollInterval)
	d.Signals().UsedGB.Set(0)
	d.Signals().TotalGB.Set(0)
	d.Signals().Percentage.Set(0)
	d.Signals().HasMetrics.Set(true)
	d.Signals().Err.Set(false)

	node := d.Render()
	// ZeroTotal state: should show "0%" as a text-only row.
	if len(node.Children) != 1 {
		t.Fatalf("expected 1 child (text only), got %d", len(node.Children))
	}
	textNode := node.Children[0].(*ui.Node)
	if textNode.Kind != ui.KindText {
		t.Errorf("expected KindText, got %v", textNode.Kind)
	}
	if tp := textNode.Props.(*ui.TextProps); tp.Content != "0%" {
		t.Errorf("Text content = %q, want %q", tp.Content, "0%")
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

func TestBattery_Render_LowBlinkToggles(t *testing.T) {
	b := barapp.NewBattery(&fakeBatteryService{}, barapp.DefaultBatteryPollInterval)
	b.Signals().Capacity.Set(5)
	b.Signals().Status.Set("Discharging")
	b.Signals().HasInfo.Set(true)
	b.Signals().Err.Set(false)

	// First render — BlinkOn (dim icon) or BlinkOff (red icon); text remains visible.
	node1 := b.Render()
	children1 := len(node1.Children)

	// Second render immediately — blink should NOT toggle (600ms not elapsed).
	node2 := b.Render()
	children2 := len(node2.Children)

	if children1 != children2 {
		t.Errorf("blink toggled too quickly: children %d -> %d", children1, children2)
	}
	// Low blink states keep icon + readable percentage text.
	if children1 != 2 {
		t.Errorf("expected 2 children for low blink (icon + text), got %d", children1)
	}
}

func TestBattery_Render_LowNonBlink(t *testing.T) {
	t.Parallel()
	b := barapp.NewBattery(&fakeBatteryService{}, barapp.DefaultBatteryPollInterval)
	b.Signals().Capacity.Set(10)
	b.Signals().Status.Set("Discharging")
	b.Signals().HasInfo.Set(true)
	b.Signals().Err.Set(false)

	// Render once to set blink state, then wait and check.
	_ = b.Render()

	// Capacity stays low, status stays Discharging — should still render low state.
	node := b.Render()
	if node == nil {
		t.Fatal("expected non-nil node for low battery")
	}
}

func TestBattery_Render_Normal(t *testing.T) {
	t.Parallel()
	b := barapp.NewBattery(&fakeBatteryService{}, barapp.DefaultBatteryPollInterval)
	b.Signals().Capacity.Set(60)
	b.Signals().Status.Set("Discharging")
	b.Signals().HasInfo.Set(true)
	b.Signals().Err.Set(false)

	node := b.Render()
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children (icon + text), got %d", len(node.Children))
	}
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "60%" {
			t.Errorf("Text content = %q, want %q", tp.Content, "60%")
		}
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

func TestMicrophone_ToggleMuteOnClick(t *testing.T) {
	t.Parallel()
	svc := &fakeMicService{level: 50, muted: false}
	m := barapp.NewMicrophone(svc, barapp.DefaultMicPollInterval)
	m.Signals().Level.Set(50)
	m.Signals().Muted.Set(false)
	m.Signals().Err.Set(false)

	node := m.Render()
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok || fp.OnClick == nil {
		t.Fatal("expected microhone row to have OnClick handler")
	}
	fp.OnClick()
	if svc.toggleCount != 1 {
		t.Errorf("ToggleMic called %d times, want 1", svc.toggleCount)
	}
}

func TestMicrophone_AdjustOnScroll(t *testing.T) {
	t.Parallel()
	svc := &fakeMicService{level: 50}
	m := barapp.NewMicrophone(svc, barapp.DefaultMicPollInterval)
	m.Signals().Level.Set(50)
	m.Signals().Muted.Set(false)
	m.Signals().Err.Set(false)

	node := m.Render()
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok || fp.OnScrollUp == nil || fp.OnScrollDown == nil {
		t.Fatal("expected scroll handlers")
	}
	fp.OnScrollUp()
	if len(svc.adjustDeltas) != 1 || svc.adjustDeltas[0] != 5 {
		t.Errorf("scroll up: got deltas %v, want [5]", svc.adjustDeltas)
	}
	fp.OnScrollDown()
	if len(svc.adjustDeltas) != 2 || svc.adjustDeltas[1] != -5 {
		t.Errorf("scroll down: got deltas %v, want [5, -5]", svc.adjustDeltas)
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

func TestWorkspace_Render_WMError(t *testing.T) {
	t.Parallel()
	w := barapp.NewWorkspace(&fakeWMService{}, barapp.DefaultWorkspacePollInterval)
	w.Signals().WMDetected.Set(true)
	w.Signals().Err.Set(true)
	w.Signals().ErrTransient.Set(false)

	node := w.Render()
	if node == nil {
		t.Fatal("expected non-nil node for non-transient WM error")
	}
	// WMError: error icon + "workspace" text.
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children (error icon + text), got %d", len(node.Children))
	}
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "workspace" {
			t.Errorf("Text content = %q, want %q", tp.Content, "workspace")
		}
	}
}

func TestWorkspace_Render_EmptyButtons(t *testing.T) {
	t.Parallel()
	w := barapp.NewWorkspace(&fakeWMService{detected: true}, barapp.DefaultWorkspacePollInterval)
	w.Signals().WMDetected.Set(true)
	w.Signals().Err.Set(false)
	w.Signals().ErrTransient.Set(false)
	w.Signals().Dirty.Get() // track dependency

	node := w.Render()
	// Active state with empty workspace list: empty row.
	if node == nil {
		t.Fatal("expected non-nil node for active state (empty)")
	}
	if len(node.Children) != 0 {
		t.Fatalf("expected 0 children for empty workspace list, got %d", len(node.Children))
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
	assertTextSegmentWidth(t, node, "4:20PM")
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
	if w != "100%" || h != "36px" {
		t.Errorf("DefaultSize = (%q, %q), want (%q, %q)", w, h, "100%", "36px")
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

func TestBar_SetFontProviderUsesGlyphAdvances(t *testing.T) {
	t.Parallel()
	bar := barapp.NewBar(barapp.BarConfig{
		CPUService: &fakeCPUService{usage: 42},
		WMService:  &fakeWMService{},
	})
	bar.SetFontProvider(variableMetricFontProvider{})
	bar.CPU().Signals().Usage.Set(42)
	bar.CPU().Signals().HasUsage.Set(true)
	bar.CPU().Signals().Err.Set(false)
	bar.Workspace().Signals().WMDetected.Set(true)
	bar.Workspace().Signals().Err.Set(false)

	node := bar.Render(flex.Rect{Width: 1200, Height: 32})
	rightRow := node.Children[1].(*ui.Node)
	metricsRow := rightRow.Children[0].(*ui.Node)
	cpuNode := metricsRow.Children[0].(*ui.Node)
	textNode := cpuNode.Children[1].(*ui.Node)
	if textNode.Item.Width != 19 {
		t.Fatalf("CPU text width = %v, want real glyph advance width 19", textNode.Item.Width)
	}
	if cpuNode.Item.Width != 53 {
		t.Fatalf("CPU segment width = %v, want icon + gap + glyph width + padding = 53", cpuNode.Item.Width)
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
	// Two children: workspace (left zone) and right zone (metrics + traybar).
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children (left workspace + right zone), got %d", len(node.Children))
	}
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok {
		t.Fatalf("expected FlexProps, got %T", node.Props)
	}
	_, _, _, bgA := fp.Style.Background.RGBA()
	if bgA == 0 {
		t.Error("bar root background is transparent")
	}
	// Right zone contains metrics row and traybar (traybar is nil with no TrayService).
	rightRow, ok := node.Children[1].(*ui.Node)
	if !ok {
		t.Fatalf("right child is %T, want *ui.Node", node.Children[1])
	}
	if rightRow.Kind != ui.KindRow {
		t.Errorf("right row kind = %v, want KindRow", rightRow.Kind)
	}
	// With nil TrayService, traybar returns nil, so rightRow has only metricsRow.
	if len(rightRow.Children) != 1 {
		t.Fatalf("expected 1 child in right zone (metrics row), got %d", len(rightRow.Children))
	}
	metricsRow, ok := rightRow.Children[0].(*ui.Node)
	if !ok {
		t.Fatalf("metrics child is %T, want *ui.Node", rightRow.Children[0])
	}
	// Metrics row should contain 7 segments.
	if len(metricsRow.Children) != 7 {
		t.Fatalf("expected 7 metrics, got %d", len(metricsRow.Children))
	}
}

func assertMetricLabelFits(t *testing.T, node *ui.Node, wantLabel string) {
	t.Helper()
	if len(node.Children) < 2 {
		t.Fatalf("metric children = %d, want icon + text", len(node.Children))
	}
	textNode, ok := node.Children[1].(*ui.Node)
	if !ok {
		t.Fatalf("metric text child is %T, want *ui.Node", node.Children[1])
	}
	props, ok := textNode.Props.(*ui.TextProps)
	if !ok {
		t.Fatalf("metric text props are %T, want *ui.TextProps", textNode.Props)
	}
	if props.Content != wantLabel {
		t.Fatalf("metric label = %q, want %q", props.Content, wantLabel)
	}
	if textNode.Item == nil {
		t.Fatal("metric text has no flex item sizing")
	}
	wantTextWidth := float64(utf8.RuneCountInString(wantLabel) * 8)
	if textNode.Item.Width < wantTextWidth {
		t.Fatalf("metric text width = %v, want at least %v", textNode.Item.Width, wantTextWidth)
	}
	if node.Item == nil {
		t.Fatal("metric segment has no flex item sizing")
	}
	wantSegmentWidth := textNode.Item.Width + 34
	if node.Item.Width != wantSegmentWidth {
		t.Fatalf("metric segment width = %v, want %v", node.Item.Width, wantSegmentWidth)
	}
}

func assertIconTextSegmentWidth(t *testing.T, node *ui.Node, label string) {
	t.Helper()
	if node.Item == nil {
		t.Fatal("segment has no flex item sizing")
	}
	want := float64(utf8.RuneCountInString(label)*8 + 16 + 8 + 10)
	if node.Item.Width != want {
		t.Fatalf("segment width = %v, want %v", node.Item.Width, want)
	}
}

func assertTextSegmentWidth(t *testing.T, node *ui.Node, label string) {
	t.Helper()
	if node.Item == nil {
		t.Fatal("segment has no flex item sizing")
	}
	want := float64(utf8.RuneCountInString(label)*8 + 10)
	if node.Item.Width != want {
		t.Fatalf("segment width = %v, want %v", node.Item.Width, want)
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
	level        float64
	muted        bool
	toggleCount  int
	adjustDeltas []float64
}

func (f *fakeVolumeService) Volume() (float64, bool, error) { return f.level, f.muted, nil }
func (f *fakeVolumeService) ToggleMute()                    { f.muted = !f.muted; f.toggleCount++ }
func (f *fakeVolumeService) LaunchMixer()                   {}
func (f *fakeVolumeService) AdjustVolume(delta float64) {
	f.level += delta
	f.adjustDeltas = append(f.adjustDeltas, delta)
}

type fakeClockService struct{ time string }

func (f *fakeClockService) Now() string { return f.time }

type fakeRAMService struct {
	usedGB  float64
	totalGB float64
	pct     int
}

func (f *fakeRAMService) RAM() (float64, float64, int, error) { return f.usedGB, f.totalGB, f.pct, nil }

type fakeDiskService struct {
	usedGB  float64
	totalGB float64
	pct     int
}

func (f *fakeDiskService) Disk(mountPoint string) (float64, float64, int, error) {
	return f.usedGB, f.totalGB, f.pct, nil
}

type fakeBatteryService struct {
	capacity int
	status   string
}

func (f *fakeBatteryService) Battery() (int, string, error) { return f.capacity, f.status, nil }

type fakeMicService struct {
	level        float64
	muted        bool
	toggleCount  int
	adjustDeltas []float64
}

func (f *fakeMicService) Mic() (float64, bool, error) { return f.level, f.muted, nil }
func (f *fakeMicService) ToggleMic()                  { f.muted = !f.muted; f.toggleCount++ }
func (f *fakeMicService) LaunchMixer()                {}
func (f *fakeMicService) AdjustMic(delta float64) {
	f.level += delta
	f.adjustDeltas = append(f.adjustDeltas, delta)
}

type fakeWMService struct {
	detected    bool
	workspaces  []barapp.WorkspaceInfo
	switchCalls []string
}

func (f *fakeWMService) Detect() bool { return f.detected }
func (f *fakeWMService) GetWorkspaces() ([]barapp.WorkspaceInfo, error) {
	if f.workspaces == nil {
		return nil, nil
	}
	return f.workspaces, nil
}
func (f *fakeWMService) SwitchWorkspace(id string) error {
	f.switchCalls = append(f.switchCalls, id)
	return nil
}

type variableMetricFontProvider struct{}

func (variableMetricFontProvider) Available() []string { return []string{"Iosevka Term"} }
func (variableMetricFontProvider) Face(string, float64) (font.Face, error) {
	return variableMetricFace{}, nil
}

type variableMetricFace struct{}

func (variableMetricFace) Metrics() font.Metrics { return font.Metrics{Height: 12, LineHeight: 12} }
func (variableMetricFace) Kerning(_, _ rune) int { return 0 }
func (variableMetricFace) Name() string          { return "Iosevka Term" }
func (variableMetricFace) Size() float64         { return 12 }
func (variableMetricFace) Glyph(r rune) *font.Glyph {
	advances := map[rune]int{'4': 5, '2': 11, '%': 3}
	advance := advances[r]
	if advance == 0 {
		advance = 7
	}
	return &font.Glyph{ID: font.GlyphID(r), Width: advance, Height: 10, Advance: advance}
}
