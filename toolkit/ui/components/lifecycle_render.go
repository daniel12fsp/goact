package components

import (
	"context"

	"toolkit/log"
)

// RenderElementTree builds a component tree from an element spec, renders it,
// and returns the resulting RenderTree.
func RenderElementTree(ctx context.Context, root ElementSpec, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, registrar ComponentRegistrar) *RenderTree {
	app := NewApp(root)
	app.SetModuleOutputs(moduleOutputs)
	app.SetModuleResolver(getModule)
	if registrar != nil {
		app.SetComponentRegistrar(registrar)
	}
	if err := app.Start(ctx); err != nil {
		return &RenderTree{Root: &RenderNode{Type: RenderNodeContainer}}
	}
	defer func() {
		if err := app.Stop(); err != nil {
			log.Error("components: app.Stop failed", "err", err)
		}
	}()

	tree, err := app.Render(ctx)
	if err != nil || tree == nil {
		return &RenderTree{Root: &RenderNode{Type: RenderNodeContainer}}
	}
	return tree
}
