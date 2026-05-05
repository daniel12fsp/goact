package flux

import (
	"testing"
)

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

func TestSubscribeSelectorOnlyOnChange(t *testing.T) {
	store := NewStore(State{}, WithVersioning(func(prev State, action Action) State {
		next := prev
		if next.Data == nil {
			next.Data = map[string]any{}
		}
		if action.Type == "set" {
			next.Data["value"] = action.Payload
		}
		return next
	}))

	called := 0
	last := any(nil)
	unsub := store.SubscribeSelector(
		func(s StateSnapshot) any { return s.Data["value"] },
		nil,
		func(selected any, _ StateSnapshot) {
			called++
			last = selected
		},
	)
	defer unsub()

	store.Dispatch(Action{Type: "noop"})
	store.Dispatch(Action{Type: "set", Payload: "a"})
	store.Dispatch(Action{Type: "set", Payload: "a"})
	store.Dispatch(Action{Type: "set", Payload: "b"})

	if called != 2 {
		t.Fatalf("selector listener called %d times, want 2", called)
	}
	if last != "b" {
		t.Fatalf("last = %v, want b", last)
	}
}

func TestDispatchBatchNotifiesOnce(t *testing.T) {
	store := NewStore(State{}, nil)
	called := 0
	store.Subscribe(func(StateSnapshot) { called++ })

	store.DispatchBatch(Action{Type: "a"}, Action{Type: "b"}, Action{Type: "c"})

	if called != 1 {
		t.Fatalf("listener called %d times, want 1", called)
	}
	if got := store.GetState().Version; got != 3 {
		t.Fatalf("version = %d, want 3", got)
	}
}

func TestGetStateReturnsSnapshot(t *testing.T) {
	store := NewStore(State{}, nil)
	store.Dispatch(Action{Type: "x"})

	s := store.GetState()
	s.Data["mutated"] = true

	again := store.GetState()
	if _, ok := again.Data["mutated"]; ok {
		t.Fatalf("store state was mutated through snapshot")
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
