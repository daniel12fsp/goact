package app

import (
	"errors"
	"sort"
	"strings"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/styles"
	"toolkit/testkit"

	hbar "toolkit/headless/bar"
)

func normalizeRenderNode(n *render.RenderNode, indent string) string {
	if n == nil {
		return indent + "<nil>"
	}
	var b strings.Builder
	b.WriteString(indent + kindName(n.Kind))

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
	case render.Kind(200):
		return "Button"
	case render.Kind(201):
		return "InputField"
	case render.Kind(202):
		return "Rect"
	case render.Kind(203):
		return "Separator"
	case render.Kind(204):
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
	default:
		return "unknown"
	}
}

func justifyName(j flex.Justify) string {
	switch j {
	case flex.JustifySpaceBetween:
		return "space-between"
	case flex.JustifyFlexStart:
		return "flex-start"
	default:
		return "unknown"
	}
}

func TestBar_GoldenRenderTree(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)

	rt := core.NewRuntime(clk, 0)
	bar := NewBar(cpuSvc, volSvc, clkSvc, rt)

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

func TestBar_GoldenCPUError(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 15, 30, 0, 0, time.UTC))
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)

	rt := core.NewRuntime(clk, 0)
	bar := NewBar(cpuSvc, volSvc, clkSvc, rt)

	cpuSvc.SetError(errors.New("poll failure"))
	volSvc.SetVolume(50.0)
	volSvc.SetMuted(false)

	bar.Poll()
	node := bar.Render()
	golden := normalizeRenderNode(node, "")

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

	inner := &node.Children[0]
	if inner.Kind != flex.KindRow {
		t.Errorf("inner kind = %v, want %v", inner.Kind, flex.KindRow)
	}
	if len(inner.Children) != 3 {
		t.Fatalf("inner row has %d children, want 3", len(inner.Children))
	}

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

	if _, has := volView.Actions["click"]; !has {
		t.Error("Volume missing click action")
	}
	if got := string(volView.Actions["click"]); got != "volume:toggle" {
		t.Errorf("Volume click = %q, want %q", got, "volume:toggle")
	}

	if len(cpuView.Actions) != 0 {
		t.Errorf("CPU has %d actions, want 0", len(cpuView.Actions))
	}
	if len(dtView.Actions) != 0 {
		t.Errorf("Datetime has %d actions, want 0", len(dtView.Actions))
	}

	if string(volView.Children[0].Actions["source"]) != "assets/icons/volume-low.svg" {
		t.Errorf("Volume icon = %q, want %q", string(volView.Children[0].Actions["source"]), "assets/icons/volume-low.svg")
	}

	// Style assertions: traverse tree to find datetime text and check colors.
	dtTextNode := &dtView.Children[0]
	dtStyle := styles.DefaultRegistry().MustResolve(dtTextNode.Style)
	r, g, b, a := dtStyle.Background.RGBA()
	if r != 30 || g != 30 || b != 30 || a != 255 {
		t.Errorf("Datetime background = rgba(%d,%d,%d,%d), want rgba(30,30,30,255)", r, g, b, a)
	}
	r, g, b, a = dtStyle.Foreground.RGBA()
	if r != 220 || g != 220 || b != 220 || a != 255 {
		t.Errorf("Datetime foreground = rgba(%d,%d,%d,%d), want rgba(220,220,220,255)", r, g, b, a)
	}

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
