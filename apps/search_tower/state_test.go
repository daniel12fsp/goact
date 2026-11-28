package searchtower

import (
	"reflect"
	"testing"

	"toolkit/flux"
)

func TestControllerReducerRejectsInvalidActions(t *testing.T) {
	reducer := controllerReducer(2)
	prev := flux.State{Data: map[string]any{controllerKey: controllerState{}}}
	for _, action := range []flux.Action{
		{Type: "search_tower/tab", Payload: "invalid"},
		{Type: "search_tower/selected", Payload: 12},
		{Type: "search_tower/sources", Payload: true},
		{Type: "unknown"},
	} {
		if got := reducer(prev, action); !reflect.DeepEqual(got, prev) {
			t.Fatalf("invalid action mutated state: %+v", action)
		}
	}
	if got := reducer(flux.State{}, flux.Action{Type: "search_tower/tab", Payload: 1}); got.Data != nil {
		t.Fatal("reducer created missing controller state")
	}
}
