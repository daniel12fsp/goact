package app_test

import (
	"context"
	"testing"

	barapp "toolkit/apps/bar/app"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/ui"
)

func TestBarMetricComponentsDSLApplyPadding(t *testing.T) {
	wantPadding := [4]float64{0, 10, 0, 10}

	cpu := barapp.NewCPU(nil, barapp.DefaultCPUPollInterval)
	cpu.Usage.Set(42)
	cpu.HasUsage.Set(true)

	ram := barapp.NewRAM(nil, barapp.DefaultRAMPollInterval)
	ram.UsedGB.Set(4.1)
	ram.TotalGB.Set(31.2)
	ram.Percentage.Set(13)
	ram.HasMetrics.Set(true)

	disk := barapp.NewDisk(nil, barapp.DefaultDiskMountPoint, barapp.DefaultDiskPollInterval)
	disk.UsedGB.Set(76.5)
	disk.TotalGB.Set(91.9)
	disk.Percentage.Set(83)
	disk.HasMetrics.Set(true)

	battery := barapp.NewBattery(nil, barapp.DefaultBatteryPollInterval)
	battery.Capacity.Set(97)
	battery.Status.Set("Discharging")
	battery.HasInfo.Set(true)

	volume := barapp.NewVolume(nil, barapp.DefaultVolumePollInterval)
	volume.Level.Set(100)

	mic := barapp.NewMicrophone(nil, barapp.DefaultMicPollInterval)
	mic.Level.Set(100)

	datetime := barapp.NewDateTime(nil, barapp.DefaultClockTickInterval)
	datetime.Time.Set("2026-06-14 07:17:36")

	cases := []struct {
		name      string
		node      *ui.Node
		textIndex int
	}{
		{name: "cpu", node: cpu.Render(nil), textIndex: 1},
		{name: "ram", node: ram.Render(nil), textIndex: 1},
		{name: "disk", node: disk.Render(nil), textIndex: 1},
		{name: "battery", node: battery.Render(nil), textIndex: 1},
		{name: "volume", node: volume.Render(nil), textIndex: 1},
		{name: "microphone", node: mic.Render(nil), textIndex: 1},
		{name: "datetime", node: datetime.Render(nil), textIndex: 0},
	}

	textPadding := [4]float64{0, 3, 0, 3}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertDSLNodePadding(t, tc.node, wantPadding)
			assertDSLTextPadding(t, tc.node, tc.textIndex, textPadding)
		})
	}
}

func TestBarRenderConvertedComponentsKeepPaddingMetadata(t *testing.T) {
	wantPadding := [4]float64{0, 10, 0, 10}
	bar := newTestBar(t, barapp.Config{})
	setBarReadyState(bar)

	tree, _, err := ui.ConvertWithMountScope(
		bar.Render(flex.Rect{Width: 1200, Height: 32}),
		context.Background(),
		nil,
		nil,
		ui.NewMountScope(),
	)
	if err != nil {
		t.Fatalf("ConvertWithMountScope: %v", err)
	}

	for _, key := range []render.InstanceKey{
		"bar:cpu",
		"bar:ram",
		"bar:disk",
		"bar:battery",
		"bar:volume",
		"bar:mic",
		"bar:datetime",
	} {
		node := findRenderNode(&tree.Root, key)
		if node == nil {
			t.Fatalf("render node %q not found", key)
		}
		if got := flex.ContainerFor(node).Padding; got != wantPadding {
			t.Fatalf("%s converted padding = %v, want %v", key, got, wantPadding)
		}
	}
}

func setBarReadyState(bar *barapp.App) {
	bar.Workspace.WMDetected.Set(true)
	bar.Workspace.Err.Set(false)

	bar.CPU.Usage.Set(42)
	bar.CPU.HasUsage.Set(true)
	bar.CPU.Err.Set(false)

	bar.RAM.UsedGB.Set(4.1)
	bar.RAM.TotalGB.Set(31.2)
	bar.RAM.Percentage.Set(13)
	bar.RAM.HasMetrics.Set(true)
	bar.RAM.Err.Set(false)

	bar.Disk.UsedGB.Set(76.5)
	bar.Disk.TotalGB.Set(91.9)
	bar.Disk.Percentage.Set(83)
	bar.Disk.HasMetrics.Set(true)
	bar.Disk.Err.Set(false)

	bar.Battery.Capacity.Set(97)
	bar.Battery.Status.Set("Discharging")
	bar.Battery.HasInfo.Set(true)
	bar.Battery.Err.Set(false)

	bar.Volume.Level.Set(100)
	bar.Volume.Muted.Set(false)
	bar.Volume.Err.Set(false)

	bar.Microphone.Level.Set(100)
	bar.Microphone.Muted.Set(false)
	bar.Microphone.Err.Set(false)

	bar.DateTime.Time.Set("2026-06-14 07:17:36")
}

func assertDSLNodePadding(t *testing.T, node *ui.Node, want [4]float64) {
	t.Helper()
	if node == nil {
		t.Fatal("node is nil")
	}
	props, ok := node.Props.(*ui.FlexProps)
	if !ok {
		t.Fatalf("node props = %T, want *ui.FlexProps", node.Props)
	}
	if got := props.Style.Padding; got != want {
		t.Fatalf("node style padding = %v, want %v", got, want)
	}
}

func assertDSLTextPadding(t *testing.T, node *ui.Node, childIndex int, want [4]float64) {
	t.Helper()
	if childIndex < 0 || childIndex >= len(node.Children) {
		t.Fatalf("text child index %d out of range for %d children", childIndex, len(node.Children))
	}
	child, ok := node.Children[childIndex].(*ui.Node)
	if !ok {
		t.Fatalf("child %d = %T, want *ui.Node", childIndex, node.Children[childIndex])
	}
	props, ok := child.Props.(*ui.TextProps)
	if !ok {
		t.Fatalf("child %d props = %T, want *ui.TextProps", childIndex, child.Props)
	}
	if got := props.Style.Padding; got != want {
		t.Fatalf("text style padding = %v, want %v", got, want)
	}
}

func findRenderNode(node *render.RenderNode, key render.InstanceKey) *render.RenderNode {
	if node == nil {
		return nil
	}
	if node.InstanceKey == key {
		return node
	}
	for i := range node.Children {
		if found := findRenderNode(&node.Children[i], key); found != nil {
			return found
		}
	}
	return nil
}
