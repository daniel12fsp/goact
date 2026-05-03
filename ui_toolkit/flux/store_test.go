package flux

import "testing"

func TestStoreDispatchIncrementsVersion(t *testing.T) {
	store := NewStore(State{}, nil)

	store.Dispatch(Action{Type: "test"})
	state := store.GetState()
	if state.Version != 1 {
		t.Fatalf("version = %d, want 1", state.Version)
	}
	if state.LastAction.Type != "test" {
		t.Fatalf("last action type = %q", state.LastAction.Type)
	}
}

func TestStoreSubscribe(t *testing.T) {
	store := NewStore(State{}, nil)
	called := 0
	unsub := store.Subscribe(func(State) {
		called++
	})

	store.Dispatch(Action{Type: "a"})
	unsub()
	store.Dispatch(Action{Type: "b"})

	if called != 1 {
		t.Fatalf("listener called %d times, want 1", called)
	}
}

func TestChainReducers(t *testing.T) {
	r1 := func(prev State, _ Action) State {
		next := prev
		next.Data["a"] = 1
		return next
	}
	r2 := func(prev State, _ Action) State {
		next := prev
		next.Data["b"] = 2
		return next
	}

	store := NewStore(State{}, WithVersioning(Chain(r1, r2)))
	store.Dispatch(Action{Type: "x"})
	state := store.GetState()
	if state.Data["a"] != 1 || state.Data["b"] != 2 {
		t.Fatalf("unexpected data: %#v", state.Data)
	}
}
