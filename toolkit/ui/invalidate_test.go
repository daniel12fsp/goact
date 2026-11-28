package ui

import (
	"testing"

	"toolkit/flux"
)

func TestResourceInvalidationRequestsEveryRedraw(t *testing.T) {
	store := flux.NewStore(flux.State{}, nil)
	rt, err := NewFrameworkRuntime(&storeProvider{store: store}, FrameworkDeps{
		Backend: testBackend{}, FontManager: &testFontManager{}, CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := rt.Close(); err != nil {
			t.Error(err)
		}
	}()
	for range 3 {
		store.Dispatch(flux.Action{Type: flux.ActionInvalidate})
		select {
		case <-rt.renderReqCh:
		default:
			t.Fatal("repeated resource completion did not request redraw")
		}
	}
}
