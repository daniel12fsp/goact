package app

import (
	"errors"
	"sort"
	"strings"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/dsl"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/testkit"

	hbar "toolkit/headless/bar"
)

// normalizeRenderNode produces a deterministic, normalized string
// representation of a RenderNode tree. Actions are sorted by key,
// children are walked depth-first. No trailing newline.
// NOTE: style descriptors are stored via dsl.StyleFor on original pointers,
// so they are NOT visible on tree copies. Style assertions are done separately.
func normalizeRenderNode(n *render.RenderNode, indent string) string {
	if n == nil {
		return indent + "<nil>"
	}
	var b strings.Builder
	b.WriteString(indent + kindName(n.Kind))

	// Actions sorted by key.
	if len(n.Actions) > 0 {
		keys := make([]string, 0, len(n.Actions))
		for k := range n.Actions {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteByte('[')
		for i, k := range keys {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(k)
			b.WriteByte(':')
			b.WriteString(string(n.Actions[k]))
		}
		b.WriteByte(']')
	} else {
		b.WriteString("[]")
	}

	// Flex container metadata.
	c := flex.ContainerFor(n)
	if c.Direction != 0 || c.JustifyContent != 0 || c.AlignItems != 0 || c.Gap != 0 {
		b.WriteString(" flex{")
		b.WriteString("dir:")
		b.WriteString(dirName(c.Direction))
		if c.JustifyContent != 0 {
			b.WriteString(",justify:")
			b.WriteString(justifyName(c.JustifyContent))
		}
		b.WriteString("}")
	}

	// Children: each on its own line with increased indent.
	for _, c := range n.Children {
		b.WriteString("\n")
		b.WriteString(normalizeRenderNode(&c, indent+"  "))
	}

	return b.String()
}

func kindName(k render.Kind) string {
	switch k {
	case render.KindView:
		return "View"
	case render.KindText:
		return "Text"
	case render.KindImage:
		return "Image"
	case render.KindStack:
		return "Stack"
	case flex.KindRow:
		return "Row"
	case flex.KindCol:
		return "Col"
	case dsl.KindButton:
		return "Button"
	case dsl.KindInputField:
		return "InputField"
	case dsl.KindRect:
		return "Rect"
	case dsl.KindSeparator:
		return "Separator"
	case dsl.KindSpacer:
		return "Spacer"
	default:
		return "Unknown"
	}
}

func dirName(d flex.Direction) string {
	switch d {
	case flex.DirectionRow:
		return "row"
	case flex.DirectionColumn:
		return "column"
	case flex.DirectionRowReverse:
		return "row-reverse"
	case flex.DirectionColumnReverse:
		return "column-reverse"
	default:
		return "unknown"
	}
}

func justifyName(j flex.Justify) string {
	switch j {
	case flex.JustifyFlexStart:
		return "flex-start"
	case flex.JustifyFlexEnd:
		return "flex-end"
	case flex.JustifyCenter:
		return "center"
	case flex.JustifySpaceBetween:
		return "space-between"
	case flex.JustifySpaceAround:
		return "space-around"
	case flex.JustifySpaceEvenly:
		return "space-evenly"
	default:
		return "unknown"
	}
}

// ──────────────────────────────────────────────
// Golden: Bar full render tree (nominal state)
// ──────────────────────────────────────────────

func TestBar_GoldenRenderTree(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)

	rt := core.NewRuntime(clk, 0)
	bar := NewBar(cpuSvc, volSvc, clkSvc, rt)

	// Nominal state: CPU 42%, volume 75% unmuted, clock at 10:00AM.
	cpuSvc.SetCPU(42.0)
	volSvc.SetVolume(75.0)
	volSvc.SetMuted(false)

	bar.Poll()
	node := bar.Render()
	golden := normalizeRenderNode(node, "")

	expected := `Row[] flex{dir:row,justify:space-between}
  Row[] flex{dir:row}
    View[]
      Image[source:assets/icons/cpu.svg]
      Text[content:42%]
    View[click:volume:toggle,scroll-down:volume:scroll-5,scroll-up:volume:scroll+5]
      Image[source:assets/icons/volume-high.svg]
      Text[content:75%]
    View[]
      Text[content:10:00AM]`

	if golden != expected {
		t.Errorf("golden render tree mismatch:\ngot:\n%q\nwant:\n%q", golden, expected)
	}
}

// ──────────────────────────────────────────────
// Golden: Bar with CPU error
// ──────────────────────────────────────────────

func TestBar_GoldenCPUError(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 15, 30, 0, 0, time.UTC))
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)

	rt := core.NewRuntime(clk, 0)
	bar := NewBar(cpuSvc, volSvc, clkSvc, rt)

	// CPU error state.
	cpuSvc.SetError(errors.New("poll failure"))
	volSvc.SetVolume(50.0)
	volSvc.SetMuted(false)

	bar.Poll()
	node := bar.Render()
	golden := normalizeRenderNode(node, "")

	// CPU should show "ERR", volume should be normal 50%.
	expected := `Row[] flex{dir:row,justify:space-between}
  Row[] flex{dir:row}
    View[]
      Image[source:assets/icons/cpu.svg]
      Text[content:ERR]
    View[click:volume:toggle,scroll-down:volume:scroll-5,scroll-up:volume:scroll+5]
      Image[source:assets/icons/volume-medium.svg]
      Text[content:50%]
    View[]
      Text[content:3:30PM]`

	if golden != expected {
		t.Errorf("golden CPU error mismatch:\ngot:\n%q\nwant:\n%q", golden, expected)
	}
}

// ──────────────────────────────────────────────
// Golden: Bar with muted volume
// ──────────────────────────────────────────────

func TestBar_GoldenMutedVolume(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 20, 15, 0, 0, time.UTC))
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)

	rt := core.NewRuntime(clk, 0)
	bar := NewBar(cpuSvc, volSvc, clkSvc, rt)

	// Muted volume state.
	cpuSvc.SetCPU(10.0)
	volSvc.SetVolume(60.0)
	volSvc.SetMuted(true)

	bar.Poll()
	node := bar.Render()
	golden := normalizeRenderNode(node, "")

	// Volume should show muted icon.
	expected := `Row[] flex{dir:row,justify:space-between}
  Row[] flex{dir:row}
    View[]
      Image[source:assets/icons/cpu.svg]
      Text[content:10%]
    View[click:volume:toggle,scroll-down:volume:scroll-5,scroll-up:volume:scroll+5]
      Image[source:assets/icons/volume-muted.svg]
      Text[content:60%]
    View[]
      Text[content:8:15PM]`

	if golden != expected {
		t.Errorf("golden muted volume mismatch:\ngot:\n%q\nwant:\n%q", golden, expected)
	}
}

// ──────────────────────────────────────────────
// Targeted assertions: text, actions, colors, border, background, order
// ──────────────────────────────────────────────

func TestBar_GoldenAssertions(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 12, 0, 0, 0, time.UTC))
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)

	rt := core.NewRuntime(clk, 0)
	bar := NewBar(cpuSvc, volSvc, clkSvc, rt)

	cpuSvc.SetCPU(80.0)
	volSvc.SetVolume(30.0)
	volSvc.SetMuted(false)

	bar.Poll()
	node := bar.Render()

	// ── Outer structure: Row with JustifySpaceBetween ──
	if node.Kind != flex.KindRow {
		t.Errorf("outer node kind = %v, want %v", node.Kind, flex.KindRow)
	}
	c := flex.ContainerFor(node)
	if c.JustifyContent != flex.JustifySpaceBetween {
		t.Errorf("outer JustifyContent = %v, want %v", c.JustifyContent, flex.JustifySpaceBetween)
	}

	if len(node.Children) != 1 {
		t.Fatalf("outer row has %d children, want 1", len(node.Children))
	}

	// ── Inner row: 3 segments ──
	inner := &node.Children[0]
	if inner.Kind != flex.KindRow {
		t.Errorf("inner kind = %v, want %v", inner.Kind, flex.KindRow)
	}
	if len(inner.Children) != 3 {
		t.Fatalf("inner row has %d children, want 3", len(inner.Children))
	}

	// ── Text assertions ──
	cpuView := &inner.Children[0]
	if len(cpuView.Children) < 2 {
		t.Fatalf("CPU view has %d children, want >= 2", len(cpuView.Children))
	}
	if string(cpuView.Children[1].Actions["content"]) != "80%" {
		t.Errorf("CPU text = %q, want %q", string(cpuView.Children[1].Actions["content"]), "80%")
	}

	volView := &inner.Children[1]
	if len(volView.Children) < 2 {
		t.Fatalf("Volume view has %d children, want >= 2", len(volView.Children))
	}
	if string(volView.Children[1].Actions["content"]) != "30%" {
		t.Errorf("Volume text = %q, want %q", string(volView.Children[1].Actions["content"]), "30%")
	}

	dtView := &inner.Children[2]
	if len(dtView.Children) < 1 {
		t.Fatalf("Datetime view has %d children, want >= 1", len(dtView.Children))
	}
	if string(dtView.Children[0].Actions["content"]) != "12:00PM" {
		t.Errorf("Datetime text = %q, want %q", string(dtView.Children[0].Actions["content"]), "12:00PM")
	}

	// ── Actions: Volume has click, scroll-up, scroll-down ──
	if _, has := volView.Actions["click"]; !has {
		t.Error("Volume missing click action")
	}
	if got := string(volView.Actions["click"]); got != "volume:toggle" {
		t.Errorf("Volume click = %q, want %q", got, "volume:toggle")
	}
	if got := string(volView.Actions["scroll-up"]); got != "volume:scroll+5" {
		t.Errorf("Volume scroll-up = %q, want %q", got, "volume:scroll+5")
	}
	if got := string(volView.Actions["scroll-down"]); got != "volume:scroll-5" {
		t.Errorf("Volume scroll-down = %q, want %q", got, "volume:scroll-5")
	}

	// CPU and Datetime should NOT have actions.
	if len(cpuView.Actions) != 0 {
		t.Errorf("CPU has %d actions, want 0", len(cpuView.Actions))
	}
	if len(dtView.Actions) != 0 {
		t.Errorf("Datetime has %d actions, want 0", len(dtView.Actions))
	}

	// ── Colors / backgrounds ──

	// Volume at 30% should use low volume icon.
	if string(volView.Children[0].Actions["source"]) != "assets/icons/volume-low.svg" {
		t.Errorf("Volume icon = %q, want %q", string(volView.Children[0].Actions["source"]), "assets/icons/volume-low.svg")
	}

	// Datetime has background and foreground styles via dsl.StyleFor on the
	// original node pointer stored in the segment.
	dtTextNode := bar.DatetimeSegment().textNode
	dtStyle := dsl.StyleFor(dtTextNode)
	r, g, b, a := dtStyle.Background.RGBA()
	if r != 30 || g != 30 || b != 30 || a != 255 {
		t.Errorf("Datetime background = rgba(%d,%d,%d,%d), want rgba(30,30,30,255)", r, g, b, a)
	}
	r, g, b, a = dtStyle.Foreground.RGBA()
	if r != 220 || g != 220 || b != 220 || a != 255 {
		t.Errorf("Datetime foreground = rgba(%d,%d,%d,%d), want rgba(220,220,220,255)", r, g, b, a)
	}

	// CPU error text has red foreground.
	cpuErrSvc := hbar.NewFakeCPUService()
	cpuErrSvc.SetError(errors.New("failure"))
	cpuSeg := NewCPUSegment(cpuErrSvc)
	cpuSeg.Poll()
	_ = cpuSeg.Render()
	cpuErrText := cpuSeg.textNode
	cpuErrStyle := dsl.StyleFor(cpuErrText)
	r, g, b, a = cpuErrStyle.Foreground.RGBA()
	if r != 255 || g != 0 || b != 0 || a != 255 {
		t.Errorf("CPU error foreground = rgba(%d,%d,%d,%d), want rgba(255,0,0,255)", r, g, b, a)
	}

	// ── Order: Inner row children are CPU -> Volume -> Datetime ──
	if inner.Children[0].Kind != render.KindView {
		t.Errorf("inner child[0] kind = %v, want View", inner.Children[0].Kind)
	}
	if inner.Children[1].Kind != render.KindView {
		t.Errorf("inner child[1] kind = %v, want View", inner.Children[1].Kind)
	}
	if inner.Children[2].Kind != render.KindView {
		t.Errorf("inner child[2] kind = %v, want View", inner.Children[2].Kind)
	}
}

// ──────────────────────────────────────────────
// ComponentSnapshot assertions
// ──────────────────────────────────────────────

func TestBar_ComponentSnapshotDiagnostics(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 12, 0, 0, 0, time.UTC))
	rt := core.NewRuntime(clk, 60)

	// Run a frame to record diagnostics.
	rt.MarkDirty()
	rt.BeginFrame()
	rt.EndFrame()

	// Build a RuntimeSnapshot and verify diagnostics via component API.
	snap := core.NewSnapshotBuilder(clk.Now()).
		WithDiagnostics(rt).
		Build()

	// Verify ComponentSnapshot-derived diagnostics.
	comps := snap.Components()
	// No signals or inputs → no component snapshots.
	if len(comps) != 0 {
		t.Errorf("expected 0 component snapshots, got %d", len(comps))
	}

	// Direct snapshot diagnostics check.
	if snap.Diagnostics.TotalFrames != 1 {
		t.Errorf("TotalFrames via snapshot: want 1, got %d", snap.Diagnostics.TotalFrames)
	}
	if snap.Diagnostics.FrameBudget != core.FrameBudget {
		t.Errorf("FrameBudget via snapshot: want %v, got %v", core.FrameBudget, snap.Diagnostics.FrameBudget)
	}
}
