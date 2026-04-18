package components

import (
	"context"
	"time"
)

func RenderElementTree(ctx context.Context, root ElementSpec, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent) *RenderTree {
	app := NewApplication()
	defer app.Close()

	rootNode := BuildComponentTree(root, moduleOutputs, getModule)
	if rootNode == nil {
		return &RenderTree{Root: &RenderNode{Type: RenderNodeContainer}}
	}

	updatedTrees := make(chan *RenderTree, 1)
	app.OnUpdate = func() {
		tree := RenderNodeTree(app.Context(), rootNode)
		select {
		case updatedTrees <- tree:
		default:
			select {
			case <-updatedTrees:
			default:
			}
			updatedTrees <- tree
		}
	}

	loopCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go app.RunUpdateLoop(loopCtx)

	TriggerSubtree(app.Context(), rootNode, app.RequestUpdate)

	select {
	case tree := <-updatedTrees:
		if tree != nil {
			return tree
		}
	case <-ctx.Done():
	case <-time.After(100 * time.Millisecond):
	}

	if tree := RenderNodeTree(ctx, rootNode); tree != nil {
		return tree
	}

	return &RenderTree{Root: &RenderNode{Type: RenderNodeContainer}}
}
