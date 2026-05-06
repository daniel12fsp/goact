package components

import (
	"testing"
	"time"
)

func TestClickHandler_RegisterNilHandler(t *testing.T) {
	h := NewClickHandler()
	h.Register("", nil)
	if h.Has("empty") {
		t.Fatal("expected false for empty payload")
	}
}

func TestClickHandler_RegisterNilClickHandler(t *testing.T) {
	var h *ClickHandler
	h.Register("payload", func() {})
	// Should not panic
}

func TestClickHandler_InvokeNilClickHandler(t *testing.T) {
	var h *ClickHandler
	h.Invoke("payload")
	// Should not panic
}

func TestClickHandler_InvokeEmptyPayload(t *testing.T) {
	h := NewClickHandler()
	called := make(chan struct{}, 1)
	h.Register("ok", func() { called <- struct{}{} })
	h.Invoke("")
	// Should not panic or call anything for empty payload
	select {
	case <-called:
		t.Fatal("handler should not be invoked for empty payload")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestClickHandler_HasNilClickHandler(t *testing.T) {
	var h *ClickHandler
	if h.Has("payload") {
		t.Fatal("expected false for nil handler")
	}
}

func TestClickHandler_HasEmptyPayload(t *testing.T) {
	h := NewClickHandler()
	if h.Has("") {
		t.Fatal("expected false for empty payload")
	}
}

func TestClickHandler_ResetNilClickHandler(t *testing.T) {
	var h *ClickHandler
	h.Reset()
	// Should not panic
}

func TestClickHandler_ResetClearsAll(t *testing.T) {
	h := NewClickHandler()
	h.Register("a", func() {})
	h.Register("b", func() {})
	h.Reset()
	if h.Has("a") || h.Has("b") {
		t.Fatal("expected all handlers cleared after Reset")
	}
}

func TestClickHandler_InvokeNotFound(t *testing.T) {
	h := NewClickHandler()
	h.Invoke("nonexistent")
	// Should not panic
}

func TestClickHandler_RegisterOverwrite(t *testing.T) {
	h := NewClickHandler()
	called1 := make(chan struct{}, 1)
	called2 := make(chan struct{}, 1)
	h.Register("key", func() { called1 <- struct{}{} })
	h.Register("key", func() { called2 <- struct{}{} })
	h.Invoke("key")
	select {
	case <-called2:
	case <-called1:
		t.Fatal("expected second handler to be called, not first")
	case <-time.After(100 * time.Millisecond):
		t.Fatal("expected handler called")
	}
}
