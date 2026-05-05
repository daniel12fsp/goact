package flux

import (
	"reflect"
	"sort"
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

type StateSnapshot = State

type Listener func(StateSnapshot)
type Selector func(StateSnapshot) any
type SelectorEq func(prev, next any) bool
type SelectorListener func(selected any, state StateSnapshot)

type selectorSubscription struct {
	selector Selector
	eq       SelectorEq
	listener SelectorListener
	selected any
}

type Store struct {
	mu                sync.RWMutex
	state             State
	reducer           Reducer
	listeners         map[int]Listener
	selectorListeners map[int]*selectorSubscription
	nextID            int
}

func NewStore(initial State, reducer Reducer) *Store {
	if initial.Data == nil {
		initial.Data = make(map[string]any)
	}
	if reducer == nil {
		reducer = DefaultReducer
	}
	return &Store{
		state:             cloneState(initial),
		reducer:           reducer,
		listeners:         make(map[int]Listener),
		selectorListeners: make(map[int]*selectorSubscription),
	}
}

func DefaultReducer(prev State, action Action) State {
	return WithVersioning(func(s State, _ Action) State { return s })(prev, action)
}

func (s *Store) Dispatch(action Action) {
	s.DispatchBatch(action)
}

func (s *Store) DispatchBatch(actions ...Action) {
	if len(actions) == 0 {
		return
	}

	s.mu.Lock()
	next := s.state
	for _, action := range actions {
		next = s.reducer(next, action)
	}
	s.state = cloneState(next)
	snapshot := cloneState(s.state)
	listeners := orderedListeners(s.listeners)
	selectorCallbacks := s.collectSelectorCallbacksLocked(snapshot)
	s.mu.Unlock()

	for _, l := range listeners {
		if l != nil {
			l(snapshot)
		}
	}
	for _, cb := range selectorCallbacks {
		cb()
	}
}

func (s *Store) GetState() StateSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneState(s.state)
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

func (s *Store) SubscribeSelector(selector Selector, eq SelectorEq, listener SelectorListener) func() {
	if selector == nil || listener == nil {
		return func() {}
	}
	if eq == nil {
		eq = reflect.DeepEqual
	}

	s.mu.Lock()
	id := s.nextID
	s.nextID++
	s.selectorListeners[id] = &selectorSubscription{
		selector: selector,
		eq:       eq,
		listener: listener,
		selected: selector(cloneState(s.state)),
	}
	s.mu.Unlock()

	return func() {
		s.mu.Lock()
		delete(s.selectorListeners, id)
		s.mu.Unlock()
	}
}

func orderedListeners(listeners map[int]Listener) []Listener {
	ids := make([]int, 0, len(listeners))
	for id := range listeners {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	ordered := make([]Listener, 0, len(ids))
	for _, id := range ids {
		ordered = append(ordered, listeners[id])
	}
	return ordered
}

func (s *Store) collectSelectorCallbacksLocked(snapshot StateSnapshot) []func() {
	ids := make([]int, 0, len(s.selectorListeners))
	for id := range s.selectorListeners {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	callbacks := make([]func(), 0, len(ids))
	for _, id := range ids {
		sub := s.selectorListeners[id]
		if sub == nil || sub.selector == nil || sub.listener == nil {
			continue
		}
		nextSelected := sub.selector(snapshot)
		if sub.eq(sub.selected, nextSelected) {
			continue
		}
		sub.selected = nextSelected
		selected := nextSelected
		listener := sub.listener
		callbacks = append(callbacks, func() {
			listener(selected, snapshot)
		})
	}
	return callbacks
}

func cloneState(s State) State {
	cloned := s
	cloned.Data = cloneMap(s.Data)
	return cloned
}

func cloneMap(src map[string]any) map[string]any {
	if src == nil {
		return make(map[string]any)
	}
	dst := make(map[string]any, len(src))
	for k, v := range src {
		switch typed := v.(type) {
		case map[string]any:
			inner := make(map[string]any, len(typed))
			for ik, iv := range typed {
				inner[ik] = iv
			}
			dst[k] = inner
		default:
			dst[k] = v
		}
	}
	return dst
}
