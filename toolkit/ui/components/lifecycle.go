package components

import (
	"context"
	"sync"
)

// TriggerSubtree recursively triggers every component in the subtree.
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

// TriggerNodeOnce triggers a component exactly once per application lifetime
// using a sync.Once stored on the application.
func TriggerNodeOnce(app *Application, node *Node) {
	if app == nil || node == nil || node.Component == nil {
		return
	}
	raw, _ := app.triggerOnce.LoadOrStore(node, &sync.Once{})
	once, ok := raw.(*sync.Once)
	if !ok {
		return
	}
	once.Do(func() {
		node.Component.Trigger(app.Context(), app.RequestUpdate)
	})
}

// CleanupSubtree recursively calls Stop on every component in the subtree.
func CleanupSubtree(root *Node) {
	if root == nil {
		return
	}
	for _, child := range root.Children {
		CleanupSubtree(child)
	}
}
