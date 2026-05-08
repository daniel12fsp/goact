package ui

import (
	"context"

	dsl "toolkit/dsl"
	"toolkit/flux"
	"toolkit/ui/components"
)

// RuntimeProvider is implemented by the app runtime to supply the render tree.
type RuntimeProvider interface {
	Render(context.Context) (*components.RenderTree, error)
	RuntimeRoot() dsl.Element
}

// FluxStoreProvider optionally provides a flux store.
type FluxStoreProvider interface {
	FluxStore() *flux.Store
}

// ComponentRegistrarProvider optionally registers components with the framework.
type ComponentRegistrarProvider interface {
	RegisterComponents(registrar components.ComponentRegistrar)
}

// runtimeWindowSetter allows the runtime to forward the native window handle.
type runtimeWindowSetter interface {
	SetRuntimeWindow(window any, barHeight int)
}

// runtimeEventDispatcher dispatches events to named modules.
type runtimeEventDispatcher interface {
	DispatchModuleEvent(ctx context.Context, moduleName, payload string) bool
}

// runtimeModuleOffsetSetter sets the x-offset for a module (used by traybar).
type runtimeModuleOffsetSetter interface {
	SetModuleOffset(moduleName string, x int)
}

// componentNodeTreeProvider exposes the live component tree for event bubbling.
type componentNodeTreeProvider interface {
	ComponentNodeTree() *components.Node
}

// runtimeWindowGeometryProvider supplies window size and centering info.
type runtimeWindowGeometryProvider interface {
	RuntimeWindowGeometry(tree *components.RenderTree) (width int, height int, center bool)
}

// screenSizeProvider provides screen dimensions.
type screenSizeProvider interface {
	GetScreenSize() (width int, height int)
}
