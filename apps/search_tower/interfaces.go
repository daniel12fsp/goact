package searchtower

import (
	"context"

	"my_bar_root/apps/search_tower/tabs"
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

// TabSourceFactory creates tab sources.
type TabSourceFactory interface {
	Create(tab Tab, entries []tabs.DesktopEntry, launcher func(string) error) tabs.TabSource
}
