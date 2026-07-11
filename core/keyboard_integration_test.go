package core_test

import (
	"context"
	"testing"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/input"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

func TestIntegration_KeyDownDispatchesWhenDuplicateFocusedNodeHandlerIsNotFirstRegion(t *testing.T) {
	keys := []string{"ArrowDown", "ArrowLeft", "ArrowUp", "ArrowRight", "Enter", "Escape"}

	for _, key := range keys {
		t.Run(key, func(t *testing.T) {
			const focused = "keyboard-target"
			binding := input.NewBindingOwned(input.Props{})
			dispatched := false

			root := ui.Col([]ui.Option{ui.WithInstanceKey("root")},
				ui.InputField("", 0, 0, 0, "",
					ui.WithInstanceKey(focused),
					ui.WithInputBinding(binding),
					ui.ItemWidth(100),
					ui.ItemHeight(20),
				),
				ui.Row([]ui.Option{
					ui.WithInstanceKey(focused),
					ui.OnKeyDown(func(evt render.Event) { dispatched = true }),
					ui.ItemWidth(100),
					ui.ItemHeight(20),
				}, ui.Text("focused handler")),
			)

			tree, _ := ui.Convert(root, context.Background(), nil, nil)
			_, regions := layout.LayoutNode(&tree.Root, flex.Rect{Width: 200, Height: 100})
			hits := make([]core.HitResult, len(regions))
			for i, region := range regions {
				hits[i] = core.HitResult{Target: render.InstanceKey("app"), Region: region}
			}

			pipeline := core.NewEventPipeline()
			pipeline.SetHandlerMap(tree.HandlerMap)
			pipeline.UpdateTree(hits)
			pipeline.FocusManager().Focus(render.InstanceKey(focused))

			pipeline.Process([]core.Event{{
				Type: core.EventKeyDown,
				Data: core.KeyEventData{Key: key},
			}}, render.InstanceKey("app"))

			if !dispatched {
				t.Fatalf("%s keydown was not dispatched to duplicate focused node with handler", key)
			}
		})
	}
}
