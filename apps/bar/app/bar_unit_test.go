package app_test

import (
	"context"
	"testing"

	barapp "toolkit/apps/bar/app"
	appservices "toolkit/apps/bar/app/services"
	"toolkit/core"
	"toolkit/flex"
	toolkitimage "toolkit/image"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

func testImgProvider() {
	toolkitimage.SetAssetBaseDir("../assets/icons")
}

func TestIconSourcesLoadSVG(t *testing.T) {
	t.Parallel()
	toolkitimage.SetAssetBaseDir("../assets/icons")
	provider := toolkitimage.DefaultProvider()
	for _, src := range []string{
		"cpu.svg",
		"notification.svg",
		"volume-muted.svg",
		"volume-low.svg",
		"volume-medium.svg",
		"volume-high.svg",
		"ram.svg",
		"disk.svg",
		"battery-charging.svg",
		"battery-discharging.svg",
		"battery-full.svg",
		"battery-low.svg",
		"microphone-active.svg",
		"error.svg",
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
	c := barapp.NewCPU()
	if c == nil {
		t.Fatal("NewCPU returned nil")
	}
}

func TestCPU_Usage(t *testing.T) {
	t.Parallel()
	c := barapp.NewCPU()
	c.Usage.Set(75.0)
	if u := c.Usage.Get(); u != 75.0 {
		t.Errorf("Usage = %f, want 75.0", u)
	}
}

func TestCPU_HasUsage(t *testing.T) {
	t.Parallel()
	c := barapp.NewCPU()
	c.HasUsage.Set(true)
	if !c.HasUsage.Get() {
		t.Error("HasUsage should be true")
	}
	c.HasUsage.Set(false)
	if c.HasUsage.Get() {
		t.Error("HasUsage should be false after set")
	}
}

func TestCPU_HasErr(t *testing.T) {
	t.Parallel()
	c := barapp.NewCPU()
	c.Err.Set(true)
	if !c.Err.Get() {
		t.Error("Err should be true")
	}
	c.Err.Set(false)
	if c.Err.Get() {
		t.Error("Err should be false after set")
	}
}

func TestCPU_Render_Normal(t *testing.T) {
	t.Parallel()
	c := barapp.NewCPU()
	c.Usage.Set(42.0)
	c.HasUsage.Set(true)
	c.Err.Set(false)

	node := c.Render(nil)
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
	c := barapp.NewCPU()
	c.Err.Set(true)

	node := c.Render(nil)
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
	c := barapp.NewCPU()
	c.Usage.Set(0.0)
	c.HasUsage.Set(false)
	c.Err.Set(false)

	// First poll (no HasUsage) — should show error.
	node := c.Render(nil)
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
	c := barapp.NewCPU()
	// No usage yet → error.
	c.Usage.Set(0)
	c.HasUsage.Set(false)
	c.Err.Set(false)
	node := c.Render(nil)
	if tp := node.Children[1].(*ui.Node).Props.(*ui.TextProps); tp.Content != "ERR" {
		t.Errorf("no usage: %q, want ERR", tp.Content)
	}

	// Now usage becomes available.
	c.Usage.Set(25.0)
	c.HasUsage.Set(true)
	node = c.Render(nil)
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "25%" {
			t.Errorf("after hasUsage: %q, want %q", tp.Content, "25%")
		}
	}
}

// ── Notifications ──

func TestNotifications_RenderHiddenWhenEmpty(t *testing.T) {
	t.Parallel()
	n := barapp.NewNotifications(nil)
	if node := n.Render(nil); node != nil {
		t.Fatalf("empty notifications render = %#v, want nil", node)
	}
}

func TestNotifications_RenderCount(t *testing.T) {
	t.Parallel()
	n := barapp.NewNotifications(nil)
	n.Update(3, 0, false)

	node := n.Render(nil)
	assertVisibleSegment(t, node)
	if node.InstanceKey != "bar:notifications" {
		t.Fatalf("instance key = %q, want bar:notifications", node.InstanceKey)
	}
	textNode := node.Children[1].(*ui.Node)
	if tp := textNode.Props.(*ui.TextProps); tp.Content != "3" {
		t.Fatalf("notification label = %q, want 3", tp.Content)
	}
}

func TestNotifications_ClickLaunchesViewer(t *testing.T) {
	t.Parallel()
	svc := &fakeNotificationService{total: 3}
	n := barapp.NewNotifications(svc)
	n.Update(3, 0, false)

	node := n.Render(nil)
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok || fp.OnClick == nil {
		t.Fatal("expected notification row to have OnClick handler")
	}
	fp.OnClick()
	if svc.launchCount != 1 {
		t.Fatalf("LaunchViewer called %d times, want 1", svc.launchCount)
	}
}

func TestNotifications_UpdateErrorShowsERR(t *testing.T) {
	t.Parallel()
	n := barapp.NewNotifications(nil)
	n.Update(2, 0, false)
	n.Update(0, 0, true)

	node := n.Render(nil)
	assertVisibleSegment(t, node)
	textNode := node.Children[1].(*ui.Node)
	if tp := textNode.Props.(*ui.TextProps); tp.Content != "ERR" {
		t.Fatalf("notification label after error = %q, want ERR", tp.Content)
	}
}

func TestNotifications_ErrorClickLaunchesViewer(t *testing.T) {
	t.Parallel()
	svc := &fakeNotificationService{}
	n := barapp.NewNotifications(svc)
	n.Update(0, 0, true)

	node := n.Render(nil)
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok || fp.OnClick == nil {
		t.Fatal("expected notification error row to have OnClick handler")
	}
	fp.OnClick()
	if svc.launchCount != 1 {
		t.Fatalf("LaunchViewer called %d times, want 1", svc.launchCount)
	}
}

func TestNotifications_UpdateErrorBeforeCountShowsERR(t *testing.T) {
	t.Parallel()
	n := barapp.NewNotifications(nil)
	n.Update(0, 0, true)
	node := n.Render(nil)
	assertVisibleSegment(t, node)
	textNode := node.Children[1].(*ui.Node)
	if tp := textNode.Props.(*ui.TextProps); tp.Content != "ERR" {
		t.Fatalf("notification label after initial error = %q, want ERR", tp.Content)
	}
}

// ── Volume ──

func TestVolume_New(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(nil)
	if v == nil {
		t.Fatal("NewVolume returned nil")
	}
}

func TestVolume_Level(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(nil)
	v.Level.Set(75.0)
	if l := v.Level.Get(); l != 75.0 {
		t.Errorf("Level = %f, want 75.0", l)
	}
}

func TestVolume_Muted(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(nil)
	v.Muted.Set(true)
	if !v.Muted.Get() {
		t.Error("Muted should be true")
	}
}

func TestVolume_HasErr(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(nil)
	v.Err.Set(true)
	if !v.Err.Get() {
		t.Error("HasErr should be true")
	}
}

func TestVolume_Render_Muted(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(nil)
	v.Level.Set(50.0)
	v.Muted.Set(true)
	v.Err.Set(false)

	node := v.Render(nil)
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
	v := barapp.NewVolume(nil)
	v.Err.Set(true)

	node := v.Render(nil)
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
	v := barapp.NewVolume(svc)
	v.Level.Set(50)
	v.Muted.Set(false)
	v.Err.Set(false)

	node := v.Render(nil)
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
	v := barapp.NewVolume(svc)
	v.Level.Set(50)
	v.Muted.Set(false)
	v.Err.Set(false)

	node := v.Render(nil)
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
	v := barapp.NewVolume(nil)
	v.Level.Set(15.0)
	v.Muted.Set(false)
	v.Err.Set(false)

	node := v.Render(nil)
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "15%" {
			t.Errorf("Text content = %q, want %q", tp.Content, "15%")
		}
	}
	// Low volume should use Low icon.
	iconNode := node.Children[0].(*ui.Node)
	if ip, ok := iconNode.Props.(*ui.ImageProps); ok {
		if ip.Source != "volume-low.svg" {
			t.Errorf("icon = %q, want volume-low", ip.Source)
		}
	}
}

func TestVolume_Render_HighVolume(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(nil)
	v.Level.Set(85.0)
	v.Muted.Set(false)
	v.Err.Set(false)

	node := v.Render(nil)
	iconNode := node.Children[0].(*ui.Node)
	if ip, ok := iconNode.Props.(*ui.ImageProps); ok {
		if ip.Source != "volume-high.svg" {
			t.Errorf("icon = %q, want volume-high", ip.Source)
		}
	}
}

func TestVolume_Render_MutedShowsMutedIcon(t *testing.T) {
	t.Parallel()
	v := barapp.NewVolume(nil)
	v.Level.Set(50.0)
	v.Muted.Set(true)
	v.Err.Set(false)

	node := v.Render(nil)
	iconNode := node.Children[0].(*ui.Node)
	if ip, ok := iconNode.Props.(*ui.ImageProps); ok {
		if ip.Source != "volume-muted.svg" {
			t.Errorf("icon = %q, want volume-muted", ip.Source)
		}
	}
}

// ── RAM ──

func TestRAM_New(t *testing.T) {
	t.Parallel()
	r := barapp.NewRAM()
	if r == nil {
		t.Fatal("NewRAM returned nil")
	}
}

func TestRAM_Signals(t *testing.T) {
	t.Parallel()
	r := barapp.NewRAM()
	r.UsedGB.Set(7.2)
	r.TotalGB.Set(15.6)
	r.Percentage.Set(46)
	r.HasMetrics.Set(true)
	r.Err.Set(false)

	if r.UsedGB.Get() != 7.2 {
		t.Error("UsedGB mismatch")
	}
	if r.Percentage.Get() != 46 {
		t.Error("Percentage mismatch")
	}
}

func TestRAM_Render_Normal(t *testing.T) {
	t.Parallel()
	r := barapp.NewRAM()
	r.UsedGB.Set(7.2)
	r.TotalGB.Set(15.6)
	r.Percentage.Set(46)
	r.HasMetrics.Set(true)
	r.Err.Set(false)

	node := r.Render(nil)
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
	r := barapp.NewRAM()
	r.Err.Set(true)

	node := r.Render(nil)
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
	r := barapp.NewRAM()
	r.UsedGB.Set(12.2)
	r.TotalGB.Set(15.6)
	r.Percentage.Set(82)
	r.HasMetrics.Set(true)
	r.Err.Set(false)

	node := r.Render(nil)
	assertVisibleSegment(t, node)
	// At >=80%, should render with blink text (either BlinkOn or BlinkOff state).
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}
}

func TestRAM_Render_BlinkToggles(t *testing.T) {
	r := barapp.NewRAM()
	r.UsedGB.Set(13.0)
	r.TotalGB.Set(15.6)
	r.Percentage.Set(85)
	r.HasMetrics.Set(true)
	r.Err.Set(false)

	// First render — should be one blink state.
	node1 := r.Render(nil)
	text1 := node1.Children[1].(*ui.Node).Props.(*ui.TextProps).Content

	// Second render immediately — blink should NOT toggle (500ms not elapsed).
	node2 := r.Render(nil)
	text2 := node2.Children[1].(*ui.Node).Props.(*ui.TextProps).Content

	if text1 != text2 {
		t.Errorf("blink toggled too quickly: %q -> %q", text1, text2)
	}
}

func TestRAM_Render_BlinkReturnsToNormal(t *testing.T) {
	r := barapp.NewRAM()
	r.UsedGB.Set(13.0)
	r.TotalGB.Set(15.6)
	r.Percentage.Set(85)
	r.HasMetrics.Set(true)
	r.Err.Set(false)

	// Render once in blink state.
	_ = r.Render(nil)

	// Drop below 80%.
	r.Percentage.Set(70)
	node := r.Render(nil)
	textNode := node.Children[1].(*ui.Node)
	if tp := textNode.Props.(*ui.TextProps); tp.Content != "13.0G/15.6G 70%" {
		t.Errorf("expected normal label after blink clears, got %q", tp.Content)
	}
}

func TestRAM_Render_ZeroTotal(t *testing.T) {
	t.Parallel()
	r := barapp.NewRAM()
	r.UsedGB.Set(0)
	r.TotalGB.Set(0)
	r.Percentage.Set(0)
	r.HasMetrics.Set(true)
	r.Err.Set(false)

	node := r.Render(nil)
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
	d := barapp.NewDisk()
	if d == nil {
		t.Fatal("NewDisk returned nil")
	}
}

func TestDisk_Render_Normal(t *testing.T) {
	t.Parallel()
	d := barapp.NewDisk()
	d.UsedGB.Set(120.5)
	d.TotalGB.Set(500.0)
	d.Percentage.Set(24)
	d.HasMetrics.Set(true)
	d.Err.Set(false)

	node := d.Render(nil)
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
	r := barapp.NewRAM()
	r.UsedGB.Set(8.5)
	r.TotalGB.Set(31.2)
	r.Percentage.Set(27)
	r.HasMetrics.Set(true)
	r.Err.Set(false)

	node := r.Render(nil)
	assertMetricLabelFits(t, node, "8.5G/31.2G 27%")
}

func TestDisk_Render_SizesStorageLabelToContent(t *testing.T) {
	t.Parallel()
	d := barapp.NewDisk()
	d.UsedGB.Set(76.7)
	d.TotalGB.Set(91.9)
	d.Percentage.Set(83)
	d.HasMetrics.Set(true)
	d.Err.Set(false)

	node := d.Render(nil)
	assertMetricLabelFits(t, node, "76.7G/91.9G 83%")
}

func TestDisk_Render_Error(t *testing.T) {
	t.Parallel()
	d := barapp.NewDisk()
	d.Err.Set(true)

	node := d.Render(nil)
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "ERR" {
			t.Errorf("Text content = %q, want ERR", tp.Content)
		}
	}
}

func TestDisk_Render_ZeroTotal(t *testing.T) {
	t.Parallel()
	d := barapp.NewDisk()
	d.UsedGB.Set(0)
	d.TotalGB.Set(0)
	d.Percentage.Set(0)
	d.HasMetrics.Set(true)
	d.Err.Set(false)

	node := d.Render(nil)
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
	b := barapp.NewBattery()
	if b == nil {
		t.Fatal("NewBattery returned nil")
	}
}

func TestBattery_Render_Unavailable(t *testing.T) {
	t.Parallel()
	b := barapp.NewBattery()
	b.HasInfo.Set(false)
	b.Err.Set(false)

	node := b.Render(nil)
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "N/A" {
			t.Errorf("Text content = %q, want %q", tp.Content, "N/A")
		}
	}
}

func TestBattery_Render_Full(t *testing.T) {
	t.Parallel()
	b := barapp.NewBattery()
	b.Capacity.Set(100)
	b.Status.Set("Full")
	b.HasInfo.Set(true)
	b.Err.Set(false)

	node := b.Render(nil)
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}
}

func TestBattery_Render_Charging(t *testing.T) {
	t.Parallel()
	b := barapp.NewBattery()
	b.Capacity.Set(75)
	b.Status.Set("Charging")
	b.HasInfo.Set(true)
	b.Err.Set(false)

	node := b.Render(nil)
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}
}

func TestBattery_Render_Warning(t *testing.T) {
	t.Parallel()
	b := barapp.NewBattery()
	b.Capacity.Set(20)
	b.Status.Set("Discharging")
	b.HasInfo.Set(true)
	b.Err.Set(false)

	node := b.Render(nil)
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}
}

func TestBattery_Render_LowBlinkToggles(t *testing.T) {
	b := barapp.NewBattery()
	b.Capacity.Set(5)
	b.Status.Set("Discharging")
	b.HasInfo.Set(true)
	b.Err.Set(false)

	// First render — BlinkOn (dim icon) or BlinkOff (red icon); text remains visible.
	node1 := b.Render(nil)
	children1 := len(node1.Children)

	// Second render immediately — blink should NOT toggle (600ms not elapsed).
	node2 := b.Render(nil)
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
	b := barapp.NewBattery()
	b.Capacity.Set(10)
	b.Status.Set("Discharging")
	b.HasInfo.Set(true)
	b.Err.Set(false)

	// Render once to set blink state, then wait and check.
	_ = b.Render(nil)

	// Capacity stays low, status stays Discharging — should still render low state.
	node := b.Render(nil)
	if node == nil {
		t.Fatal("expected non-nil node for low battery")
	}
}

func TestBattery_Render_Normal(t *testing.T) {
	t.Parallel()
	b := barapp.NewBattery()
	b.Capacity.Set(60)
	b.Status.Set("Discharging")
	b.HasInfo.Set(true)
	b.Err.Set(false)

	node := b.Render(nil)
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
	m := barapp.NewMicrophone(nil)
	if m == nil {
		t.Fatal("NewMicrophone returned nil")
	}
}

func TestMicrophone_Render_Active(t *testing.T) {
	t.Parallel()
	m := barapp.NewMicrophone(nil)
	m.Level.Set(75.0)
	m.Muted.Set(false)
	m.Err.Set(false)

	node := m.Render(nil)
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
	m := barapp.NewMicrophone(nil)
	m.Level.Set(50.0)
	m.Muted.Set(true)
	m.Err.Set(false)

	node := m.Render(nil)
	textNode := node.Children[1].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "50%" {
			t.Errorf("Text content = %q, want %q", tp.Content, "50%")
		}
	}
}

func TestMicrophone_Render_Error(t *testing.T) {
	t.Parallel()
	m := barapp.NewMicrophone(nil)
	m.Err.Set(true)

	node := m.Render(nil)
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
	m := barapp.NewMicrophone(svc)
	m.Level.Set(50)
	m.Muted.Set(false)
	m.Err.Set(false)

	node := m.Render(nil)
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
	m := barapp.NewMicrophone(svc)
	m.Level.Set(50)
	m.Muted.Set(false)
	m.Err.Set(false)

	node := m.Render(nil)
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
	w := barapp.NewWorkspace(nil)
	if w == nil {
		t.Fatal("NewWorkspace returned nil")
	}
}

func TestWorkspace_Render_NotDetected(t *testing.T) {
	t.Parallel()
	w := barapp.NewWorkspace(nil)
	w.WMDetected.Set(false)

	node := w.Render(nil)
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
	w := barapp.NewWorkspace(nil)
	w.WMDetected.Set(true)
	w.Err.Set(true)
	w.ErrTransient.Set(true)

	node := w.Render(nil)
	if node != nil {
		t.Error("expected nil (null_tree) for transient error")
	}
}

func TestWorkspace_Render_WMError(t *testing.T) {
	t.Parallel()
	w := barapp.NewWorkspace(nil)
	w.WMDetected.Set(true)
	w.Err.Set(true)
	w.ErrTransient.Set(false)

	node := w.Render(nil)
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
	w := barapp.NewWorkspace(&fakeWMService{detected: true})
	w.WMDetected.Set(true)
	w.Err.Set(false)
	w.ErrTransient.Set(false)
	w.Dirty.Get() // track dependency

	node := w.Render(nil)
	// Active state with empty workspace list: empty row.
	if node == nil {
		t.Fatal("expected non-nil node for active state (empty)")
	}
	if len(node.Children) != 0 {
		t.Fatalf("expected 0 children for empty workspace list, got %d", len(node.Children))
	}
}

func TestWorkspace_Render_MonitorFilter(t *testing.T) {
	t.Parallel()
	svc := &fakeWMService{
		detected: true,
		workspaces: []appservices.WorkspaceInfo{
			{ID: "1", Name: "1", Focused: true, Output: "eDP-1"},
			{ID: "2", Name: "2", Output: "eDP-1"},
			{ID: "3", Name: "3", Output: "DP-2"},
		},
	}
	w := barapp.NewWorkspace(svc)
	w.WMDetected.Set(true)
	w.Err.Set(false)
	w.ErrTransient.Set(false)
	w.Dirty.Get() // track dependency

	// Prime workspaces via the export_test shim.
	barapp.SetWorkspaces(w, svc.workspaces)

	// First monitor: only eDP-1 workspaces.
	w.SetMonitorFilter("eDP-1")
	node := w.Render(nil)
	if node == nil {
		t.Fatal("expected non-nil node for eDP-1 filter")
	}
	if len(node.Children) != 2 {
		t.Fatalf("eDP-1: expected 2 workspace buttons (1,2), got %d", len(node.Children))
	}

	// Second monitor: only DP-2 workspaces.
	w.SetMonitorFilter("DP-2")
	node = w.Render(nil)
	if node == nil {
		t.Fatal("expected non-nil node for DP-2 filter")
	}
	if len(node.Children) != 1 {
		t.Fatalf("DP-2: expected 1 workspace button (3), got %d", len(node.Children))
	}
	btn := node.Children[0].(*ui.Node)
	if bp, ok := btn.Props.(*ui.ButtonProps); ok {
		if bp.Label != "3" {
			t.Errorf("DP-2 button label = %q, want %q", bp.Label, "3")
		}
	}

	// Back to first: cache must work across filter changes.
	w.SetMonitorFilter("eDP-1")
	node = w.Render(nil)
	if len(node.Children) != 2 {
		t.Fatalf("eDP-1 again: expected 2 workspace buttons, got %d", len(node.Children))
	}
}

// ── DateTime ──

func TestDateTime_New(t *testing.T) {
	t.Parallel()
	d := barapp.NewDateTime()
	if d == nil {
		t.Fatal("NewDateTime returned nil")
	}
}

func TestDateTime_TimeStr(t *testing.T) {
	t.Parallel()
	d := barapp.NewDateTime()
	d.Time.Set("3:45PM")
	if got := d.Time.Get(); got != "3:45PM" {
		t.Errorf("TimeStr = %q, want %q", got, "3:45PM")
	}
}

func TestDateTime_Render(t *testing.T) {
	t.Parallel()
	d := barapp.NewDateTime()
	d.Time.Set("4:20PM")

	node := d.Render(nil)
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

func TestDateTime_ClickInvokesOnOpen(t *testing.T) {
	t.Parallel()
	d := barapp.NewDateTime()
	d.SetMonitorFilter("eDP-1")
	d.Time.Set("4:20PM")

	var gotMonitor string
	barapp.SetDateTimeOnOpen(d, func(monitorID string) { gotMonitor = monitorID })

	node := d.Render(nil)
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok || fp.OnClick == nil {
		t.Fatal("expected datetime row to have OnClick handler")
	}
	fp.OnClick()
	if gotMonitor != "eDP-1" {
		t.Fatalf("onOpen monitor = %q, want %q", gotMonitor, "eDP-1")
	}
}

func TestDateTime_ClickWithoutOnOpenNoOp(t *testing.T) {
	t.Parallel()
	d := barapp.NewDateTime()
	d.Time.Set("4:20PM")

	node := d.Render(nil)
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok || fp.OnClick == nil {
		t.Fatal("expected datetime row to have OnClick handler")
	}
	// Must not panic when onOpen is unset.
	fp.OnClick()
}

func TestApp_DatepickerSurfaceLifecycle(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := bar.Mount(ctx); err != nil {
		t.Fatalf("Mount: %v", err)
	}

	// Initially only the default bar surface exists.
	if got := bar.SurfaceIDs(); len(got) != 1 || got[0] != "default" {
		t.Fatalf("initial SurfaceIDs = %v, want [default]", got)
	}

	// Simulate a datetime click: App.New wires DateTime.onOpen -> openDatePicker.
	bar.DateTime.SetMonitorFilter("default")
	bar.DateTime.Time.Set("4:20PM")
	node := bar.DateTime.Render(nil)
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok || fp.OnClick == nil {
		t.Fatal("expected datetime row to have OnClick handler")
	}
	fp.OnClick()

	// Datepicker surface is now exposed.
	if !containsDatepickerSurface(bar.SurfaceIDs()) {
		t.Fatalf("SurfaceIDs after open = %v, want datepicker", bar.SurfaceIDs())
	}
	if bar.SurfacePlacement("datepicker") != core.PlaceFloatingBottomRight {
		t.Fatalf("datepicker placement = %v, want PlaceFloatingBottomRight", bar.SurfacePlacement("datepicker"))
	}
	if w, h := bar.SurfaceSize("datepicker"); w != "728px" || h != "548px" {
		t.Fatalf("datepicker size = (%q,%q), want (728px,548px)", w, h)
	}

	// Backdrop click on the popup surface requests close.
	root := bar.RenderSurface("datepicker", flex.Rect{Width: 728, Height: 548})
	rootFP, ok := root.Props.(*ui.FlexProps)
	if !ok || rootFP.OnClick == nil {
		t.Fatal("expected popup backdrop OnClick handler")
	}
	rootFP.OnClick()

	if containsDatepickerSurface(bar.SurfaceIDs()) {
		t.Fatalf("SurfaceIDs after close = %v, want datepicker gone", bar.SurfaceIDs())
	}
}

func TestApp_DatepickerClickUsesClickedMonitorAfterOtherSurfaceRender(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{
		MonitorService: newFakeMonitorService(
			appservices.MonitorInfo{ID: "eDP-1", X: 0, Y: 0, W: 1920, H: 1080, Primary: true},
			appservices.MonitorInfo{ID: "HDMI-1", X: 1920, Y: 0, W: 2560, H: 1440, Primary: false},
		),
	})

	hdmiTree, _, err := ui.ConvertWithMountScope(
		bar.RenderSurface("HDMI-1", flex.Rect{Width: 2560, Height: 36}),
		context.Background(),
		nil,
		nil,
		ui.NewMountScope(),
	)
	if err != nil {
		t.Fatalf("convert HDMI-1 surface: %v", err)
	}
	_ = bar.RenderSurface("eDP-1", flex.Rect{Width: 1920, Height: 36})

	clickDateTimeInTree(t, hdmiTree)

	if !containsDatepickerSurface(bar.SurfaceIDs()) {
		t.Fatalf("SurfaceIDs after HDMI-1 click = %v, want datepicker", bar.SurfaceIDs())
	}
	x, y, w, h := bar.SurfaceGeometry("datepicker")
	if x != 1920 || y != 0 || w != 2560 || h != 1440 {
		t.Fatalf("datepicker geometry after HDMI-1 click = (%d,%d,%d,%d), want (1920,0,2560,1440)", x, y, w, h)
	}
}

func TestApp_DatepickerClickUsesFreshDateTimeCacheForEachMonitor(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{
		MonitorService: newFakeMonitorService(
			appservices.MonitorInfo{ID: "eDP-1", X: 0, Y: 0, W: 1920, H: 1080, Primary: true},
			appservices.MonitorInfo{ID: "HDMI-1", X: 1920, Y: 0, W: 2560, H: 1440, Primary: false},
		),
	})
	scope := ui.NewMountScope()

	_, _, err := ui.ConvertWithMountScope(
		bar.RenderSurface("HDMI-1", flex.Rect{Width: 2560, Height: 36}),
		context.Background(),
		nil,
		nil,
		scope,
	)
	if err != nil {
		t.Fatalf("convert HDMI-1 surface: %v", err)
	}
	edpTree, _, err := ui.ConvertWithMountScope(
		bar.RenderSurface("eDP-1", flex.Rect{Width: 1920, Height: 36}),
		context.Background(),
		nil,
		nil,
		scope,
	)
	if err != nil {
		t.Fatalf("convert eDP-1 surface: %v", err)
	}

	clickDateTimeInTree(t, edpTree)

	if !containsDatepickerSurface(bar.SurfaceIDs()) {
		t.Fatalf("SurfaceIDs after eDP-1 click = %v, want datepicker", bar.SurfaceIDs())
	}
	x, y, w, h := bar.SurfaceGeometry("datepicker")
	if x != 0 || y != 0 || w != 1920 || h != 1080 {
		t.Fatalf("datepicker geometry after eDP-1 click = (%d,%d,%d,%d), want (0,0,1920,1080)", x, y, w, h)
	}
}

func TestApp_DatepickerSecondDateTimeClickCloses(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{})
	bar.DateTime.SetMonitorFilter("default")
	bar.DateTime.Time.Set("4:20PM")
	node := bar.DateTime.Render(nil)
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok || fp.OnClick == nil {
		t.Fatal("expected datetime row to have OnClick handler")
	}

	fp.OnClick()
	if !containsDatepickerSurface(bar.SurfaceIDs()) {
		t.Fatalf("SurfaceIDs after first click = %v, want datepicker", bar.SurfaceIDs())
	}

	fp.OnClick()
	if containsDatepickerSurface(bar.SurfaceIDs()) {
		t.Fatalf("SurfaceIDs after second click = %v, want datepicker gone", bar.SurfaceIDs())
	}
}

func clickDateTimeInTree(t *testing.T, tree render.RenderTree) {
	t.Helper()
	dt := findRenderNode(&tree.Root, render.InstanceKey("bar:datetime"))
	if dt == nil {
		t.Fatal("datetime node not found")
	}
	clickID, ok := dt.EventActions["click"]
	if !ok {
		t.Fatal("expected datetime row to have click action")
	}
	click, ok := tree.HandlerMap[clickID]
	if !ok {
		t.Fatalf("click handler %q not found", clickID)
	}
	click(nil)
}

func containsDatepickerSurface(ids []string) bool {
	for _, id := range ids {
		if id == "datepicker" {
			return true
		}
	}
	return false
}

// ── Traybar ──

func TestTrayBar_RenderActiveIconReservesNativeWindowSpace(t *testing.T) {
	t.Parallel()
	tray := barapp.NewTrayBar(&fakeTrayService{
		state: core.TrayStateActive,
		icons: []core.TrayIcon{{Name: "demo", Width: 16, Height: 16}},
	})
	tray.State.Set(core.TrayStateActive)
	tray.Count.Set(1)

	node := tray.Render(nil)
	assertVisibleSegment(t, node)
	if len(node.Children) != 0 {
		t.Fatalf("tray children = %d, want 0; native XEmbed windows render themselves", len(node.Children))
	}
	if node.Item.Width != 16 {
		t.Fatalf("tray reserved width = %v, want 16", node.Item.Width)
	}
}

func TestTrayBar_RenderNoIconsHidden(t *testing.T) {
	t.Parallel()
	tray := barapp.NewTrayBar(&fakeTrayService{state: core.TrayStateNoIcons})
	tray.State.Set(core.TrayStateNoIcons)

	if node := tray.Render(nil); node != nil {
		t.Fatalf("no-icons tray render = %#v, want nil", node)
	}
}

func TestAppCloseStopsTrayHostBeforeExit(t *testing.T) {
	host := &fakeTrayHost{}
	bar, err := barapp.New(barapp.Config{TrayHost: host})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := bar.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if host.stopCount != 1 {
		t.Fatalf("tray host Stop calls = %d, want 1", host.stopCount)
	}
}

// ── Bar ──

func TestBar_New(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{
		CPUService:    &fakeCPUService{usage: 50},
		VolumeService: &fakeVolumeService{level: 75, muted: false},
		ClockService:  &fakeClockService{time: "12:00PM"},
	})
	if bar == nil {
		t.Fatal("New returned nil")
	}
}

func TestBar_DefaultSize(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{})
	w, h := bar.DefaultSize()
	if w != "100%" || h != "36px" {
		t.Errorf("DefaultSize = (%q, %q), want (%q, %q)", w, h, "100%", "36px")
	}
}

func TestBar_ComponentAccessors(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{})
	if c := bar.CPU; c == nil {
		t.Error("CPU returned nil")
	}
	if v := bar.Volume; v == nil {
		t.Error("Volume returned nil")
	}
	if d := bar.DateTime; d == nil {
		t.Error("DateTime returned nil")
	}
	if r := bar.RAM; r == nil {
		t.Error("RAM returned nil")
	}
	if d := bar.Disk; d == nil {
		t.Error("Disk returned nil")
	}
	if b := bar.Battery; b == nil {
		t.Error("Battery returned nil")
	}
	if n := bar.Notifications; n == nil {
		t.Error("Notifications returned nil")
	}
	if m := bar.Microphone; m == nil {
		t.Error("Microphone returned nil")
	}
	if w := bar.Workspace; w == nil {
		t.Error("Workspace returned nil")
	}
}

func TestBar_NodeIdentity(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{})
	if id := bar.NodeIdentity(); id != "bar" {
		t.Errorf("NodeIdentity = %q, want %q", id, "bar")
	}
}

func TestBar_Render(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{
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
	bar.CPU.Usage.Set(42)
	bar.CPU.HasUsage.Set(true)
	bar.CPU.Err.Set(false)

	bar.RAM.UsedGB.Set(7.2)
	bar.RAM.TotalGB.Set(15.6)
	bar.RAM.Percentage.Set(46)
	bar.RAM.HasMetrics.Set(true)
	bar.RAM.Err.Set(false)

	bar.Disk.UsedGB.Set(120.5)
	bar.Disk.TotalGB.Set(500.0)
	bar.Disk.Percentage.Set(24)
	bar.Disk.HasMetrics.Set(true)
	bar.Disk.Err.Set(false)

	bar.Battery.Capacity.Set(85)
	bar.Battery.Status.Set("Discharging")
	bar.Battery.HasInfo.Set(true)
	bar.Battery.Err.Set(false)

	bar.Volume.Level.Set(50)
	bar.Volume.Muted.Set(false)
	bar.Volume.Err.Set(false)

	bar.Microphone.Level.Set(30)
	bar.Microphone.Muted.Set(false)
	bar.Microphone.Err.Set(false)

	bar.Workspace.WMDetected.Set(true)
	bar.Workspace.Err.Set(false)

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

func TestBar_RenderPlacesNotificationsAfterCPU(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{
		NotificationService: &fakeNotificationService{total: 4},
	})
	setupAllSignals(bar)

	node := bar.Render(flex.Rect{Width: 1200, Height: 32})
	rightRow := node.Children[1].(*ui.Node)
	metricsRow := rightRow.Children[0].(*ui.Node)
	if len(metricsRow.Children) != 8 {
		t.Fatalf("metrics children = %d, want 8", len(metricsRow.Children))
	}
	notifications, ok := metricsRow.Children[1].(*ui.Node)
	if !ok {
		t.Fatalf("metrics child 1 = %T, want notification node", metricsRow.Children[1])
	}
	if notifications.InstanceKey != "bar:notifications" {
		t.Fatalf("metrics child 1 key = %q, want bar:notifications", notifications.InstanceKey)
	}
}

func TestMetricSegment_RenderLayoutAppliesPaddingAndGap(t *testing.T) {
	t.Parallel()
	cpu := barapp.NewCPU()
	cpu.Usage.Set(42)
	cpu.HasUsage.Set(true)
	ram := barapp.NewRAM()
	ram.UsedGB.Set(7.2)
	ram.TotalGB.Set(15.6)
	ram.Percentage.Set(46)
	ram.HasMetrics.Set(true)

	root := ui.Row([]ui.Option{
		ui.AlignItems(flex.AlignItemsCenter),
		ui.Gap(6),
	},
		cpu.Render(nil),
		ram.Render(nil),
	)

	vp := flex.Rect{Width: 1200, Height: 32}
	tree, _ := ui.Convert(root, context.Background(), nil, nil)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	byKey := make(map[string]flex.Rect, len(positioned))
	for _, pn := range positioned {
		if pn.Node.InstanceKey != "" {
			byKey[string(pn.Node.InstanceKey)] = pn.Rect
		}
	}

	cpuRect := byKey["bar:cpu"]
	cpuIcon := byKey["bar:cpu-icon"]
	cpuText := byKey["bar:cpu:1"]
	ramRect := byKey["bar:ram"]
	if cpuRect.Width == 0 || cpuIcon.Width == 0 || cpuText.Width == 0 || ramRect.Width == 0 {
		t.Fatalf("missing positioned bar nodes: cpu=%+v icon=%+v text=%+v ram=%+v", cpuRect, cpuIcon, cpuText, ramRect)
	}
	if got := cpuIcon.X - cpuRect.X; got != 10 {
		t.Fatalf("cpu left padding = %.0f, want 10", got)
	}
	if got := cpuText.X - (cpuIcon.X + cpuIcon.Width); got != 8 {
		t.Fatalf("cpu icon/text gap = %.0f, want 8", got)
	}
	if got := (cpuRect.X + cpuRect.Width) - (cpuText.X + cpuText.Width); got != 10 {
		t.Fatalf("cpu right padding = %.0f, want 10", got)
	}
	if got := ramRect.X - (cpuRect.X + cpuRect.Width); got != 6 {
		t.Fatalf("segment gap = %.0f, want 6", got)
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
}

func assertVisibleSegment(t *testing.T, node *ui.Node) {
	t.Helper()
	if node.Kind != ui.KindRow {
		t.Errorf("expected visible segment KindRow, got %v", node.Kind)
	}
	if node.Item == nil {
		t.Fatal("visible segment has no flex item sizing")
	}
	if node.Item.Height <= 0 {
		t.Fatalf("visible segment height = %v, want positive", node.Item.Height)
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

type fakeTrayService struct {
	state core.TrayState
	icons []core.TrayIcon
}

func (f *fakeTrayService) State() core.TrayState  { return f.state }
func (f *fakeTrayService) Icons() []core.TrayIcon { return f.icons }
func (f *fakeTrayService) Count() int             { return len(f.icons) }

type fakeTrayHost struct {
	startCount int
	stopCount  int
}

func (f *fakeTrayHost) Start(uintptr) error {
	f.startCount++
	return nil
}

func (f *fakeTrayHost) Stop() error {
	f.stopCount++
	return nil
}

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

type fakeNotificationService struct {
	total       int
	critical    int
	err         error
	launchCount int
}

func (f *fakeNotificationService) Count() (int, int, error) {
	return f.total, f.critical, f.err
}

func (f *fakeNotificationService) LaunchViewer() error {
	f.launchCount++
	return nil
}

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
	workspaces  []appservices.WorkspaceInfo
	switchCalls []string
}

func (f *fakeWMService) Detect() bool { return f.detected }
func (f *fakeWMService) GetWorkspaces() ([]appservices.WorkspaceInfo, error) {
	if f.workspaces == nil {
		return nil, nil
	}
	return f.workspaces, nil
}
func (f *fakeWMService) SwitchWorkspace(id string) error {
	f.switchCalls = append(f.switchCalls, id)
	return nil
}

// ── fakeMonitorService ──

type fakeMonitorService struct {
	monitors []appservices.MonitorInfo
	changeCh chan struct{}
}

func (f *fakeMonitorService) Monitors() ([]appservices.MonitorInfo, error) {
	return f.monitors, nil
}

func (f *fakeMonitorService) OnChange() <-chan struct{} {
	return f.changeCh
}

func (f *fakeMonitorService) notifyChange() {
	select {
	case f.changeCh <- struct{}{}:
	default:
	}
}

func newFakeMonitorService(monitors ...appservices.MonitorInfo) *fakeMonitorService {
	return &fakeMonitorService{
		monitors: monitors,
		changeCh: make(chan struct{}, 1),
	}
}

// ── MultiSurfaceApp unit tests ──

func TestApp_SurfaceIDs_NoMonitorService(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{})
	ids := bar.SurfaceIDs()
	if len(ids) != 1 || ids[0] != "default" {
		t.Fatalf("SurfaceIDs = %v, want [default]", ids)
	}
}

func TestApp_SurfaceIDs_SingleMonitor(t *testing.T) {
	t.Parallel()
	mon := newFakeMonitorService(appservices.MonitorInfo{ID: "eDP-1", W: 1920, H: 1080, Primary: true})
	bar := newTestBar(t, barapp.Config{MonitorService: mon})
	ids := bar.SurfaceIDs()
	if len(ids) != 1 || ids[0] != "eDP-1" {
		t.Fatalf("SurfaceIDs = %v, want [eDP-1]", ids)
	}
}

func TestApp_SurfaceIDs_MultipleMonitors(t *testing.T) {
	t.Parallel()
	mon := newFakeMonitorService(
		appservices.MonitorInfo{ID: "eDP-1", W: 1920, H: 1080, Primary: true},
		appservices.MonitorInfo{ID: "HDMI-1", W: 2560, H: 1440, Primary: false},
	)
	bar := newTestBar(t, barapp.Config{MonitorService: mon})
	ids := bar.SurfaceIDs()
	if len(ids) != 2 {
		t.Fatalf("SurfaceIDs len = %d, want 2", len(ids))
	}
	if ids[0] != "eDP-1" || ids[1] != "HDMI-1" {
		t.Fatalf("SurfaceIDs = %v, want [eDP-1 HDMI-1]", ids)
	}
}

func TestApp_SurfaceIDs_DrainChange(t *testing.T) {
	mon := newFakeMonitorService(
		appservices.MonitorInfo{ID: "eDP-1", Primary: true},
	)
	bar := newTestBar(t, barapp.Config{MonitorService: mon})

	ids := bar.SurfaceIDs()
	if len(ids) != 1 {
		t.Fatalf("initial SurfaceIDs = %v, want 1", ids)
	}

	mon.monitors = append(mon.monitors, appservices.MonitorInfo{ID: "HDMI-1"})
	mon.notifyChange()

	ids = bar.SurfaceIDs()
	if len(ids) != 2 {
		t.Fatalf("after change SurfaceIDs = %v, want 2", ids)
	}
}

func TestApp_SurfacePlacement(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{})
	p := bar.SurfacePlacement("any")
	if p != core.PlaceBarBottomLeft {
		t.Errorf("SurfacePlacement = %v, want PlaceBarBottomLeft", p)
	}
}

func TestApp_SurfaceSize(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{})
	w, h := bar.SurfaceSize("any")
	if w != "100%" || h != "36px" {
		t.Errorf("SurfaceSize = (%q, %q), want (100%%, 36px)", w, h)
	}
}

func TestApp_SurfaceGeometry(t *testing.T) {
	t.Parallel()
	mon := newFakeMonitorService(
		appservices.MonitorInfo{ID: "eDP-1", X: 0, Y: 0, W: 1920, H: 1080},
	)
	bar := newTestBar(t, barapp.Config{MonitorService: mon})
	x, y, w, h := bar.SurfaceGeometry("eDP-1")
	if x != 0 || y != 0 || w != 1920 || h != 1080 {
		t.Errorf("SurfaceGeometry = (%d,%d,%d,%d), want (0,0,1920,1080)", x, y, w, h)
	}
}

func TestApp_SurfaceGeometry_Unknown(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{})
	x, y, w, h := bar.SurfaceGeometry("unknown")
	if w != 1920 || h != 1080 {
		t.Errorf("SurfaceGeometry for unknown = (%d,%d,%d,%d), want fallback (0,0,1920,1080)", x, y, w, h)
	}
}

func TestApp_SurfaceCloseOnOutsideClick(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{})
	if !bar.SurfaceCloseOnOutsideClick("datepicker") {
		t.Fatal("datepicker surface must close on outside click")
	}
	if bar.SurfaceCloseOnOutsideClick("default") {
		t.Fatal("bar surface must not close on outside click")
	}
}

func TestApp_RenderSurface_PrimaryIncludesTrayBar(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "12:00"},
		WMService:      &fakeWMService{detected: true},
		TrayService:    &fakeTrayService{state: core.TrayStateActive, icons: []core.TrayIcon{{Name: "t", Width: 16, Height: 16}}},
		MonitorService: newFakeMonitorService(appservices.MonitorInfo{ID: "eDP-1", Primary: true}),
	})
	setupAllSignals(bar)
	bar.TrayBar.State.Set(core.TrayStateActive)
	bar.TrayBar.Count.Set(1)

	node := bar.RenderSurface("eDP-1", flex.Rect{Width: 1920, Height: 36})
	if node == nil {
		t.Fatal("RenderSurface returned nil")
	}
	rightRow, ok := node.Children[1].(*ui.Node)
	if !ok {
		t.Fatalf("right child is %T, want *ui.Node", node.Children[1])
	}
	if len(rightRow.Children) != 2 {
		t.Fatalf("primary right zone children = %d, want 2 (metrics + traybar)", len(rightRow.Children))
	}
}

func TestApp_RenderSurface_NonPrimaryExcludesTrayBar(t *testing.T) {
	t.Parallel()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "12:00"},
		WMService:      &fakeWMService{detected: true},
		TrayService:    &fakeTrayService{state: core.TrayStateActive, icons: []core.TrayIcon{{Name: "t", Width: 16, Height: 16}}},
		MonitorService: newFakeMonitorService(appservices.MonitorInfo{ID: "HDMI-1", Primary: false}),
	})
	setupAllSignals(bar)
	bar.TrayBar.State.Set(core.TrayStateActive)
	bar.TrayBar.Count.Set(1)

	node := bar.RenderSurface("HDMI-1", flex.Rect{Width: 2560, Height: 36})
	if node == nil {
		t.Fatal("RenderSurface returned nil")
	}
	rightRow, ok := node.Children[1].(*ui.Node)
	if !ok {
		t.Fatalf("right child is %T, want *ui.Node", node.Children[1])
	}
	if len(rightRow.Children) != 1 {
		t.Fatalf("non-primary right zone children = %d, want 1 (metrics only)", len(rightRow.Children))
	}
}

// ── Benchmarks ──

func BenchmarkTrayBarRenderActive(b *testing.B) {
	tray := barapp.NewTrayBar(&fakeTrayService{
		state: core.TrayStateActive,
		icons: []core.TrayIcon{{Name: "test", Width: 16, Height: 16}},
	})
	tray.State.Set(core.TrayStateActive)
	tray.Count.Set(1)

	b.ResetTimer()
	for b.Loop() {
		tray.Render(nil)
	}
}

func BenchmarkTrayBarRenderNoIcons(b *testing.B) {
	tray := barapp.NewTrayBar(&fakeTrayService{
		state: core.TrayStateNoIcons,
	})
	tray.State.Set(core.TrayStateNoIcons)

	b.ResetTimer()
	for b.Loop() {
		tray.Render(nil)
	}
}

func BenchmarkTrayBarRenderUnavailable(b *testing.B) {
	tray := barapp.NewTrayBar(&fakeTrayService{
		state: core.TrayStateUnavailable,
	})
	tray.State.Set(core.TrayStateUnavailable)

	b.ResetTimer()
	for b.Loop() {
		tray.Render(nil)
	}
}
