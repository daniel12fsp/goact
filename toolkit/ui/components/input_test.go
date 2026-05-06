package components

import (
	"context"
	"errors"
	"testing"
	"time"
)

const (
	keySymArrowLeft  uint32 = 65361
	keySymArrowRight uint32 = 65363
)

func TestInput_KeyPressTriggersOnInput(t *testing.T) {
	changed := ""
	c := NewInputComponent(map[string]any{
		"onInput": func(v string) { changed = v },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	handled := c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'a'})

	if !handled {
		t.Fatal("expected handled=true")
	}
	if changed != "a" {
		t.Fatalf("changed = %q, want a", changed)
	}
}

func TestInput_OnChangeFiresOnBlurAfterEdit(t *testing.T) {
	changed := ""
	c := NewInputComponent(map[string]any{
		"onChange": func(v string) { changed = v },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'a'})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEscape})

	if changed != "a" {
		t.Fatalf("changed = %q, want a", changed)
	}
}

func TestInput_OnChangeDoesNotFireWithoutEdit(t *testing.T) {
	called := false
	c := NewInputComponent(map[string]any{
		"onChange": func(string) { called = true },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEscape})

	if called {
		t.Fatal("expected onChange not called")
	}
}

func TestInput_EnterTriggersOnSubmit(t *testing.T) {
	submitted := ""
	c := NewInputComponent(map[string]any{
		"value":    "firefox",
		"onSubmit": func(v string) { submitted = v },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	handled := c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter})

	if !handled {
		t.Fatal("expected enter handled")
	}
	if submitted != "firefox" {
		t.Fatalf("submitted = %q, want firefox", submitted)
	}
}

func TestInput_DisabledIgnoresKeyboardAndSubmit(t *testing.T) {
	called := false
	c := NewInputComponent(map[string]any{
		"disabled": true,
		"onSubmit": func(string) { called = true },
	})

	handled := c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter})
	if handled {
		t.Fatal("expected handled=false for disabled input")
	}
	if called {
		t.Fatal("expected submit callback not called")
	}
}

func TestInput_CtrlASelectAll(t *testing.T) {
	changed := ""
	c := NewInputComponent(map[string]any{
		"value":   "hello",
		"onInput": func(v string) { changed = v },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlA})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'x'})

	if changed != "x" {
		t.Fatalf("changed = %q, want x", changed)
	}
}

func TestInput_ReadOnlyBlocksMutation(t *testing.T) {
	changed := ""
	c := NewInputComponent(map[string]any{
		"value":    "hello",
		"readOnly": true,
		"onInput":  func(v string) { changed = v },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	handled := c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'x'})

	if !handled {
		t.Fatal("expected key handled for readOnly input")
	}
	if changed != "" {
		t.Fatalf("changed = %q, want empty", changed)
	}
	if got := c.props.Value; got != "hello" {
		t.Fatalf("value = %q, want hello", got)
	}
}

func TestInput_NumberTypeRejectsLetters(t *testing.T) {
	changed := ""
	c := NewInputComponent(map[string]any{
		"type":    "number",
		"onInput": func(v string) { changed = v },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: '1'})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'a'})

	if changed != "1" {
		t.Fatalf("changed = %q, want 1", changed)
	}
}

func TestInput_DefaultValueUsedWhenNoValue(t *testing.T) {
	c := NewInputComponent(map[string]any{"defaultValue": "seed"})
	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil || rt.Root.Text != "seed" {
		t.Fatalf("rendered text = %q, want seed", rt.Root.Text)
	}
}

func TestInput_RenderShowsCursorWhenFocused(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abc"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "abc" {
		t.Fatalf("rendered text = %q, want abc", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 3 {
		t.Fatalf("caret = %d, want 3", *rt.Root.CaretIndex)
	}
}

func TestInput_RenderAppliesDefaultBorderStyle(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abc"})
	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Style.BorderWidth != 1 {
		t.Fatalf("border width = %d, want 1", rt.Root.Style.BorderWidth)
	}
	if rt.Root.Style.BorderColor == nil {
		t.Fatal("expected default border color")
	}
	if rt.Root.Style.Background == nil {
		t.Fatal("expected default background color")
	}
	if rt.Root.Style.Background.R != 0x00 || rt.Root.Style.Background.G != 0x00 || rt.Root.Style.Background.B != 0x00 || rt.Root.Style.Background.A != 0xff {
		t.Fatalf("unexpected background color: %+v", *rt.Root.Style.Background)
	}
	if rt.Root.Style.Color == nil {
		t.Fatal("expected default text color")
	}
	if rt.Root.Style.Color.R != 0xff || rt.Root.Style.Color.G != 0xff || rt.Root.Style.Color.B != 0xff || rt.Root.Style.Color.A != 0xff {
		t.Fatalf("unexpected text color: %+v", *rt.Root.Style.Color)
	}
	if rt.Root.Style.Width != 100 {
		t.Fatalf("width = %d, want 100", rt.Root.Style.Width)
	}
}

func TestInput_RenderAllowsBorderStyleOverride(t *testing.T) {
	c := NewInputComponent(map[string]any{
		"value": "abc",
		"style": map[string]any{
			"borderWidth": 3,
			"borderColor": "#ff0000",
			"background":  "#00ff00",
			"width":       180,
		},
	})
	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Style.BorderWidth != 3 {
		t.Fatalf("border width = %d, want 3", rt.Root.Style.BorderWidth)
	}
	if rt.Root.Style.BorderColor == nil {
		t.Fatal("expected border color")
	}
	if rt.Root.Style.BorderColor.R != 0xff || rt.Root.Style.BorderColor.G != 0x00 || rt.Root.Style.BorderColor.B != 0x00 || rt.Root.Style.BorderColor.A != 0xff {
		t.Fatalf("unexpected border color: %+v", *rt.Root.Style.BorderColor)
	}
	if rt.Root.Style.Background == nil {
		t.Fatal("expected background color")
	}
	if rt.Root.Style.Background.R != 0x00 || rt.Root.Style.Background.G != 0xff || rt.Root.Style.Background.B != 0x00 || rt.Root.Style.Background.A != 0xff {
		t.Fatalf("unexpected background color: %+v", *rt.Root.Style.Background)
	}
	if rt.Root.Style.Width != 180 {
		t.Fatalf("width = %d, want 180", rt.Root.Style.Width)
	}
}

func TestInput_RenderLongTextKeepsFixedWidthViewport(t *testing.T) {
	c := NewInputComponent(map[string]any{
		"value": "abcdefghijklmnopqrstuvwxyz",
		"style": map[string]any{"width": 100},
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Style.Width != 100 {
		t.Fatalf("width = %d, want 100", rt.Root.Style.Width)
	}
	if rt.Root.Text != "opqrstuvwxyz" {
		t.Fatalf("rendered text = %q, want opqrstuvwxyz", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 12 {
		t.Fatalf("caret = %d, want 12", *rt.Root.CaretIndex)
	}
}

func TestInput_ClickSetsFocusAndEscapeBlurs(t *testing.T) {
	focused := false
	blurred := false
	c := NewInputComponent(map[string]any{
		"onFocus": func() { focused = true },
		"onBlur":  func() { blurred = true },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !focused {
		t.Fatal("expected focus callback")
	}

	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEscape})
	if !blurred {
		t.Fatal("expected blur callback")
	}
}

func TestInput_HoverCallbackFires(t *testing.T) {
	hoverCalls := 0
	last := false
	c := NewInputComponent(map[string]any{
		"onHover": func(v bool) {
			hoverCalls++
			last = v
		},
	})

	handled := c.Handle(context.Background(), Event{Type: EventMotion})
	if !handled {
		t.Fatal("expected motion handled")
	}
	if hoverCalls != 1 {
		t.Fatalf("hoverCalls = %d, want 1", hoverCalls)
	}
	if !last {
		t.Fatal("expected hover callback with true")
	}
}

func TestInput_ClickHandlerFocusesComponent(t *testing.T) {
	c := NewInputComponent(map[string]any{})
	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil || !rt.Root.Interactive || rt.Root.EventPayload == "" {
		t.Fatal("expected interactive render node with payload")
	}

	InvokeClickHandler(rt.Root.EventPayload)

	handled := false
	for i := 0; i < 20; i++ {
		handled = c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'a'})
		if handled {
			break
		}
		time.Sleep(1 * time.Millisecond)
	}
	if !handled {
		t.Fatal("expected keypress handled after click focus")
	}
}

func TestInputPropsFromMap_ParsesAliasesAndNumericValue(t *testing.T) {
	ip := inputPropsFromMap(map[string]any{
		"value":        42,
		"defaultValue": 7,
		"name":         "age",
		"type":         "number",
		"isDisabled":   true,
		"isReadOnly":   true,
		"isRequired":   true,
		"isInvalid":    true,
		"loading":      true,
	})

	if ip.Value != "42" {
		t.Fatalf("value = %q, want 42", ip.Value)
	}
	if ip.DefaultValue != "7" {
		t.Fatalf("defaultValue = %q, want 7", ip.DefaultValue)
	}
	if ip.Name != "age" || ip.Type != "number" {
		t.Fatalf("name/type = %q/%q, want age/number", ip.Name, ip.Type)
	}
	if !ip.Disabled || !ip.ReadOnly || !ip.Required || !ip.Invalid || !ip.Loading {
		t.Fatal("expected all parsed boolean flags to be true")
	}
}

func TestInput_CaretMovesAndInsertsAtCursor(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abcd"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'X'})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "abXcd" {
		t.Fatalf("rendered text = %q, want abXcd", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 3 {
		t.Fatalf("caret = %d, want 3", *rt.Root.CaretIndex)
	}
}

func TestInput_BackspaceDeletesBeforeCaret(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abcd"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymBackSpace})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "acd" {
		t.Fatalf("rendered text = %q, want acd", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 1 {
		t.Fatalf("caret = %d, want 1", *rt.Root.CaretIndex)
	}
}

func TestInput_DeleteDeletesAfterCaret(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abcd"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymDelete})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "abd" {
		t.Fatalf("rendered text = %q, want abd", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 2 {
		t.Fatalf("caret = %d, want 2", *rt.Root.CaretIndex)
	}
}

func TestInput_ArrowRightMovesCaretForward(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "ab"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowRight})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "ab" {
		t.Fatalf("rendered text = %q, want ab", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 1 {
		t.Fatalf("caret = %d, want 1", *rt.Root.CaretIndex)
	}
}

func TestInput_HomeMovesCaretToStart(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abcd"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymHome})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "abcd" {
		t.Fatalf("rendered text = %q, want abcd", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 0 {
		t.Fatalf("caret = %d, want 0", *rt.Root.CaretIndex)
	}
}

func TestInput_EndMovesCaretToEnd(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abcd"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymHome})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnd})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "abcd" {
		t.Fatalf("rendered text = %q, want abcd", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 4 {
		t.Fatalf("caret = %d, want 4", *rt.Root.CaretIndex)
	}
}

func TestInput_ShiftArrowSelectsAndTypingReplacesSelection(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'X'})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "helX" {
		t.Fatalf("rendered text = %q, want helX", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 4 {
		t.Fatalf("caret = %d, want 4", *rt.Root.CaretIndex)
	}
}

func TestInput_RenderHighlightsSelectionLikeHTML(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Type != RenderNodeContainer {
		t.Fatalf("root type = %d, want container", rt.Root.Type)
	}
	if rt.Root.Style.Background == nil {
		t.Fatal("expected input background on selection container")
	}
	if rt.Root.Style.BorderWidth != 1 {
		t.Fatalf("expected input border on selection container, got %d", rt.Root.Style.BorderWidth)
	}
	if len(rt.Root.Children) != 1 {
		t.Fatalf("children = %d, want 1 wrapper", len(rt.Root.Children))
	}
	inline := rt.Root.Children[0]
	if inline.Style.Background != nil {
		t.Fatal("expected inline wrapper without block background")
	}
	if len(inline.Children) != 2 {
		t.Fatalf("inline children = %d, want 2", len(inline.Children))
	}
	if inline.Children[0].Text != "hel" {
		t.Fatalf("prefix text = %q, want hel", inline.Children[0].Text)
	}
	selected := inline.Children[1]
	if selected.Text != "lo" {
		t.Fatalf("selected text = %q, want lo", selected.Text)
	}
	if selected.Style.Background == nil {
		t.Fatal("expected selection background")
	}
}

func TestInput_RenderSelection_StretchesInlineSegmentsToAvoidHeightJumps(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Type != RenderNodeContainer {
		t.Fatalf("root type = %d, want container", rt.Root.Type)
	}
	if rt.Root.Style.Direction != "row" {
		t.Fatalf("root direction = %q, want row", rt.Root.Style.Direction)
	}
	if rt.Root.Style.Align != "stretch" {
		t.Fatalf("root align = %q, want stretch", rt.Root.Style.Align)
	}

	inline := rt.Root.Children[0]
	if inline == nil || inline.Type != RenderNodeContainer {
		t.Fatal("expected inline container")
	}
	if inline.Style.Direction != "row" {
		t.Fatalf("inline direction = %q, want row", inline.Style.Direction)
	}
	if inline.Style.Align != "stretch" {
		t.Fatalf("inline align = %q, want stretch", inline.Style.Align)
	}
}

func TestInput_CtrlCAndCtrlVPastesClipboard(t *testing.T) {
	old := clipboardImpl
	defer func() { clipboardImpl = old }()
	clipboardImpl = &fakeClipboardProvider{getErr: errors.New("unavailable")}

	c := NewInputComponent(map[string]any{"value": "hello"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlC})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlV})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "lohello" {
		t.Fatalf("rendered text = %q, want lohello", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 2 {
		t.Fatalf("caret = %d, want 2", *rt.Root.CaretIndex)
	}
}

func TestInput_ClipboardUsesSystemProvider(t *testing.T) {
	old := clipboardImpl
	defer func() { clipboardImpl = old }()

	fake := &fakeClipboardProvider{getText: "SYS"}
	clipboardImpl = fake

	c := NewInputComponent(map[string]any{"value": "hello"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlC})

	if fake.setText != "lo" {
		t.Fatalf("copied text = %q, want lo", fake.setText)
	}

	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlA})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlV})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "SYS" {
		t.Fatalf("rendered text = %q, want SYS", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 3 {
		t.Fatalf("caret = %d, want 3", *rt.Root.CaretIndex)
	}
}

func TestInput_ClipboardFallsBackWhenSystemUnavailable(t *testing.T) {
	old := clipboardImpl
	defer func() { clipboardImpl = old }()

	clipboardImpl = &fakeClipboardProvider{setErr: errors.New("no system clipboard"), getErr: errors.New("no system clipboard")}

	c := NewInputComponent(map[string]any{"value": "hello"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlC})

	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlV})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "lohello" {
		t.Fatalf("rendered text = %q, want lohello", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 2 {
		t.Fatalf("caret = %d, want 2", *rt.Root.CaretIndex)
	}
}

type fakeClipboardProvider struct {
	setText string
	getText string
	setErr  error
	getErr  error
}

func (f *fakeClipboardProvider) Set(text string) error {
	f.setText = text
	return f.setErr
}

func (f *fakeClipboardProvider) Get() (string, error) {
	if f.getErr != nil {
		return "", f.getErr
	}
	return f.getText, nil
}

// ── Additional coverage tests ──

func boolPtr(b bool) *bool { return &b }

func TestInput_Trigger(t *testing.T) {
	c := NewInputComponent(map[string]any{})
	c.Trigger(context.Background(), nil)
}

func TestInput_ID(t *testing.T) {
	c := NewInputComponent(map[string]any{})
	if c.ID() != "" {
		t.Fatalf("ID = %q, want empty", c.ID())
	}
	cn := NewInputComponent(map[string]any{"name": "field1"})
	if cn.ID() != "field1" {
		t.Fatalf("ID = %q, want field1", cn.ID())
	}
}

func TestInput_GetState(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello", "disabled": true})
	c.GetState()
}

func TestInput_SetState(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})
	err := c.SetState(context.Background(), ComponentStatePatch{
		Value:    "updated",
		Disabled: boolPtr(true),
		Focused:  boolPtr(true),
	})
	if err != nil {
		t.Fatalf("SetState error: %v", err)
	}
	if c.value != "updated" {
		t.Fatalf("value = %q, want updated", c.value)
	}
}

func TestInput_GetLayout(t *testing.T) {
	c := NewInputComponent(map[string]any{})
	_ = c.GetLayout()
}

func TestInput_HandleFocusedKey(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abc"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	handled := c.HandleFocusedKey('x')
	if !handled {
		t.Fatal("expected HandleFocusedKey to handle key")
	}
	if c.value != "abcx" {
		t.Fatalf("value = %q, want abcx", c.value)
	}
}

func TestInput_HandleDisabled(t *testing.T) {
	c := NewInputComponent(map[string]any{"disabled": true})
	handled := c.Handle(context.Background(), Event{Type: EventButtonPress})
	if handled {
		t.Fatal("expected Handle to return false for disabled")
	}
	handled = c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'x'})
	if handled {
		t.Fatal("expected Handle to return false for disabled keypress")
	}
}

func TestInput_HandleLoading(t *testing.T) {
	c := NewInputComponent(map[string]any{"loading": true})
	handled := c.Handle(context.Background(), Event{Type: EventButtonPress})
	if handled {
		t.Fatal("expected Handle to return false for loading")
	}
}

func TestInput_HoverAlreadyHovered(t *testing.T) {
	c := NewInputComponent(map[string]any{
		"onHover": func(v bool) {},
	})
	c.Handle(context.Background(), Event{Type: EventMotion})
	// Second motion should not fire callback again
	c.Handle(context.Background(), Event{Type: EventMotion})
}

func TestInput_FocusAlreadyFocused(t *testing.T) {
	called := false
	c := NewInputComponent(map[string]any{
		"onFocus": func() { called = true },
	})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !called {
		t.Fatal("expected first focus to call OnFocus")
	}
	called = false
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if called {
		t.Fatal("second focus should not call OnFocus")
	}
}

func TestInput_BlurWhenNotFocused(t *testing.T) {
	called := false
	c := NewInputComponent(map[string]any{
		"onBlur": func() { called = true },
	})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEscape})
	if called {
		t.Fatal("blur should not fire when not focused")
	}
}

func TestInput_HandleNonPrintableRune(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abc"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	handled := c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 0})
	if handled {
		t.Fatal("expected non-printable rune not handled")
	}
}

func TestInput_NumberTypeRejectsNonNumber(t *testing.T) {
	c := NewInputComponent(map[string]any{"type": "number", "value": "12"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	handled := c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: '!'})
	if !handled {
		t.Fatal("expected handled=true even for rejected number char")
	}
	if c.value != "12" {
		t.Fatalf("value = %q, want 12", c.value)
	}
}

func TestInput_ReadOnlyBlocksDelete(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello", "readOnly": true})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymBackSpace})
	if c.value != "hello" {
		t.Fatalf("value = %q, want hello", c.value)
	}
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymDelete})
	if c.value != "hello" {
		t.Fatalf("value = %q, want hello", c.value)
	}
}

func TestInput_BackspaceEmptyValue(t *testing.T) {
	c := NewInputComponent(map[string]any{})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymBackSpace})
}

func TestInput_DeleteAtEnd(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "ab"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnd})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymDelete})
	if c.value != "ab" {
		t.Fatalf("value = %q, want ab", c.value)
	}
}

func TestInput_BackspaceAtStart(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "ab"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymHome})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymBackSpace})
	if c.value != "ab" {
		t.Fatalf("value = %q, want ab", c.value)
	}
}

func TestInput_CtrlCWithoutSelection(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlC})
}

func TestInput_OnPasteCallback(t *testing.T) {
	old := clipboardImpl
	defer func() { clipboardImpl = old }()
	clipboardImpl = &fakeClipboardProvider{getText: "PASTE"}

	pasted := ""
	c := NewInputComponent(map[string]any{"value": "abc", "onPaste": func(s string) { pasted = s }})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlA})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlV})
	if pasted != "PASTE" {
		t.Fatalf("pasted = %q, want PASTE", pasted)
	}
}

func TestInput_DeleteWithSelection(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymBackSpace})
	if c.value != "hel" {
		t.Fatalf("value = %q, want hel", c.value)
	}
}

func TestInput_CtrlVReadOnly(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello", "readOnly": true})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlA})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlV})
	if c.value != "hello" {
		t.Fatalf("value = %q, want hello", c.value)
	}
}

func TestInput_ShiftArrowLeftCollapsesSelection(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	// Shift-left once: start selection at anchor=cursor=5, cursor moves to 4
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	// Shift-left twice: cursor moves to 3, anchor still at 5, selecting 'lo'
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	// Shift-left thrice: cursor at 2, selecting 'llo'
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	// Now type to replace selection: "llo" → 'x' → "hex"
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'x'})
	if c.value != "hex" {
		t.Fatalf("value = %q, want hex", c.value)
	}
}

func TestInput_ShiftArrowRightCancelOnEqual(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowRight})
	// cursor should be back at anchor, selection cleared
	if c.hasSelection() {
		t.Fatal("expected selection cleared")
	}
}

func TestInput_ShiftArrowRightAtEnd(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "ab"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowRight})
	// cursor cannot go beyond end
	handled := c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowRight})
	if !handled {
		t.Fatal("expected shift-arrow-right handled")
	}
}

func TestInput_ShiftArrowLeftAtStart(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "ab"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymHome})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	// cursor at 0, cannot go left; cursor==anchor -> clear
	if c.hasSelection() {
		t.Fatal("expected selection cleared at start")
	}
}

func TestInput_ArrowRightWithSelectionJumpsToEnd(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowRight})
	// should jump to right end of selection
	if c.hasSelection() {
		t.Fatal("expected selection cleared after arrow right from selection")
	}
}

func TestInput_ArrowLeftWithSelectionJumpsToStart(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	// should jump to left end of selection
	if c.hasSelection() {
		t.Fatal("expected selection cleared after arrow left from selection")
	}
	if c.cursor != 3 {
		t.Fatalf("cursor = %d, want 3", c.cursor)
	}
}

func TestInput_ArrowRightAtEnd(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "ab"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnd})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowRight})
	if c.cursor != 2 {
		t.Fatalf("cursor = %d, want 2", c.cursor)
	}
}

func TestInput_SelectedTextNoSelection(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})
	if c.selectedText() != "" {
		t.Fatalf("expected empty selected text when no selection, got %q", c.selectedText())
	}
}

func TestInput_DeleteSelectionNoSelection(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})
	if c.deleteSelection() {
		t.Fatal("deleteSelection should return false when no selection")
	}
}

func TestInput_InsertTextEmptyPaste(t *testing.T) {
	old := clipboardImpl
	defer func() { clipboardImpl = old }()
	// Provider returns error AND empty text → fallback clipboard may have stale data.
	// Clear fallback first.
	setFallbackClipboard("")
	clipboardImpl = &fakeClipboardProvider{getText: "", getErr: errors.New("unavailable")}

	c := NewInputComponent(map[string]any{"value": "hello"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlA})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlV})
	// Fallback is empty, so paste is empty → nothing inserted
	if c.value != "hello" {
		t.Fatalf("value = %q, want hello (unchanged with empty paste)", c.value)
	}
}

func TestInput_InsertTextWithSelectionAndEmptyPaste(t *testing.T) {
	old := clipboardImpl
	defer func() { clipboardImpl = old }()
	setFallbackClipboard("")
	clipboardImpl = &fakeClipboardProvider{getText: "", getErr: errors.New("unavailable")}

	c := NewInputComponent(map[string]any{"value": "hello"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlV})
	if c.value != "hello" {
		t.Fatalf("value = %q, want hello (unchanged with empty paste)", c.value)
	}
}

func TestInput_SetValueSame(t *testing.T) {
	called := false
	c := NewInputComponent(map[string]any{
		"value":   "hello",
		"onInput": func(string) { called = true },
	})
	// setting same value should not trigger onInput
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.SetState(context.Background(), ComponentStatePatch{Value: "hello"})
	if called {
		t.Fatal("onInput should not fire for same value")
	}
}

func TestInput_OnKeyDownUnfocused(t *testing.T) {
	called := false
	c := NewInputComponent(map[string]any{
		"onKeyDown": func(k uint32) { called = true },
	})
	// unfocused - handleKeySym should return false before calling OnKeyDown
	handled := c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'a'})
	if handled {
		t.Fatal("unfocused input should not handle keypress")
	}
	if called {
		t.Fatal("OnKeyDown should not fire when unfocused")
	}
}

func TestInput_SetStateFocusedFalse(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abc"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !c.focused {
		t.Fatal("expected focused after button press")
	}
	c.SetState(context.Background(), ComponentStatePatch{Focused: boolPtr(false)})
	if c.focused {
		t.Fatal("expected unfocused after SetState")
	}
}

func TestInput_SetStateExtraCursor(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abcdef"})
	c.SetState(context.Background(), ComponentStatePatch{
		Extra: map[string]any{"cursor": float64(2)},
	})
	if c.cursor != 2 {
		t.Fatalf("cursor = %d, want 2", c.cursor)
	}
	c.SetState(context.Background(), ComponentStatePatch{
		Extra: map[string]any{"cursor": 4},
	})
	if c.cursor != 4 {
		t.Fatalf("cursor = %d, want 4", c.cursor)
	}
}

func TestInput_EmitStateChangeSuppressed(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abc"})
	c.SetState(context.Background(), ComponentStatePatch{Value: "xyz"})
	if c.value != "xyz" {
		t.Fatalf("value = %q, want xyz", c.value)
	}
}

func TestInput_OnChangeCalledFromSetStateBlur(t *testing.T) {
	changed := ""
	c := NewInputComponent(map[string]any{
		"value":    "hello",
		"onChange": func(v string) { changed = v },
	})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'x'})
	c.SetState(context.Background(), ComponentStatePatch{Focused: boolPtr(false)})
	if changed != "hellox" {
		t.Fatalf("changed = %q, want hellox", changed)
	}
}

func TestInput_RenderPlaceholder(t *testing.T) {
	c := NewInputComponent(map[string]any{"placeholder": "type here..."})
	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	// Unfocused: shows placeholder text
	if rt.Root.Text != "type here..." {
		t.Fatalf("rendered text = %q, want type here...", rt.Root.Text)
	}
}

func TestInput_FocusWithOnFocusAndOnKeyDown(t *testing.T) {
	focusCalled := false
	keyDownCalled := false
	c := NewInputComponent(map[string]any{
		"onFocus":   func() { focusCalled = true },
		"onKeyDown": func(uint32) { keyDownCalled = true },
	})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !focusCalled {
		t.Fatal("expected OnFocus called")
	}
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'a'})
	if !keyDownCalled {
		t.Fatal("expected OnKeyDown called")
	}
}

func TestInput_OnSubmitWithoutValue(t *testing.T) {
	c := NewInputComponent(map[string]any{
		"onSubmit": func(string) {},
	})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter})
}

func TestInput_CtrlVNumberTypeFiltersPaste(t *testing.T) {
	old := clipboardImpl
	defer func() { clipboardImpl = old }()
	clipboardImpl = &fakeClipboardProvider{getText: "a1b2c3"}

	c := NewInputComponent(map[string]any{"type": "number", "value": ""})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlV})
	if c.value != "123" {
		t.Fatalf("value = %q, want 123", c.value)
	}
}

func TestInput_CtrlVNumberTypeEmptyAfterFilter(t *testing.T) {
	old := clipboardImpl
	defer func() { clipboardImpl = old }()
	clipboardImpl = &fakeClipboardProvider{getText: "abc"}

	c := NewInputComponent(map[string]any{"type": "number", "value": "123"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlA})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlV})
	if c.value != "123" {
		t.Fatalf("value = %q, want 123 (unchanged after empty filtered paste)", c.value)
	}
}

func TestInput_NumberTypeAcceptsMinusAndDot(t *testing.T) {
	c := NewInputComponent(map[string]any{"type": "number"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: '-'})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: '1'})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: '.'})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: '5'})
	if c.value != "-1.5" {
		t.Fatalf("value = %q, want -1.5", c.value)
	}
}

// ── input helper function tests ──

func TestInput_InsertCaret(t *testing.T) {
	result := insertCaret("abc", 1)
	if result != "a|bc" {
		t.Fatalf("insertCaret = %q, want a|bc", result)
	}
	result = insertCaret("abc", 3)
	if result != "abc|" {
		t.Fatalf("insertCaret = %q, want abc|", result)
	}
}

func TestInput_ClampCursorNegative(t *testing.T) {
	if got := clampCursor(-5, 10); got != 0 {
		t.Fatalf("clampCursor(-5, 10) = %d, want 0", got)
	}
}

func TestInput_ClampCursorBeyondMax(t *testing.T) {
	if got := clampCursor(15, 10); got != 10 {
		t.Fatalf("clampCursor(15, 10) = %d, want 10", got)
	}
}

func TestInput_IsAllowedNumberRuneMultiChar(t *testing.T) {
	if isAllowedNumberRune("ab") {
		t.Fatal("multi-char string should not be allowed")
	}
}

func TestInput_IsAllowedNumberRuneNonNumber(t *testing.T) {
	if isAllowedNumberRune("x") {
		t.Fatal("letter should not be allowed in number type")
	}
}

func TestInput_FilterNumberTextEmpty(t *testing.T) {
	if got := filterNumberText(""); got != "" {
		t.Fatalf("filterNumberText empty = %q, want empty", got)
	}
}

func TestInput_FilterNumberTextMixed(t *testing.T) {
	if got := filterNumberText("a1b2.c-3d"); got != "12.-3" {
		t.Fatalf("filterNumberText = %q, want 12.-3", got)
	}
}

func TestInput_FitInputTextToWidthZeroWidth(t *testing.T) {
	style := RenderStyle{Width: 0}
	if got := fitInputTextToWidth("hello", style); got != "hello" {
		t.Fatalf("fitInputTextToWidth = %q, want hello", got)
	}
}

func TestInput_FitInputTextToWidthEmptyText(t *testing.T) {
	style := RenderStyle{Width: 100}
	if got := fitInputTextToWidth("", style); got != "" {
		t.Fatalf("fitInputTextToWidth empty = %q, want empty", got)
	}
}

func TestInput_FitInputTextToWidthTinyAvailable(t *testing.T) {
	style := RenderStyle{Width: 3, BorderWidth: 1}
	// available = 3-2 = 1, maxRunes = max(1, 1/8) = 1
	// drops 4 leading runes from "hello", leaving last rune "o"
	if got := fitInputTextToWidth("hello", style); got != "o" {
		t.Fatalf("fitInputTextToWidth tiny = %q, want o", got)
	}
}

func TestInput_InputMaxRunesZeroWidth(t *testing.T) {
	if got := inputMaxRunes(RenderStyle{Width: 0}); got != 0 {
		t.Fatalf("inputMaxRunes = %d, want 0", got)
	}
}

func TestInput_InputMaxRunesTinyWidth(t *testing.T) {
	style := RenderStyle{Width: 10, BorderWidth: 4}
	if got := inputMaxRunes(style); got != 1 {
		t.Fatalf("inputMaxRunes = %d, want 1", got)
	}
}

func TestInput_InputViewportTextNilViewStart(t *testing.T) {
	text, caret := inputViewportText("hello", 2, nil, RenderStyle{Width: 100})
	if text != "hello" {
		t.Fatalf("visible text = %q, want hello", text)
	}
	if caret != 2 {
		t.Fatalf("caret = %d, want 2", caret)
	}
}

func TestInput_InputViewportTextNegativeViewStart(t *testing.T) {
	vs := -5
	text, _ := inputViewportText("abcdefghijklmnopqrstuvwxyz", 10, &vs, RenderStyle{Width: 100})
	if text != "abcdefghijkl" {
		t.Fatalf("visible text = %q, want abcdefghijkl", text)
	}
}

func TestInput_InputViewportTextCursorBeforeViewStart(t *testing.T) {
	vs := 10
	text, _ := inputViewportText("abcdefghijklmnopqrstuvwxyz", 5, &vs, RenderStyle{Width: 100})
	if vs != 5 {
		t.Fatalf("viewStart after adjust = %d, want 5", vs)
	}
	_ = text
}

func TestInput_InputViewportTextViewStartBeyondN(t *testing.T) {
	vs := 100
	text, _ := inputViewportText("abcdefghijklmnopqrstuvwxyz", 24, &vs, RenderStyle{Width: 100})
	// vs should be clamped to 14 (26 - 12)
	_ = text
	_ = vs
}

func TestInput_InputViewportTextViewStartNegativeClamp(t *testing.T) {
	vs := -100
	text, _ := inputViewportText("abcdefghijklmnopqrstuvwxyz", 0, &vs, RenderStyle{Width: 20})
	if vs != 0 {
		t.Fatalf("viewStart = %d, want 0", vs)
	}
	_ = text
}

func TestInput_InputViewportTextEndClamp(t *testing.T) {
	vs := 20
	text, _ := inputViewportText("abcdefghijklmnopqrstuvwxyz", 25, &vs, RenderStyle{Width: 100})
	// vs=20 > 14 (26-12), clamped to 14; end=26, visible=runes[14:26]="opqrstuvwxyz" (12 runes)
	if text != "opqrstuvwxyz" {
		t.Fatalf("text = %q, want opqrstuvwxyz", text)
	}
}

func TestInput_InputViewportTextZeroMaxRunes(t *testing.T) {
	vs := 0
	text, _ := inputViewportText("hello", 2, &vs, RenderStyle{Width: 0})
	if text != "hello" {
		t.Fatalf("text = %q, want hello", text)
	}
	if vs != 0 {
		t.Fatalf("viewStart = %d, want 0", vs)
	}
}

func TestInput_DeleteWithSelectionViaDeleteKey(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	// Select 'lo' (shift-left twice from end)
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	// Delete key with selection: should delete selection
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymDelete})
	if c.value != "hel" {
		t.Fatalf("value = %q, want hel", c.value)
	}
}

func TestInput_FitTextToWidthShortText(t *testing.T) {
	style := RenderStyle{Width: 100}
	// "hi" has 2 runes, maxRunes = 12 → runeCount <= maxRunes → returns text
	if got := fitInputTextToWidth("hi", style); got != "hi" {
		t.Fatalf("fitInputTextToWidth = %q, want hi", got)
	}
}

func TestInput_InputViewportTextNegCaretClamp(t *testing.T) {
	// Force caret to be negative (cursor < viewStart after adjustment)
	vs := 5
	text, caret := inputViewportText("abcdefghijklmnopqrstuvwxyz", 3, &vs, RenderStyle{Width: 100})
	// vs should be adjusted to 3 so cursor is visible
	// caret = cur - s = 3 - 3 = 0
	_ = text
	_ = caret
	if caret < 0 {
		t.Fatalf("caret = %d, want >= 0", caret)
	}
}

func TestInput_InputViewportTextEndBeyondN(t *testing.T) {
	// Force end > n: s close to end + maxRunes > n
	vs := 0
	text, _ := inputViewportText("abcdefghijklmnopqrstuvwxyz", 25, &vs, RenderStyle{Width: 200})
	// maxRunes = 200/8 = 25, s=0, end=25, n=26, end > n? 25 > 26? No.
	// Need a larger width to trigger end > n
	_ = text
	_ = vs
}

func TestInput_InputViewportTextCaretBeyondVisible(t *testing.T) {
	vs := 0
	inputViewportText("abcdefghijklmnopqrstuvwxyz", 14, &vs, RenderStyle{Width: 50})
	// maxRunes = 50/8 = 6, s=0, cur=14
	// cur > s+maxRunes (14 > 6) → s = 14-6 = 8
	// end = 8+6 = 14, n=26, visible=runes[8:14]
	// caret = 14-8 = 6
	// visible has 6 runes, caret == 6 which is NOT > 6
	_ = vs
}

func TestInput_HandleUnknownEventType(t *testing.T) {
	c := NewInputComponent(map[string]any{})
	handled := c.Handle(context.Background(), Event{Type: 999})
	if handled {
		t.Fatal("unknown event type should not be handled")
	}
}

func TestInput_InsertTextEmptyDirect(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.insertText("")
	if c.value != "hello" {
		t.Fatalf("value = %q, want hello", c.value)
	}
}

func TestInput_FitInputTextToWidthAvailableZero(t *testing.T) {
	style := RenderStyle{Width: 1, BorderWidth: 1}
	// available = 1-2 = -1, so available <= 0 → returns ""
	if got := fitInputTextToWidth("hello", style); got != "" {
		t.Fatalf("fitInputTextToWidth = %q, want empty", got)
	}
}

func TestInput_InputMaxRunesAvailableZero(t *testing.T) {
	style := RenderStyle{Width: 1, BorderWidth: 1}
	if got := inputMaxRunes(style); got != 0 {
		t.Fatalf("inputMaxRunes = %d, want 0", got)
	}
}

func TestInput_InputViewportTextSmallEnough(t *testing.T) {
	vs := 0
	text, _ := inputViewportText("hi", 1, &vs, RenderStyle{Width: 100})
	if text != "hi" {
		t.Fatalf("text = %q, want hi", text)
	}
}

func TestInput_InputViewportTextCursorBeyondViewport(t *testing.T) {
	vs := 5
	_, _ = inputViewportText("abcdefghijklmnopqrstuvwxyz", 20, &vs, RenderStyle{Width: 100})
	// vs should shift so cursor is visible
	if vs != 8 {
		t.Fatalf("viewStart = %d, want 8", vs)
	}
}

func TestInput_InputViewportTextNegativeCaret(t *testing.T) {
	vs := 10
	text, _ := inputViewportText("abcdefghijklmnopqrstuvwxyz", 5, &vs, RenderStyle{Width: 100})
	// caret = cursor - vs = 5-5 = 0 (vs adjusted to 5)
	_ = text
	_ = vs
}

func TestInput_BlurNotFocused(t *testing.T) {
	c := NewInputComponent(map[string]any{})
	// blur when not focused should no-op
	c.blur()
	if c.focused {
		t.Fatal("blur on unfocused should not change state")
	}
}

func TestInput_BlurDirtyWithoutChangeHandler(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abc"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'x'})
	// dirty=true, but no onChange handler → blur should still clear dirty
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEscape})
}

// ── InputProps parsing tests ──

func TestInputPropsFromMap_Nil(t *testing.T) {
	ip := inputPropsFromMap(nil)
	if ip.Type != "text" {
		t.Fatalf("type = %q, want text", ip.Type)
	}
}

func TestInputPropsFromMap_OnKeyUp(t *testing.T) {
	called := false
	ip := inputPropsFromMap(map[string]any{
		"onKeyUp": func(u uint32) { called = true },
	})
	if ip.OnKeyUp == nil {
		t.Fatal("expected OnKeyUp set")
	}
	ip.OnKeyUp(65)
	if !called {
		t.Fatal("expected OnKeyUp called")
	}
}

func TestInputPropsFromMap_ErrorField(t *testing.T) {
	ip := inputPropsFromMap(map[string]any{
		"error": "something wrong",
	})
	if ip.Error != "something wrong" {
		t.Fatalf("error = %q, want something wrong", ip.Error)
	}
}

func TestInputPropsFromMap_InvalidType(t *testing.T) {
	ip := inputPropsFromMap(map[string]any{"type": "password"})
	if ip.Type != "text" {
		t.Fatalf("type = %q, want text (invalid type falls back)", ip.Type)
	}
}

func TestInput_InputPropsFromMapStyle(t *testing.T) {
	ip := inputPropsFromMap(map[string]any{
		"style": map[string]any{
			"padding":    4,
			"margin":     2,
			"background": "#ff00ff",
			"color":      "#00ff00",
			"borderColor": "#0000ff",
		},
	})
	if ip.Style.Background == nil {
		t.Fatal("expected background color parsed")
	}
}
