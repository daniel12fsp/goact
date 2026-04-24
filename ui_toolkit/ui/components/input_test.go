package components

import (
	"context"
	"testing"
)

func TestInput_KeyPressTriggersOnChange(t *testing.T) {
	changed := ""
	c := NewInputComponent(map[string]any{
		"onChange": func(v string) { changed = v },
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
		"value":    "hello",
		"onChange": func(v string) { changed = v },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlA})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'x'})

	if changed != "x" {
		t.Fatalf("changed = %q, want x", changed)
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
