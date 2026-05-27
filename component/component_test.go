package component

import (
	"testing"

	"toolkit/render"
)

type viewProps struct {
	Label string
	Count int
}

type viewComponent struct {
	ComponentBase
	props viewProps
}

func (v *viewComponent) Render() render.RenderNode {
	return render.RenderNode{
		Kind: render.KindView,
		Actions: map[string]render.ActionID{
			"label": render.ActionID(v.props.Label),
		},
	}
}

func TestInternalRenderWrapsRoot(t *testing.T) {
	t.Parallel()

	var mounted bool
	c := &viewComponent{props: viewProps{Label: "hello", Count: 1}}
	c.ComponentBase = NewComponentBase()
	c.Scope().SetOnMount(func() { mounted = true })

	node := c.Render()
	got := c.InternalRender(node)

	if !mounted {
		t.Error("expected InternalRender to fire mount callback")
	}
	if got.Kind != render.KindView {
		t.Errorf("expected KindView, got %v", got.Kind)
	}
	if got.Actions["label"] != render.ActionID("hello") {
		t.Errorf("expected Actions[label]=hello, got %v", got.Actions["label"])
	}
}

func TestInternalRenderIdempotentMount(t *testing.T) {
	t.Parallel()

	var mountCount int
	c := &viewComponent{props: viewProps{Label: "x"}}
	c.ComponentBase = NewComponentBase()
	c.Scope().SetOnMount(func() { mountCount++ })

	node := c.Render()
	c.InternalRender(node) // first call fires mount
	c.InternalRender(node) // second call must not fire mount again

	if mountCount != 1 {
		t.Errorf("expected mount to fire exactly once, got %d", mountCount)
	}
}
