package components

import (
	"testing"

	"toolkit/flex"
	"toolkit/ui"
)

func TestModalRenderWithDefaults(t *testing.T) {
	node, state := Modal(ModalConfig{
		InstanceKey: "test-modal",
		Visible:     true,
		Title:       "Test Title",
		Body:        ui.Text("body content"),
		Buttons: []ButtonConfig{
			{Label: "OK", OnClick: func() {}, Primary: true},
			{Label: "Cancel", OnClick: func() {}},
		},
		Viewport: flex.Rect{Width: 800, Height: 600},
	})
	if node == nil {
		t.Fatal("modal must render when visible")
	}
	if state == nil {
		t.Fatal("modal must return ModalState")
	}
	if state.Title() != "Test Title" {
		t.Fatalf("title = %q, want Test Title", state.Title())
	}
	if state.Body() == nil {
		t.Fatal("body must be set")
	}
}

func TestModalHiddenReturnsNil(t *testing.T) {
	node, state := Modal(ModalConfig{
		Visible:  false,
		Viewport: flex.Rect{Width: 800, Height: 600},
	})
	if node != nil {
		t.Fatal("hidden modal must return nil node")
	}
	if state != nil {
		t.Fatal("hidden modal must return nil state")
	}
}

func TestModalEmptyViewportReturnsNil(t *testing.T) {
	node, state := Modal(ModalConfig{
		Visible:  true,
		Viewport: flex.Rect{},
	})
	if node != nil || state != nil {
		t.Fatal("zero viewport must return nil")
	}
}

func TestModalStyleOverrideMergesWithDefaults(t *testing.T) {
	bg := ui.RGB(255, 0, 0)
	node, _ := Modal(ModalConfig{
		Visible:  true,
		Title:    "Styled",
		Viewport: flex.Rect{Width: 800, Height: 600},
		Style: ModalStyles{
			Dialog: &Style{Background: &bg},
		},
	})
	if node == nil {
		t.Fatal("styled modal must render")
	}

	// Dialog is the centered Col inside the Stack's second child (centeringRow)
	stack, ok := node.Children[1].(*ui.Node)
	if !ok {
		t.Fatal("expected centering row as second stack child")
	}
	dialog, ok := stack.Children[0].(*ui.Node)
	if !ok {
		t.Fatal("expected dialog Col inside centering row")
	}
	fp, ok := dialog.Props.(*ui.FlexProps)
	if !ok {
		t.Fatalf("expected FlexProps, got %T", dialog.Props)
	}
	if fp.Style.Background != bg {
		t.Fatalf("dialog background = %v, want %v", fp.Style.Background, bg)
	}
}

func TestModalSetTitleUpdatesState(t *testing.T) {
	_, state := Modal(ModalConfig{
		Visible:  true,
		Title:    "Initial",
		Viewport: flex.Rect{Width: 800, Height: 600},
	})
	if state.Title() != "Initial" {
		t.Fatalf("initial title = %q", state.Title())
	}
	state.SetTitle("Updated")
	if state.Title() != "Updated" {
		t.Fatalf("title after SetTitle = %q", state.Title())
	}
}

func TestModalSetBodyUpdatesState(t *testing.T) {
	original := ui.Text("original")
	_, state := Modal(ModalConfig{
		Visible:  true,
		Body:     original,
		Viewport: flex.Rect{Width: 800, Height: 600},
	})
	if state.Body() != original {
		t.Fatal("body must match config body")
	}

	updated := ui.Text("updated")
	state.SetBody(updated)
	if state.Body() != updated {
		t.Fatal("body must match after SetBody")
	}
}

func TestModalTitleBarRendersTitle(t *testing.T) {
	node, _ := Modal(ModalConfig{
		Visible:  true,
		Title:    "My Dialog",
		Viewport: flex.Rect{Width: 800, Height: 600},
	})
	stack, _ := node.Children[1].(*ui.Node)
	dialog, _ := stack.Children[0].(*ui.Node)
	titleBar, _ := dialog.Children[0].(*ui.Node)
	titleText, _ := titleBar.Children[0].(*ui.Node)
	tp, ok := titleText.Props.(*ui.TextProps)
	if !ok {
		t.Fatal("expected TextProps for title")
	}
	if tp.Content != "My Dialog" {
		t.Fatalf("title text = %q, want My Dialog", tp.Content)
	}
}

func TestModalButtonsRendered(t *testing.T) {
	clicked := false
	node, _ := Modal(ModalConfig{
		Visible:  true,
		Viewport: flex.Rect{Width: 800, Height: 600},
		Buttons: []ButtonConfig{
			{Label: "Action", OnClick: func() { clicked = true }, Primary: true},
		},
	})
	// Navigate: Stack -> centeringRow -> dialog Col -> footer Row -> first child (button)
	stack, _ := node.Children[1].(*ui.Node)
	dialog, _ := stack.Children[0].(*ui.Node)
	footer, _ := dialog.Children[len(dialog.Children)-1].(*ui.Node)
	btn, _ := footer.Children[0].(*ui.Node)
	bp, ok := btn.Props.(*ui.ButtonProps)
	if !ok {
		t.Fatal("expected ButtonProps for footer button")
	}
	if bp.Label != "Action" {
		t.Fatalf("button label = %q, want Action", bp.Label)
	}
	bp.OnClick()
	if !clicked {
		t.Fatal("button OnClick not wired")
	}
}

func TestModalPrimaryButtonHasLargerWidth(t *testing.T) {
	getButtonWidth := func(primary bool) float64 {
		node, _ := Modal(ModalConfig{
			Visible:  true,
			Viewport: flex.Rect{Width: 800, Height: 600},
			Buttons: []ButtonConfig{
				{Label: "Btn", OnClick: func() {}, Primary: primary},
			},
		})
		stack, _ := node.Children[1].(*ui.Node)
		dialog, _ := stack.Children[0].(*ui.Node)
		footer, _ := dialog.Children[len(dialog.Children)-1].(*ui.Node)
		btn, _ := footer.Children[0].(*ui.Node)
		return btn.Item.Width
	}

	primaryW := getButtonWidth(true)
	secondaryW := getButtonWidth(false)

	if primaryW <= 0 {
		t.Fatal("primary button must have width set")
	}
	if primaryW <= secondaryW {
		t.Fatalf("primary width %v must be larger than secondary width %v", primaryW, secondaryW)
	}
}
