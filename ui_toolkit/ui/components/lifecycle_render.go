package components

import (
	"context"
)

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
		_ = app.Stop()
	}()

	tree, err := app.Render(ctx)
	if err != nil || tree == nil {
		return &RenderTree{Root: &RenderNode{Type: RenderNodeContainer}}
	}
	return tree
}
