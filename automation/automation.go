// Package automation provides semantic element finders and interaction
// helpers for integration testing of toolkit applications.
//
// Tests use ByKey, ByLabel, or ByRole to find elements in a rendered
// UI tree, then call Click, Type, or other actions to drive state
// changes. Snapshot renders the full viewport to a pixel buffer for
// golden file comparison.
package automation

import (
	"context"
	"time"
	"toolkit/ferror"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/testkit"
	"toolkit/ui"
)

// Matcher is a predicate over render.RenderNode. Find returns the first
// node where all matchers return true. Matchers combine via AND.
type Matcher func(n *render.RenderNode) bool

// ByKey matches nodes with the given InstanceKey.
func ByKey(key string) Matcher {
	return func(n *render.RenderNode) bool {
		return string(n.InstanceKey) == key
	}
}

// ByLabel matches nodes whose Actions["label"] equals label (buttons)
// or Actions["content"] equals label (text).
func ByLabel(label string) Matcher {
	return func(n *render.RenderNode) bool {
		if s, ok := n.Actions["label"]; ok && string(s) == label {
			return true
		}
		if s, ok := n.Actions["content"]; ok && string(s) == label {
			return true
		}
		return false
	}
}

// ByRole matches nodes with the given render Kind.
func ByRole(kind render.Kind) Matcher {
	return func(n *render.RenderNode) bool {
		return n.Kind == kind
	}
}

// Element is a handle to a node found in the render tree. Use its
// methods to interact with the app.
type Element struct {
	harness     *testkit.Harness
	app         core.AppDefinition
	instanceKey string
	kind        render.Kind
	label       string
	err         error
}

// Find renders the app and returns the first element matching all
// matchers. Returns an error if no element matches, or if multiple
// elements match (ambiguous query) — use FindAll for multi-match.
func Find(h *testkit.Harness, app core.AppDefinition, matchers ...Matcher) (*Element, error) {
	tree := renderApp(h, app)
	nodes := collectNodes(&tree.Root)
	var matches []*render.RenderNode
	for _, n := range nodes {
		if matchAll(n, matchers) {
			matches = append(matches, n)
		}
	}
	if len(matches) == 0 {
		return nil, ferror.ErrorfWith("automation", "Find", nil, "no_match matchers=%d", len(matchers))
	}
	if len(matches) > 1 {
		return nil, ferror.ErrorfWith("automation", "Find", nil, "ambiguous=%d matchers=%d", len(matchers), len(matchers))
	}
	return elementFromNode(h, app, matches[0]), nil
}

// FindAll renders the app and returns all elements matching all
// matchers. Returns nil and no error when no elements match.
func FindAll(h *testkit.Harness, app core.AppDefinition, matchers ...Matcher) ([]*Element, error) {
	tree := renderApp(h, app)
	nodes := collectNodes(&tree.Root)
	var elements []*Element
	for _, n := range nodes {
		if matchAll(n, matchers) {
			elements = append(elements, elementFromNode(h, app, n))
		}
	}
	return elements, nil
}

// Click simulates a pointer click on the element's center coordinates
// and dispatches events through the core event pipeline so that OnClick
// handlers and signal mutations take effect.
// Returns an error if the element cannot be re-located in layout.
func (e *Element) Click() error {
	if e.err != nil {
		return e.err
	}
	region, err := e.locateRegion()
	if err != nil {
		return ferror.Errorf("automation", "Click", "locate_failed", err)
	}

	x := region.Rect.X + region.Rect.Width/2
	y := region.Rect.Y + region.Rect.Height/2

	e.harness.Driver.InjectPointerMove(x, y)
	e.harness.Driver.InjectPointer(x, y, 1)

	dispatchEvents(e.harness, e.app)
	return nil
}

// Type simulates typing text into an input element. It first clicks
// the element to focus it, then injects key events for each rune
// and dispatches them through the event pipeline.
func (e *Element) Type(text string) error {
	if e.err != nil {
		return e.err
	}
	// Focus the element first.
	if err := e.Click(); err != nil {
		return ferror.Errorf("automation", "Type", "click_failed", err)
	}

	for _, ch := range text {
		e.harness.Driver.InjectRune(ch, 0)
		dispatchEvents(e.harness, e.app)
	}
	return nil
}

// Kind returns the render node kind.
func (e *Element) Kind() render.Kind { return e.kind }

// InstanceKey returns the node's instance key.
func (e *Element) InstanceKey() string { return e.instanceKey }

// Label returns the node's label or content string.
func (e *Element) Label() string { return e.label }

// locateRegion re-renders the app, computes layout, and finds the
// HitRegion whose InstanceKey matches the element's instance key.
func (e *Element) locateRegion() (layout.HitRegion, error) {
	tree := renderApp(e.harness, e.app)
	_, regions := layout.LayoutNode(&tree.Root, flex.Rect{
		Width:  float64(e.harness.Width()),
		Height: float64(e.harness.Height()),
	})

	for _, r := range regions {
		if string(r.InstanceKey) == e.instanceKey {
			return r, nil
		}
	}
	return layout.HitRegion{}, ferror.ErrorfWith("automation", "locateRegion", nil, "key=%q", e.instanceKey)
}

// renderApp renders the app into a RenderTree. It ensures the runtime
// frame budget is satisfied so BeginFrame returns true.
func renderApp(h *testkit.Harness, app core.AppDefinition) *render.RenderTree {
	h.Clock.Advance(17 * time.Millisecond)
	h.Runtime.MarkDirty()
	if !h.Runtime.BeginFrame() {
		h.Runtime.MarkDirty()
		h.Runtime.BeginFrame()
	}
	node := app.Render(flex.Rect{
		Width:  float64(h.Width()),
		Height: float64(h.Height()),
	})
	tree, _ := ui.Convert(node, context.Background(), nil)
	h.Runtime.EndFrame()
	return &tree
}

// dispatchEvents drains the driver event queue, builds a fresh event
// pipeline with the current render tree and layout regions, processes
// all events through it, and advances the frame clock when changes occur.
func dispatchEvents(h *testkit.Harness, app core.AppDefinition) {
	events, err := h.Driver.Poll()
	if err != nil {
		return
	}
	if len(events) == 0 {
		return
	}

	// Render + layout to get current tree and hit regions.
	tree := renderAppRaw(h, app)
	_, regions := layout.LayoutNode(&tree.Root, flex.Rect{
		Width:  float64(h.Width()),
		Height: float64(h.Height()),
	})

	pipeline := core.NewEventPipeline()
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)

	// Build hit results: map each region to its owning target identity.
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		var identity render.InstanceKey
		if tfr, ok := app.(core.TargetForRegioner); ok {
			identity = tfr.TargetForRegion(r)
		}
		if identity == "" {
			identity = r.InstanceKey
		}
		hits[i] = core.HitResult{Target: identity, Region: r}
	}
	pipeline.UpdateTree(hits)

	// Process events and advance frame when handled.
	if pipeline.Process(events, render.InstanceKey(app.NodeIdentity())) {
		h.Clock.Advance(17 * time.Millisecond)
		h.Runtime.MarkDirty()
		if h.Runtime.BeginFrame() {
			h.Runtime.EndFrame()
		}
	}
}

// renderAppRaw renders the app without calling BeginFrame/EndFrame on
// the runtime. Use this when the caller already manages the frame lifecycle
// (e.g. inside dispatchEvents where the pipeline drives dirty/mark).
func renderAppRaw(h *testkit.Harness, app core.AppDefinition) *render.RenderTree {
	node := app.Render(flex.Rect{
		Width:  float64(h.Width()),
		Height: float64(h.Height()),
	})
	tree, _ := ui.Convert(node, context.Background(), nil)
	return &tree
}

// collectNodes walks a render tree and collects all non-root nodes
// in depth-first order.
func collectNodes(root *render.RenderNode) []*render.RenderNode {
	var nodes []*render.RenderNode
	walkNodes(root, func(n *render.RenderNode) bool {
		nodes = append(nodes, n)
		return true
	})
	return nodes
}

// walkNodes walks a render tree and calls fn on every node. Return
// false from fn to stop traversal of that node's children.
func walkNodes(node *render.RenderNode, fn func(*render.RenderNode) bool) {
	if !fn(node) {
		return
	}
	for i := range node.Children {
		walkNodes(&node.Children[i], fn)
	}
}

// matchAll returns true when all matchers accept the node.
func matchAll(n *render.RenderNode, matchers []Matcher) bool {
	for _, m := range matchers {
		if !m(n) {
			return false
		}
	}
	return true
}

// elementFromNode builds an Element from a matched RenderNode.
func elementFromNode(h *testkit.Harness, app core.AppDefinition, n *render.RenderNode) *Element {
	label := ""
	if s, ok := n.Actions["label"]; ok {
		label = string(s)
	} else if s, ok := n.Actions["content"]; ok {
		label = string(s)
	}
	return &Element{
		harness:     h,
		app:         app,
		instanceKey: string(n.InstanceKey),
		kind:        n.Kind,
		label:       label,
	}
}
