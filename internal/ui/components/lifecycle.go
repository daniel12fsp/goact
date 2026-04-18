package components

import (
	"context"
	"sync"
)

func TriggerSubtree(ctx context.Context, root *Node, requestUpdate func()) {
	if root == nil {
		return
	}
	if root.Component != nil {
		root.Component.Trigger(ctx, requestUpdate)
	}
	for _, child := range root.Children {
		TriggerSubtree(ctx, child, requestUpdate)
	}
}

func TriggerNodeOnce(app *Application, node *Node) {
	if app == nil || node == nil || node.Component == nil {
		return
	}
	raw, _ := app.triggerOnce.LoadOrStore(node, &sync.Once{})
	once := raw.(*sync.Once)
	once.Do(func() {
		node.Component.Trigger(app.Context(), app.RequestUpdate)
	})
}

func CleanupSubtree(root *Node) {
	if root == nil {
		return
	}
	for _, child := range root.Children {
		CleanupSubtree(child)
	}
}
