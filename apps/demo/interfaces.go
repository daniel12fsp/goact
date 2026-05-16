// Package demo provides the demo application.
package demo

import (
	"context"

	dsl "toolkit/dsl"
	uicomponent "toolkit/ui/components"
)

// runtimeApp abstracts the UI app lifecycle.
type runtimeApp interface {
	Start(context.Context) error
	Stop() error
	Render(context.Context) (*uicomponent.RenderTree, error)
	SetComponentRegistrar(uicomponent.ComponentRegistrar)
	RegisterComponents()
	ComponentNodeTree() *uicomponent.Node
}

// appFactory creates an app from a DSL root element.
type appFactory func(root dsl.Element) runtimeApp
