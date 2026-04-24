package searchtower

import (
	"context"

	"my_bar_root/apps/search_tower/tabs"
	dsl "ui_toolkit/dsl"
	uicomponent "ui_toolkit/ui/components"
)

type Runtime struct {
	root       dsl.Element
	app        *uicomponent.App
	controller *SearchTower
}

func NewRuntime(config SearchTowerConfig, history []HistoryEntry, sources map[string]tabs.TabSource) *Runtime {
	controller, _ := New(config, history, sources)
	root := RenderRoot(config, controller)
	return &Runtime{
		root:       root,
		app:        uicomponent.NewApp(toElementSpec(root)),
		controller: controller,
	}
}

func (r *Runtime) Controller() *SearchTower {
	return r.controller
}

func (r *Runtime) RuntimeRoot() dsl.Element {
	return r.root
}

func (r *Runtime) Start(ctx context.Context) error {
	if r.app == nil {
		return nil
	}
	return r.app.Start(ctx)
}

func (r *Runtime) Stop() error {
	if r.app == nil {
		return nil
	}
	return r.app.Stop()
}

func (r *Runtime) Render(ctx context.Context) (*uicomponent.RenderTree, error) {
	if r.app == nil {
		return &uicomponent.RenderTree{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeContainer}}, nil
	}
	return r.app.Render(ctx)
}

func (r *Runtime) RuntimeWindowGeometry(tree *uicomponent.RenderTree) (int, int, bool) {
	const width = 100
	if tree == nil || tree.Root == nil {
		return width, 300, true
	}
	if hasDropdownContent(tree.Root) {
		return width, 600, true
	}
	return width, 300, true
}

func hasDropdownContent(node *uicomponent.RenderNode) bool {
	if node == nil {
		return false
	}
	if len(node.Children) > 2 {
		return true
	}
	for _, child := range node.Children {
		if hasDropdownContent(child) {
			return true
		}
	}
	return false
}
