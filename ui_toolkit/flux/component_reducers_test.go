package flux

import (
	"testing"

	"ui_toolkit/ui/components"
)

func TestComponentStateReducerAppliesPatch(t *testing.T) {
	reducer := WithVersioning(Chain(ComponentStateReducer))
	store := NewStore(State{}, reducer)

	focused := true
	disabled := false
	store.Dispatch(InputSetStateAction("input.search", components.ComponentStatePatch{
		Value:    "hello",
		Focused:  &focused,
		Disabled: &disabled,
		Extra: map[string]any{
			"cursor": 5,
		},
	}))

	state := store.GetState()
	componentsRaw, ok := state.Data["components"].(map[string]components.ComponentState)
	if !ok {
		t.Fatalf("expected component map in store data")
	}
	comp, ok := componentsRaw["input.search"]
	if !ok {
		t.Fatalf("expected component state for input.search")
	}
	if comp.Value != "hello" {
		t.Fatalf("value = %v, want hello", comp.Value)
	}
	if !comp.Focused {
		t.Fatalf("expected focused true")
	}
	if comp.Extra == nil || comp.Extra["cursor"] != 5 {
		t.Fatalf("expected cursor in extra: %#v", comp.Extra)
	}
}
