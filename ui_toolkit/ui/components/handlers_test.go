package components

import (
	"testing"
	"time"
)

func TestClickHandler_InvokeRunsHandler(t *testing.T) {
	h := NewClickHandler()
	called := make(chan struct{}, 1)
	h.Register("payload", func() {
		called <- struct{}{}
	})

	h.Invoke("payload")

	select {
	case <-called:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("expected click handler to be called")
	}
}

func TestDefaultClickHandler_RegisterAndHas(t *testing.T) {
	ResetClickHandlers()
	RegisterClickHandler("hello", func() {})
	if !HasClickHandler("hello") {
		t.Fatal("expected default click handler to contain payload")
	}
}
