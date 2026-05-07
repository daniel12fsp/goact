// Package flux provides a lightweight, type-safe Flux/Redux-style state management store.
//
// The store holds a single immutable State tree, updated via dispatched Actions through
// a chain of Reducers. Components subscribe to full-state or selector-based changes.
package flux

import (
	"reflect"
	"sort"
	"sync"
)

// Action represents an intent to change state, dispatched to the Store.
type Action struct {
	Type    string
	Payload any
	Meta    map[string]any
}

// State is the full application state tree held by the Store.
type State struct {
	Version    uint64
	LastAction Action
	Data       map[string]any
}

// Reducer is a pure function that returns the next State given the previous State
// and an Action.
type Reducer func(prev State, action Action) State

// StateSnapshot is an alias for State used when reading a point-in-time copy.
type StateSnapshot = State

// Listener is called with the full StateSnapshot on every dispatch.
type Listener func(StateSnapshot)

// Selector extracts a subset of data from a StateSnapshot.
type Selector func(StateSnapshot) any

// SelectorEq compares two selected values for equality to suppress no-op notifications.
type SelectorEq func(prev, next any) bool

// SelectorListener is notified only when a Selector's extracted value changes.
type SelectorListener func(selected any, state StateSnapshot)

type selectorSubscription struct {
	selector Selector
	eq       SelectorEq
	listener SelectorListener
	selected any
}

// Store is a thread-safe Flux state container. It holds the full State tree,
// reduces actions via a Reducer, and notifies registered listeners after each dispatch.
type Store struct {
	mu                sync.RWMutex
	state             State
	reducer           Reducer
	listeners         map[int]Listener
	selectorListeners map[int]*selectorSubscription
	nextID            int
}

// NewStore creates a Store with the given initial State and optional Reducer.
// If reducer is nil, DefaultReducer is used.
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

// DefaultReducer returns the previous state unchanged. It is used as a fallback
// when no custom Reducer is provided.
func DefaultReducer(prev State, action Action) State {
	return WithVersioning(func(s State, _ Action) State { return s })(prev, action)
}

// Dispatch sends a single Action through the Store's Reducer and notifies listeners.
func (s *Store) Dispatch(action Action) {
	s.DispatchBatch(action)
}

// DispatchBatch processes multiple Actions atomically (under a single lock) and
// notifies all listeners once after all Actions have been reduced.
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

// GetState returns a cloned snapshot of the current State tree.
func (s *Store) GetState() StateSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneState(s.state)
}

// Subscribe registers a Listener that receives the full StateSnapshot on every dispatch.
// Returns an unsubscribe function.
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

// SubscribeSelector registers a listener that fires only when the selected value changes.
// If eq is nil, reflect.DeepEqual is used. Returns an unsubscribe function.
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
