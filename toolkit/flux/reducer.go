package flux

// ReducerFunc is an alias for the Reducer function type.
type ReducerFunc = Reducer

// Chain combines multiple Reducers into a single Reducer, applying them in order.
// Nil reducers in the chain are skipped.
func Chain(reducers ...Reducer) Reducer {
	return func(prev State, action Action) State {
		next := prev
		for _, reducer := range reducers {
			if reducer == nil {
				continue
			}
			next = reducer(next, action)
		}
		return next
	}
}

// WithVersioning wraps a base Reducer to auto-increment State.Version and record
// the last Action on every state transition. If base is nil, an identity reducer
// is used.
func WithVersioning(base Reducer) Reducer {
	if base == nil {
		base = func(prev State, _ Action) State { return prev }
	}
	return func(prev State, action Action) State {
		next := base(prev, action)
		next.Version++
		next.LastAction = action
		if next.Data == nil {
			next.Data = make(map[string]any)
		}
		return next
	}
}
