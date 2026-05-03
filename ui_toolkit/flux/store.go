package flux

import (
	"sync"
)

type Action struct {
	Type    string
	Payload any
	Meta    map[string]any
}

type State struct {
	Version    uint64
	LastAction Action
	Data       map[string]any
}

type Reducer func(prev State, action Action) State

type Listener func(State)

type Store struct {
	mu        sync.RWMutex
	state     State
	reducer   Reducer
	listeners map[int]Listener
	nextID    int
}

func NewStore(initial State, reducer Reducer) *Store {
	if initial.Data == nil {
		initial.Data = make(map[string]any)
	}
	if reducer == nil {
		reducer = DefaultReducer
	}
	return &Store{
		state:     initial,
		reducer:   reducer,
		listeners: make(map[int]Listener),
	}
}

func DefaultReducer(prev State, action Action) State {
	return WithVersioning(func(s State, _ Action) State { return s })(prev, action)
}

func (s *Store) Dispatch(action Action) {
	s.mu.Lock()
	next := s.reducer(s.state, action)
	s.state = next
	listeners := make([]Listener, 0, len(s.listeners))
	for _, l := range s.listeners {
		listeners = append(listeners, l)
	}
	s.mu.Unlock()

	for _, l := range listeners {
		if l != nil {
			l(next)
		}
	}
}

func (s *Store) GetState() State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

func (s *Store) Subscribe(listener Listener) func() {
	if listener == nil {
		return func() {}
	}

	s.mu.Lock()
	id := s.nextID
	s.nextID++
	s.listeners[id] = listener
	s.mu.Unlock()

	return func() {
		s.mu.Lock()
		delete(s.listeners, id)
		s.mu.Unlock()
	}
}
