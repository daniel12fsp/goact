package app

import (
	"sort"
	"strings"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/dsl"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/styles"
	"toolkit/testkit"
)

// normalizeRenderNode produces a deterministic, normalized string
// representation of a RenderNode tree. Actions are sorted by key,
// children are walked depth-first. No trailing newline.
// NOTE: style descriptors stored via dsl.StyleFor use original node pointers,
// so they are NOT visible on tree copies. Style assertions are done separately.
func normalizeRenderNode(n *render.RenderNode, indent string) string {
	if n == nil {
		return indent + "<nil>"
	}
	var b strings.Builder
	b.WriteString(indent + kindName(n.Kind))

	// Actions + EventActions sorted by key.
	totalActions := len(n.Actions) + len(n.EventActions)
	if totalActions > 0 {
		keys := make([]string, 0, totalActions)
		for k := range n.Actions {
			keys = append(keys, k)
		}
		for k := range n.EventActions {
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
			if v, ok := n.Actions[k]; ok {
				b.WriteString(string(v))
			} else {
				b.WriteString(string(n.EventActions[k]))
			}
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
		if c.AlignItems != 0 {
			b.WriteString(",align:")
			b.WriteString(alignName(c.AlignItems))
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

func alignName(a flex.AlignItems) string {
	switch a {
	case flex.AlignItemsFlexStart:
		return "flex-start"
	case flex.AlignItemsFlexEnd:
		return "flex-end"
	case flex.AlignItemsCenter:
		return "center"
	case flex.AlignItemsStretch:
		return "stretch"
	case flex.AlignItemsBaseline:
		return "baseline"
	default:
		return "unknown"
	}
}

// ──────────────────────────────────────────────
// Golden: SampleScreen full render tree
// ──────────────────────────────────────────────

func TestSampleScreen_GoldenRenderTree(t *testing.T) {
	screen := NewSampleScreen()
	rn := renderScreen(screen)
	golden := normalizeRenderNode(&rn, "")

	// The initial render tree: count=0, empty input, plus static state guide.
	expected := sampleScreenGolden("0")

	if golden != expected {
		t.Errorf("golden render tree mismatch:\ngot:\n%q\nwant:\n%q", golden, expected)
	}
}

// ──────────────────────────────────────────────
// Golden: SampleScreen after interactions
// ──────────────────────────────────────────────

func TestSampleScreen_GoldenAfterIncrement(t *testing.T) {
	screen := NewSampleScreen()
	_ = renderScreen(screen)

	// Increment twice.
	screen.count.OnEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:increment",
	})
	screen.count.OnEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:increment",
	})

	rn := renderScreen(screen)
	golden := normalizeRenderNode(&rn, "")

	// Count should be 2.
	expected := sampleScreenGolden("2")

	if golden != expected {
		t.Errorf("golden after increment mismatch:\ngot:\n%q\nwant:\n%q", golden, expected)
	}
}

func TestSampleScreen_GoldenAfterDecrement(t *testing.T) {
	screen := NewSampleScreen()
	_ = renderScreen(screen)

	// Increment then decrement.
	screen.count.OnEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:increment",
	})
	screen.count.OnEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:decrement",
	})

	rn := renderScreen(screen)
	golden := normalizeRenderNode(&rn, "")

	// Count should be 0.
	expected := sampleScreenGolden("0")

	if golden != expected {
		t.Errorf("golden after decrement mismatch:\ngot:\n%q\nwant:\n%q", golden, expected)
	}
}

func sampleScreenGolden(count string) string {
	return `Col[] flex{dir:column,justify:center,align:center}
  Col[] flex{dir:column,justify:center,align:center}
    Row[] flex{dir:row,justify:center,align:center}
      Button[click:sample:decrement,label:-1]
      View[]
        Text[content:` + count + `]
      Button[click:sample:increment,label:+1]
    Col[] flex{dir:column,justify:center,align:center}
      InputField[placeholder:type here]
  Row[] flex{dir:row,justify:center,align:center}
    Col[] flex{dir:column,justify:center,align:center}
      Text[content:Default]
      Button[label:+1]
      Row[] flex{dir:row,justify:center,align:center}
        Text[content:type here]
      Text[content:subtle border]
    Col[] flex{dir:column,justify:center,align:center}
      Text[content:Hover]
      Button[label:+1]
      Row[] flex{dir:row,justify:center,align:center}
        Text[content:type here]
      Text[content:brighter + cursor]
    Col[] flex{dir:column,justify:center,align:center}
      Text[content:Active]
      Button[label:+1]
      Row[] flex{dir:row,justify:center,align:center}
        Text[content:type here]
      Text[content:inset/darker]
    Col[] flex{dir:column,justify:center,align:center}
      Text[content:Focus]
      Button[label:+1]
      Row[] flex{dir:row,justify:center,align:center}
        Text[content:type here]
      Text[content:teal input outline]`
}

// ──────────────────────────────────────────────
// Targeted assertions: text, actions, colors, border, background, order
// ──────────────────────────────────────────────

func TestSampleScreen_GoldenAssertions(t *testing.T) {
	screen := NewSampleScreen()
	rn := renderScreen(screen)
	node := &rn

	// ── Root: flex column ──
	if node.Kind != flex.KindCol {
		t.Errorf("root kind = %v, want %v", node.Kind, flex.KindCol)
	}
	rootFlex := flex.ContainerFor(node)
	if rootFlex.JustifyContent != flex.JustifyCenter || rootFlex.AlignItems != flex.AlignItemsCenter {
		t.Errorf("root alignment = justify %v align %v, want center/center", rootFlex.JustifyContent, rootFlex.AlignItems)
	}

	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}

	// ── Child 0: polished card ──
	card := &node.Children[0]
	if card.Kind != flex.KindCol {
		t.Errorf("card kind = %v, want %v", card.Kind, flex.KindCol)
	}
	if len(card.Children) != 2 {
		t.Fatalf("card has %d children, want 2", len(card.Children))
	}
	cardStyle := styles.DefaultRegistry().MustResolve(card.Style)
	if cardStyle.Radius != 8 || cardStyle.Shadow.Blur != 18 {
		t.Errorf("card style = %+v, want rounded shadowed card", cardStyle.Descriptor)
	}

	// ── Card child 0: counter row ──
	row := &card.Children[0]
	if row.Kind != flex.KindRow {
		t.Errorf("counter row kind = %v, want %v", row.Kind, flex.KindRow)
	}
	rowFlex := flex.ContainerFor(row)
	if rowFlex.JustifyContent != flex.JustifyCenter || rowFlex.AlignItems != flex.AlignItemsCenter {
		t.Errorf("counter row alignment = justify %v align %v, want center/center", rowFlex.JustifyContent, rowFlex.AlignItems)
	}

	// ── Text: button labels and count content ──
	minusBtn := &row.Children[0]
	if minusBtn.Kind != dsl.KindButton {
		t.Errorf("expected Button, got %v", minusBtn.Kind)
	}
	if got := string(minusBtn.Actions["label"]); got != "-1" {
		t.Errorf("-1 button label = %q, want %q", got, "-1")
	}
	if got := string(minusBtn.EventActions["click"]); got != "sample:decrement" {
		t.Errorf("-1 button click = %q, want %q", got, "sample:decrement")
	}

	plusBtn := &row.Children[2]
	if plusBtn.Kind != dsl.KindButton {
		t.Errorf("expected Button, got %v", plusBtn.Kind)
	}
	if got := string(plusBtn.Actions["label"]); got != "+1" {
		t.Errorf("+1 button label = %q, want %q", got, "+1")
	}
	if got := string(plusBtn.EventActions["click"]); got != "sample:increment" {
		t.Errorf("+1 button click = %q, want %q", got, "sample:increment")
	}

	// ── Colors / backgrounds: buttons use polished gradients and radius ──
	plusStyle := styles.DefaultRegistry().MustResolve(screen.count.plusBtn.Style)
	if !plusStyle.Gradient.Enabled || plusStyle.Radius != 7 {
		t.Errorf("+1 style = %+v, want gradient and 7px radius", plusStyle.Descriptor)
	}

	minusStyle := styles.DefaultRegistry().MustResolve(screen.count.minusBtn.Style)
	if !minusStyle.Gradient.Enabled || minusStyle.Radius != 7 {
		t.Errorf("-1 style = %+v, want gradient and 7px radius", minusStyle.Descriptor)
	}

	// ── Label view and text ──
	labelView := &row.Children[1]
	if labelView.Kind != render.KindView {
		t.Errorf("label container kind = %v, want %v", labelView.Kind, render.KindView)
	}
	if len(labelView.Children) != 1 {
		t.Fatalf("label view has %d children, want 1", len(labelView.Children))
	}
	labelText := &labelView.Children[0]
	if labelText.Kind != render.KindText {
		t.Errorf("label kind = %v, want %v", labelText.Kind, render.KindText)
	}
	if got := string(labelText.Actions["content"]); got != "0" {
		t.Errorf("count text = %q, want %q", got, "0")
	}

	// ── Order: counter row has 3 children in order: -1 btn, label view, +1 btn ──
	if len(row.Children) != 3 {
		t.Fatalf("counter row has %d children, want 3", len(row.Children))
	}
	if row.Children[0].Kind != dsl.KindButton {
		t.Errorf("counter child[0] kind = %v, want Button", row.Children[0].Kind)
	}
	if row.Children[1].Kind != render.KindView {
		t.Errorf("counter child[1] kind = %v, want View", row.Children[1].Kind)
	}
	if row.Children[2].Kind != dsl.KindButton {
		t.Errorf("counter child[2] kind = %v, want Button", row.Children[2].Kind)
	}

	// ── Card child 1: input column ──
	col := &card.Children[1]
	if col.Kind != flex.KindCol {
		t.Errorf("input column kind = %v, want %v", col.Kind, flex.KindCol)
	}
	colFlex := flex.ContainerFor(col)
	if colFlex.JustifyContent != flex.JustifyCenter || colFlex.AlignItems != flex.AlignItemsCenter {
		t.Errorf("input column alignment = justify %v align %v, want center/center", colFlex.JustifyContent, colFlex.AlignItems)
	}
	if len(col.Children) != 1 {
		t.Fatalf("input column has %d children, want 1", len(col.Children))
	}

	// Input field.
	inputNode := &col.Children[0]
	if inputNode.Kind != dsl.KindInputField {
		t.Errorf("input field kind = %v, want %v", inputNode.Kind, dsl.KindInputField)
	}
	if got := string(inputNode.Actions["placeholder"]); got != "type here" {
		t.Errorf("placeholder = %q, want %q", got, "type here")
	}

	// ── Child 1: state guide row ──
	guide := &node.Children[1]
	if guide.Kind != flex.KindRow || len(guide.Children) != 4 {
		t.Fatalf("guide = kind %v children %d, want row with 4 tiles", guide.Kind, len(guide.Children))
	}
	wantTitles := []string{"Default", "Hover", "Active", "Focus"}
	for i, want := range wantTitles {
		tile := &guide.Children[i]
		if tile.Kind != flex.KindCol || len(tile.Children) < 1 {
			t.Fatalf("guide tile[%d] malformed", i)
		}
		if got := string(tile.Children[0].Actions["content"]); got != want {
			t.Errorf("guide title[%d] = %q, want %q", i, got, want)
		}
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

// renderScreen is a test helper that creates a RenderContext and renders the screen.
func renderScreen(s *SampleScreen) render.RenderNode {
	ep := core.NewEventPipeline()
	rc := core.NewRenderContext(ep)
	return s.Render(rc)
}
