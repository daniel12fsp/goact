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

func (v *viewComponent) Render(ctx Context) render.RenderNode {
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

	node := c.Render(Context{})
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

	node := c.Render(Context{})
	c.InternalRender(node) // first call fires mount
	c.InternalRender(node) // second call must not fire mount again

	if mountCount != 1 {
		t.Errorf("expected mount to fire exactly once, got %d", mountCount)
	}
}

func TestNewSignalWithComponentLifecycle(t *testing.T) {
	t.Parallel()

	c := &viewComponent{props: viewProps{Label: "sigtest"}}
	c.ComponentBase = NewComponentBase()

	sig := NewSignal(c.Scope(), "count", 0)

	// Snapshot should reflect initial value.
	snaps := c.Scope().SnapshotSignals()
	if len(snaps) != 1 {
		t.Fatalf("expected 1 snapshot, got %d", len(snaps))
	}
	if snaps[0].Name != "count" {
		t.Errorf("expected name 'count', got %q", snaps[0].Name)
	}
	if snaps[0].Value != "0" {
		t.Errorf("expected value '0', got %q", snaps[0].Value)
	}

	// Update signal, snapshot must reflect new value.
	sig.Set(5)
	snaps = c.Scope().SnapshotSignals()
	if snaps[0].Value != "5" {
		t.Errorf("expected value '5', got %q", snaps[0].Value)
	}

	// After unmount, signal is closed; Get still returns last value.
	node := c.Render(Context{})
	c.InternalRender(node)
	c.Scope().Unmount()

	sig.Set(10)
	if got := sig.Get(); got != 5 {
		t.Errorf("expected value 5 after unmount (closed), got %v", got)
	}
}

func TestNewSignalSnapshotFromComponent(t *testing.T) {
	t.Parallel()

	c := &viewComponent{props: viewProps{Label: "multi"}}
	c.ComponentBase = NewComponentBase()

	NewSignal(c.Scope(), "x", 1)
	NewSignal(c.Scope(), "y", "hello")

	snaps := c.Scope().SnapshotSignals()
	if len(snaps) != 2 {
		t.Fatalf("expected 2 snapshot entries, got %d", len(snaps))
	}

	byName := make(map[string]string)
	for _, s := range snaps {
		byName[s.Name] = s.Value
	}

	if byName["x"] != "1" {
		t.Errorf("expected x='1', got %q", byName["x"])
	}
	if byName["y"] != "hello" {
		t.Errorf("expected y='hello', got %q", byName["y"])
	}
}
