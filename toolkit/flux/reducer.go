package flux

type ReducerFunc = Reducer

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
