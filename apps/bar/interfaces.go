package bar

import (
	"context"

	module "bar/components"
	dsl "ui_toolkit/dsl"
	uicomponent "ui_toolkit/ui/components"
)

// runtimeApp abstracts the UI app lifecycle.
type runtimeApp interface {
	Start(context.Context) error
	Stop() error
	Render(context.Context) (*uicomponent.RenderTree, error)
	SetModuleHostFactory(func(string) uicomponent.ModuleHost)
	SetComponentRegistrar(uicomponent.ComponentRegistrar)
	RegisterComponents()
}

// runtimeModuleHost extends ModuleHost with window/height setters.
type runtimeModuleHost interface {
	uicomponent.ModuleHost
	SetWindow(module.WindowHandle)
	SetBarHeight(int)
}

// trayOffsetModule allows setting an x-offset (used by traybar).
type trayOffsetModule interface {
	SetXOffset(offset int)
}

// appFactory creates an app from a DSL root element.
type appFactory func(root dsl.Element) runtimeApp
