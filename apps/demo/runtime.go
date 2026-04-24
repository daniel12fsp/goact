package demo

import (
	"context"

	dsl "ui_toolkit/dsl"
	uicomponent "ui_toolkit/ui/components"
)

type Runtime struct {
	root dsl.Element
	app  *uicomponent.App
}

func NewRuntime(onClose func()) *Runtime {
	root := RenderRoot(onClose)
	return &Runtime{
		root: root,
		app:  uicomponent.NewApp(toElementSpec(root)),
	}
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

func (r *Runtime) RuntimeWindowGeometry(_ *uicomponent.RenderTree) (int, int, bool) {
	return 1920, 1080, false
}
