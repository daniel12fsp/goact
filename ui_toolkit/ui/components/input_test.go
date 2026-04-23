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
