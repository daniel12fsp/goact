package demo

import (
	dsl "toolkit/dsl"
	"toolkit/flux"
	tkruntime "toolkit/runtime"
	uicomponent "toolkit/ui/components"
)

func defaultAppFactory(root dsl.Element) runtimeApp {
	return uicomponent.NewApp(tkruntime.ToElementSpec(root))
}

// Runtime manages the demo application lifecycle.
type Runtime struct {
	*tkruntime.Core
}

// NewRuntime creates a demo runtime with the default factory.
func NewRuntime(onClose func()) *Runtime {
	return NewRuntimeWithDeps(onClose, nil)
}

// NewRuntimeWithDeps creates a demo runtime with a custom factory.
func NewRuntimeWithDeps(onClose func(), factory appFactory) *Runtime {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer, flux.FocusReducer)))
	root := RenderRoot(onClose, store)
	if factory == nil {
		factory = defaultAppFactory
	}

	core := tkruntime.NewCore(root, tkruntime.Options{
		Store: store,
		Factory: func(root dsl.Element) tkruntime.App {
			return factory(root)
		},
	})
	return &Runtime{Core: core}
}

// RuntimeWindowGeometry returns window geometry.
func (r *Runtime) RuntimeWindowGeometry(_ *uicomponent.RenderTree) (int, int, bool) {
	return 1920, 1080, false
}
