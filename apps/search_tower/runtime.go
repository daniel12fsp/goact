package searchtower

import (
	"search_tower/tabs"
	dsl "toolkit/dsl"
	"toolkit/flux"
	tkruntime "toolkit/runtime"
	uicomponent "toolkit/ui/components"
)

func defaultAppFactory(root dsl.Element) runtimeApp {
	return uicomponent.NewApp(tkruntime.ToElementSpec(root))
}

// Runtime manages the search tower application lifecycle.
type Runtime struct {
	*tkruntime.Core
	controller *SearchTower
}

// NewRuntime creates a new search tower runtime with the default factory.
func NewRuntime(config Config, history []HistoryEntry, sources map[string]tabs.TabSource) *Runtime {
	return NewRuntimeWithDeps(config, history, sources, nil)
}

// NewRuntimeWithCloseHandler requests shutdown after selection or on Escape.
func NewRuntimeWithCloseHandler(config Config, history []HistoryEntry, sources map[string]tabs.TabSource, closeHandler func()) *Runtime {
	return newRuntime(config, history, sources, nil, closeHandler)
}

// NewRuntimeWithDeps creates a search tower runtime with a custom factory.
func NewRuntimeWithDeps(config Config, history []HistoryEntry, sources map[string]tabs.TabSource, factory appFactory) *Runtime {
	return newRuntime(config, history, sources, factory, nil)
}

func newRuntime(config Config, history []HistoryEntry, sources map[string]tabs.TabSource, factory appFactory, closeHandler func()) *Runtime {
	controller, ctrlErr := New(config, history, sources)
	_ = ctrlErr
	root := RenderRoot(config, &closingController{SearchTower: controller, closeHandler: closeHandler})
	if closeHandler != nil {
		root.Props["onKeyPress"] = func(event *dsl.KeyEvent) {
			if event.KeySym == uicomponent.KeySymEscape {
				closeHandler()
			}
		}
	}
	if factory == nil {
		factory = defaultAppFactory
	}

	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer, flux.FocusReducer)))
	core := tkruntime.NewCore(root, tkruntime.Options{
		Store: store,
		Factory: func(root dsl.Element) tkruntime.App {
			return factory(root)
		},
	})
	return &Runtime{Core: core, controller: controller}
}

// closingController keeps lifecycle policy outside the shared UI component.
type closingController struct {
	*SearchTower
	closeHandler func()
}

func (c *closingController) UISelect(item uicomponent.SearchTowerItem) {
	c.SearchTower.UISelect(item)
	if c.closeHandler != nil {
		c.closeHandler()
	}
}

// RegisterComponents registers the launcher and gives its query field initial focus.
func (r *Runtime) RegisterComponents(registrar uicomponent.ComponentRegistrar) {
	r.Core.RegisterComponents(registrar)
	if registrar != nil {
		r.FluxStore().Dispatch(flux.Action{Type: flux.ActionFocusSet, Payload: "search-query"})
	}
}

// Controller returns the SearchTower controller.
func (r *Runtime) Controller() *SearchTower {
	return r.controller
}

// RuntimeWindowGeometry returns the window geometry from root element properties.
func (r *Runtime) RuntimeWindowGeometry(_ *uicomponent.RenderTree) (int, int, bool) {
	root := r.RuntimeRoot()
	width := rootIntProp(root, "width", 0)
	height := rootIntProp(root, "height", 0)
	return width, height, true
}

func rootIntProp(root dsl.Element, key string, fallback int) int {
	if root.Props == nil {
		return fallback
	}
	v, ok := root.Props[key]
	if !ok {
		return fallback
	}
	if n, ok := positiveIntProp(v); ok {
		return n
	}
	return fallback
}

func positiveIntProp(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		if n > 0 {
			return n, true
		}
	case int32:
		if n > 0 {
			return int(n), true
		}
	case int64:
		if n > 0 {
			return int(n), true
		}
	case float64:
		if n > 0 {
			return int(n), true
		}
	}
	return 0, false
}
