package demo

import (
	"context"

	dsl "ui_toolkit/dsl"
	uicomponent "ui_toolkit/ui/components"
)

// runtimeApp abstracts the UI app lifecycle.
type runtimeApp interface {
	Start(context.Context) error
	Stop() error
	Render(context.Context) (*uicomponent.RenderTree, error)
	SetComponentRegistrar(uicomponent.ComponentRegistrar)
	RegisterComponents()
}

// appFactory creates an app from a DSL root element.
type appFactory func(root dsl.Element) runtimeApp
