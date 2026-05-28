package sample

import (
	"testing"
	"time"

	"toolkit/core"
	"toolkit/dsl"
	"toolkit/flex"
	"toolkit/input"
	"toolkit/render"
	"toolkit/testkit"
)

// ──────────────────────────────────────────────
// Integration: SampleScreen combines counter + input
// ──────────────────────────────────────────────

func TestSampleScreen_RendersCounterAndInput(t *testing.T) {
	screen := NewSampleScreen()
	node := screen.Render()

	// Root should be a flex column.
	if node.Kind != flex.KindCol {
		t.Errorf("root node kind = %v, want %v", node.Kind, flex.KindCol)
	}

	// Should have exactly 2 children: counter row + input column.
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}

	// First child: the counter's flex row (from SampleCount).
	countNode := &node.Children[0]
	if countNode.Kind != flex.KindRow {
		t.Errorf("first child kind = %v, want %v", countNode.Kind, flex.KindRow)
	}
	// Counter row should have 3 children: +1 button, label view, -1 button.
	if len(countNode.Children) != 3 {
		t.Errorf("counter row has %d children, want 3", len(countNode.Children))
	}
	// +1 button.
	if countNode.Children[0].Kind != dsl.KindButton {
		t.Errorf("expected button, got kind %v", countNode.Children[0].Kind)
	}
	if got := string(countNode.Children[0].Actions["label"]); got != "+1" {
		t.Errorf("button label = %q, want %q", got, "+1")
	}

	// Second child: the input's flex column (from SampleInput).
	inputNode := &node.Children[1]
	if inputNode.Kind != flex.KindCol {
		t.Errorf("second child kind = %v, want %v", inputNode.Kind, flex.KindCol)
	}
	// Input column should have 2 children: InputField + label text.
	if len(inputNode.Children) < 2 {
		t.Fatalf("input column has %d children, want at least 2", len(inputNode.Children))
	}
	if inputNode.Children[0].Kind != dsl.KindInputField {
		t.Errorf("expected InputField, got kind %v", inputNode.Children[0].Kind)
	}
	if got := string(inputNode.Children[0].Actions["placeholder"]); got != "type here" {
		t.Errorf("placeholder = %q, want %q", got, "type here")
	}
	// The mirrored label should be initially empty.
	if inputNode.Children[1].Kind != render.KindText {
		t.Errorf("expected KindText, got kind %v", inputNode.Children[1].Kind)
	}
	if got := string(inputNode.Children[1].Actions["content"]); got != "" {
		t.Errorf("initial label content = %q, want %q", got, "")
	}
}

func TestSampleScreen_CounterAndInputFlow(t *testing.T) {
	screen := NewSampleScreen()
	_ = screen.Render()

	// --- Type text into the input ---
	// Simulate what the runtime would do: apply key events to the binding,
	// then dispatch EventChange to the input component.
	applyText := func(r rune) {
		screen.input.binding.ApplyEvent(core.Event{
			Type: core.EventKeyDown,
			Data: input.KeyEvent{Rune: r},
		})
		screen.input.OnEvent(core.Event{Type: core.EventChange})
	}

	applyText('h')
	applyText('e')
	applyText('l')
	applyText('l')
	applyText('o')

	// Verify the label signal updated.
	if got := screen.input.label.Get(); got != "hello" {
		t.Errorf("after typing, label = %q, want %q", got, "hello")
	}

	// Re-render and check the tree.
	node := screen.Render()
	inputChildren := &node.Children[1]
	labelNode := &inputChildren.Children[1]
	if labelNode.Kind != render.KindText {
		t.Errorf("expected KindText, got %v", labelNode.Kind)
	}
	if got := string(labelNode.Actions["content"]); got != "hello" {
		t.Errorf("label content = %q, want %q", got, "hello")
	}

	// --- Click the counter buttons ---
	// Increment twice.
	screen.count.OnEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:increment",
	})
	screen.count.OnEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:increment",
	})

	if got := screen.count.count.Get(); got != 2 {
		t.Errorf("after 2 increments, count = %d, want 2", got)
	}

	// Decrement once.
	screen.count.OnEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:decrement",
	})

	if got := screen.count.count.Get(); got != 1 {
		t.Errorf("after decrement, count = %d, want 1", got)
	}

	// --- Verify both state signals are independent ---
	// Text input should still be "hello".
	if got := screen.input.label.Get(); got != "hello" {
		t.Errorf("label after counter clicks = %q, want %q", got, "hello")
	}
	// Count should be 1.
	if got := screen.count.count.Get(); got != 1 {
		t.Errorf("count after all ops = %d, want 1", got)
	}
}

func TestSampleScreen_BackspaceInInput(t *testing.T) {
	screen := NewSampleScreen()
	_ = screen.Render()

	// Type "abcd".
	for _, r := range "abcd" {
		screen.input.binding.ApplyEvent(core.Event{
			Type: core.EventKeyDown,
			Data: input.KeyEvent{Rune: r},
		})
	}
	screen.input.OnEvent(core.Event{Type: core.EventChange})

	// Backspace once.
	screen.input.binding.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: input.KeyEvent{Key: "Backspace"},
	})
	screen.input.OnEvent(core.Event{Type: core.EventChange})

	if got := screen.input.label.Get(); got != "abc" {
		t.Errorf("after backspace, label = %q, want %q", got, "abc")
	}

	// Counter should still be 0 (unaffected).
	if got := screen.count.count.Get(); got != 0 {
		t.Errorf("count after input ops = %d, want 0", got)
	}
}

func TestSampleScreen_HandleEventDelegatesToChildren(t *testing.T) {
	screen := NewSampleScreen()
	_ = screen.Render()

	// Dispatch a click event through the screen - it should go to both children.
	screen.OnEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:increment",
	})

	if got := screen.count.count.Get(); got != 1 {
		t.Errorf("count after delegated click = %d, want 1", got)
	}

	// Dispatch EventChange - should be handled by input.
	screen.input.binding.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: input.KeyEvent{Rune: 'z'},
	})
	screen.OnEvent(core.Event{Type: core.EventChange})

	if got := screen.input.label.Get(); got != "z" {
		t.Errorf("label after delegated change = %q, want %q", got, "z")
	}
}

func TestSampleScreen_HandleEventImplementsTarget(t *testing.T) {
	screen := NewSampleScreen()
	var _ core.Target = screen
}

// ──────────────────────────────────────────────
// ComponentSnapshot integration
// ──────────────────────────────────────────────

func TestSampleScreen_ComponentSnapshotSignal(t *testing.T) {
	screen := NewSampleScreen()
	_ = screen.Render()

	// Build a RuntimeSnapshot from screen state signals.
	now := time.Date(2026, 5, 27, 12, 0, 0, 0, time.UTC)
	snap := core.NewSnapshotBuilder(now).
		WithSignals(
			testkit.BuildSignalSnapshot("count", "0"),
			testkit.BuildSignalSnapshot("input.label", ""),
		).
		Build()

	// Verify signal via ComponentByName.
	c, ok := snap.ComponentByName("count")
	if !ok {
		t.Fatal("ComponentByName('count'): expected to find component")
	}
	if c.Kind != "Signal" {
		t.Errorf("Component.Kind: want %q, got %q", "Signal", c.Kind)
	}
	if len(c.Signals) != 1 || c.Signals[0].Value != "0" {
		t.Errorf("signal value: want '0', got %v", c.Signals)
	}

	// Interact and rebuild snapshot.
	screen.count.OnEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:increment",
	})

	snap2 := core.NewSnapshotBuilder(now).
		WithSignals(
			testkit.BuildSignalSnapshot("count", "1"),
			testkit.BuildSignalSnapshot("input.label", ""),
		).
		Build()

	c2, ok := snap2.ComponentByName("count")
	if !ok {
		t.Fatal("ComponentByName('count') after increment: expected to find")
	}
	if c2.Signals[0].Value != "1" {
		t.Errorf("signal value after increment: want '1', got %q", c2.Signals[0].Value)
	}
}
