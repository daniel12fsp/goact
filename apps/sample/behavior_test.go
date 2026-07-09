package main

import (
	"context"
	"testing"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/input"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

var sampleViewport = flex.Rect{Width: 640, Height: 480}

// resetSampleInput clears the global input binding used by the sample input
// field so each typing test starts from empty text, cursor 0, no selection.
// The placeholder is preserved so placeholder assertions stay deterministic.
func resetSampleInput() {
	b := input.GetOrCreateBinding("sample:input-field", input.Props{Placeholder: "type here"})
	b.SetText("")
	b.SetCursor(0)
	b.ClearSelection()
}

func findInputField(n *render.RenderNode) *render.RenderNode {
	if n.InputProps != nil {
		return n
	}
	for i := range n.Children {
		if r := findInputField(&n.Children[i]); r != nil {
			return r
		}
	}
	return nil
}

func findTextByContent(n *render.RenderNode, want string) *render.RenderNode {
	if n.Kind == render.KindText && n.Text == want {
		return n
	}
	for i := range n.Children {
		if r := findTextByContent(&n.Children[i], want); r != nil {
			return r
		}
	}
	return nil
}

// clickCenter1 dispatches a button-1 click at the center of region.
func clickCenter1(pipeline *core.EventPipeline, region *layout.HitRegion) {
	pipeline.Process([]core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{
			X:      region.Rect.X + region.Rect.Width/2,
			Y:      region.Rect.Y + region.Rect.Height/2,
			Button: 1,
			Source: "test",
		},
	}}, render.InstanceKey("sample-screen"))
}

// typeRunes sends one keydown event per rune to the focused input.
func typeRunes(pipeline *core.EventPipeline, appID render.InstanceKey, runes []rune) {
	for _, r := range runes {
		pipeline.Process([]core.Event{{
			Type: core.EventKeyDown,
			Data: core.KeyEventData{Rune: r},
		}}, appID)
	}
}

func convertTree(node *ui.Node) render.RenderTree {
	tree, _ := ui.Convert(node, context.Background(), nil, nil)
	return tree
}

func TestBehavior_Metadata_DefaultSize(t *testing.T) {
	app := New()
	w, h := app.DefaultSize()
	if w != "640px" || h != "480px" {
		t.Errorf("DefaultSize() = %q x %q, want %q x %q", w, h, "640px", "480px")
	}
}

func TestBehavior_Metadata_AssetDir(t *testing.T) {
	app := New()
	if got := app.AssetDir(); got != "apps/sample/assets/icons" {
		t.Errorf("AssetDir() = %q, want %q", got, "apps/sample/assets/icons")
	}
}

func TestBehavior_Metadata_NodeIdentity(t *testing.T) {
	app := New()
	if got := app.NodeIdentity(); got != "sample-screen" {
		t.Errorf("NodeIdentity() = %q, want %q", got, "sample-screen")
	}
}

func TestBehavior_Close_ReturnsNil(t *testing.T) {
	app := New()
	if err := app.Close(); err != nil {
		t.Errorf("Close() = %v, want nil", err)
	}
}

func TestBehavior_InputField_ShowsPlaceholderWhenEmpty(t *testing.T) {
	resetSampleInput()
	app := New()

	node := app.Render(sampleViewport)
	tree := convertTree(node)

	field := findInputField(&tree.Root)
	if field == nil {
		t.Fatal("input field node not found in rendered tree")
	}
	if field.Placeholder != "type here" {
		t.Errorf("placeholder = %q, want %q", field.Placeholder, "type here")
	}
	if field.Text != "" {
		t.Errorf("input text = %q, want empty before typing", field.Text)
	}
}

func TestBehavior_TypeText_EchoesBelow(t *testing.T) {
	resetSampleInput()
	app := New()

	pipeline, regions := setupPipeline(app, sampleViewport)
	fieldRegion := findRegion(regions, "sample:input-field")
	if fieldRegion == nil {
		t.Fatal("input field region not found")
	}

	// Click to focus the input, then type.
	clickCenter1(pipeline, fieldRegion)
	typeRunes(pipeline, render.InstanceKey(app.NodeIdentity()), []rune("hi"))

	if app.Text.Get() != "hi" {
		t.Fatalf("app Text signal = %q, want %q", app.Text.Get(), "hi")
	}

	// Re-render: the echo text node and the input field both show "hi".
	node := app.Render(sampleViewport)
	tree := convertTree(node)
	if findTextByContent(&tree.Root, "hi") == nil {
		t.Error("echo text node showing \"hi\" not found after typing")
	}
	field := findInputField(&tree.Root)
	if field == nil {
		t.Fatal("input field node not found after typing")
	}
	if field.Text != "hi" {
		t.Errorf("input field text = %q, want %q", field.Text, "hi")
	}
}

func TestBehavior_TypeMultipleChars_BuildsString(t *testing.T) {
	resetSampleInput()
	app := New()

	pipeline, regions := setupPipeline(app, sampleViewport)
	fieldRegion := findRegion(regions, "sample:input-field")
	if fieldRegion == nil {
		t.Fatal("input field region not found")
	}
	clickCenter1(pipeline, fieldRegion)
	typeRunes(pipeline, render.InstanceKey(app.NodeIdentity()), []rune("abc"))

	if got := app.Text.Get(); got != "abc" {
		t.Errorf("typed text = %q, want %q", got, "abc")
	}
}

func TestBehavior_BackspaceRemovesLastChar(t *testing.T) {
	resetSampleInput()
	app := New()

	pipeline, regions := setupPipeline(app, sampleViewport)
	fieldRegion := findRegion(regions, "sample:input-field")
	if fieldRegion == nil {
		t.Fatal("input field region not found")
	}
	clickCenter1(pipeline, fieldRegion)
	typeRunes(pipeline, render.InstanceKey(app.NodeIdentity()), []rune("ab"))

	// Backspace removes the last character.
	pipeline.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Backspace"},
	}}, render.InstanceKey(app.NodeIdentity()))

	if got := app.Text.Get(); got != "a" {
		t.Errorf("text after backspace = %q, want %q", got, "a")
	}
}

func TestBehavior_UnrelatedKey_DoesNotType(t *testing.T) {
	resetSampleInput()
	app := New()

	pipeline, regions := setupPipeline(app, sampleViewport)
	fieldRegion := findRegion(regions, "sample:input-field")
	if fieldRegion == nil {
		t.Fatal("input field region not found")
	}
	clickCenter1(pipeline, fieldRegion)

	// ArrowLeft is navigation only: it must not insert text.
	pipeline.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowLeft"},
	}}, render.InstanceKey(app.NodeIdentity()))

	if got := app.Text.Get(); got != "" {
		t.Errorf("text after ArrowLeft = %q, want empty", got)
	}
}
