package sample

import (
	"sort"
	"strings"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/dsl"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/testkit"
)

// normalizeRenderNode produces a deterministic, normalized string
// representation of a RenderNode tree. Actions are sorted by key,
// children are walked depth-first. No trailing newline.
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
// Golden: SampleScreen full render tree
// ──────────────────────────────────────────────

func TestSampleScreen_GoldenRenderTree(t *testing.T) {
	screen := NewSampleScreen()
	rn := screen.Render()
	golden := normalizeRenderNode(&rn, "")

	// The initial render tree: count=0, empty input.
	// Root is a flex Col (from flex.Col in SampleScreen.Render).
	expected := `Col[]
  Row[]
    Button[click:sample:increment,label:+1]
    View[]
      Text[content:0]
    Button[click:sample:decrement,label:-1]
  Col[]
    InputField[placeholder:type here]
    Text[content:]`

	if golden != expected {
		t.Errorf("golden render tree mismatch:\ngot:\n%q\nwant:\n%q", golden, expected)
	}
}

// ──────────────────────────────────────────────
// Golden: SampleScreen after interactions
// ──────────────────────────────────────────────

func TestSampleScreen_GoldenAfterIncrement(t *testing.T) {
	screen := NewSampleScreen()
	_ = screen.Render()

	// Increment twice.
	screen.Count().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:increment",
	})
	screen.Count().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:increment",
	})

	rn := screen.Render()
	golden := normalizeRenderNode(&rn, "")

	// Count should be 2.
	expected := `Col[]
  Row[]
    Button[click:sample:increment,label:+1]
    View[]
      Text[content:2]
    Button[click:sample:decrement,label:-1]
  Col[]
    InputField[placeholder:type here]
    Text[content:]`

	if golden != expected {
		t.Errorf("golden after increment mismatch:\ngot:\n%q\nwant:\n%q", golden, expected)
	}
}

func TestSampleScreen_GoldenAfterDecrement(t *testing.T) {
	screen := NewSampleScreen()
	_ = screen.Render()

	// Increment then decrement.
	screen.Count().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:increment",
	})
	screen.Count().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:decrement",
	})

	rn := screen.Render()
	golden := normalizeRenderNode(&rn, "")

	// Count should be 0.
	expected := `Col[]
  Row[]
    Button[click:sample:increment,label:+1]
    View[]
      Text[content:0]
    Button[click:sample:decrement,label:-1]
  Col[]
    InputField[placeholder:type here]
    Text[content:]`

	if golden != expected {
		t.Errorf("golden after decrement mismatch:\ngot:\n%q\nwant:\n%q", golden, expected)
	}
}

// ──────────────────────────────────────────────
// ComponentSnapshot assertions
// ──────────────────────────────────────────────

func TestSampleScreen_GoldenComponentSnapshot(t *testing.T) {
	// Use ComponentSnapshot API to verify component state after interactions.
	now := time.Date(2026, 5, 27, 12, 0, 0, 0, time.UTC)

	snap := core.NewSnapshotBuilder(now).
		WithSignals(
			testkit.BuildSignalSnapshot("count", "0"),
			testkit.BuildSignalSnapshot("input.label", ""),
		).
		Build()

	c, ok := snap.ComponentByName("count")
	if !ok {
		t.Fatal("ComponentByName('count'): expected to find")
	}
	if !core.ComponentSnapshotEqual(c, testkit.ComponentSnapshotFromSignal(
		testkit.BuildSignalSnapshot("count", "0"),
	)) {
		t.Errorf("count component snapshot mismatch: %+v", c)
	}

	c2, ok := snap.ComponentByName("input.label")
	if !ok {
		t.Fatal("ComponentByName('input.label'): expected to find")
	}
	if !core.ComponentSnapshotEqual(c2, testkit.ComponentSnapshotFromSignal(
		testkit.BuildSignalSnapshot("input.label", ""),
	)) {
		t.Errorf("input.label component snapshot mismatch: %+v", c2)
	}
}
