package components

import (
	"context"
	"sync"

	flex "ui_toolkit/flex"
)

type moduleBase struct {
	name          string
	text          string
	props         map[string]any
	moduleOutputs map[string]*RenderTree
	getModule     func(string) RuntimeComponent
	runtimeModule RuntimeComponent
	triggerOnce   sync.Once
}

func newModuleBase(name, text string, props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, runtimeModule RuntimeComponent) moduleBase {
	if props == nil {
		props = make(map[string]any)
	}
	return moduleBase{name: name, text: text, props: props, moduleOutputs: moduleOutputs, getModule: getModule, runtimeModule: runtimeModule}
}

func (m *moduleBase) Trigger(ctx context.Context, requestUpdate func()) {
	if requestUpdate == nil {
		return
	}
	m.triggerOnce.Do(func() {
		if triggerable, ok := m.resolveRuntimeModule().(TriggerableRuntimeComponent); ok {
			triggerable.Trigger(ctx, requestUpdate)
			return
		}
		requestUpdate()
	})
}

func (m *moduleBase) GetLayout() flex.Item {
	return flex.Item{}
}

func (m *moduleBase) Handle(_ context.Context, _ Event) bool {
	return false
}

func (m *moduleBase) Render(ctx context.Context) (*RenderTree, error) {
	tree := m.resolveTree(ctx)
	if tree == nil || tree.Root == nil {
		return nil, nil
	}
	tree = cloneRenderTree(tree)
	if onClickProp := m.props["onClick"]; onClickProp != nil {
		composeClickHandler(tree.Root, m.text, onClickProp)
	}
	if tree.Root != nil {
		tree.Root.ModuleName = m.name
		applyModuleRootStyleOverrides(tree.Root, m.props)
	}
	return tree, nil
}

func (m *moduleBase) resolveTree(ctx context.Context) *RenderTree {
	if t, ok := m.moduleOutputs[m.name]; ok && t != nil {
		return t
	}
	if t, ok := m.moduleOutputs[m.name]; ok && t == nil {
		return nil
	}
	mod := m.resolveRuntimeModule()
	if mod == nil {
		return nil
	}
	tree, err := mod.Render(ctx)
	if err != nil {
		return nil
	}
	return tree
}

func (m *moduleBase) resolveRuntimeModule() RuntimeComponent {
	if m.runtimeModule != nil {
		return m.runtimeModule
	}
	if m.getModule == nil {
		return nil
	}
	return m.getModule(m.name)
}

func (m *moduleBase) runtimeModuleInfo() (string, RuntimeComponent) {
	return m.name, m.resolveRuntimeModule()
}

func (m *moduleBase) ID() string {
	if stateComp, ok := m.resolveRuntimeModule().(StateComponent); ok {
		return stateComp.ID()
	}
	return m.name
}

func (m *moduleBase) GetState() ComponentState {
	if stateComp, ok := m.resolveRuntimeModule().(StateComponent); ok {
		return stateComp.GetState()
	}
	return ComponentState{
		ID:      m.name,
		Type:    "module",
		Visible: true,
	}
}

func (m *moduleBase) SetState(ctx context.Context, patch ComponentStatePatch) error {
	if stateComp, ok := m.resolveRuntimeModule().(StateComponent); ok {
		return stateComp.SetState(ctx, patch)
	}
	return nil
}

func composeClickHandler(node *RenderNode, payload string, onClick interface{}) {
	if node == nil {
		return
	}
	_ = onClick
	if node.EventPayload != "" {
		node.EventPayload = node.EventPayload + "|" + payload
		node.Interactive = true
	} else {
		node.EventPayload = payload
		node.Interactive = true
	}
	for _, child := range node.Children {
		composeClickHandler(child, payload, onClick)
	}
}

func cloneRenderTree(tree *RenderTree) *RenderTree {
	if tree == nil || tree.Root == nil {
		return tree
	}
	return &RenderTree{Root: cloneNode(tree.Root)}
}

func cloneNode(node *RenderNode) *RenderNode {
	if node == nil {
		return nil
	}
	cpy := *node
	if len(node.Children) == 0 {
		cpy.Children = nil
		return &cpy
	}
	cpy.Children = make([]*RenderNode, 0, len(node.Children))
	for _, child := range node.Children {
		cpy.Children = append(cpy.Children, cloneNode(child))
	}
	return &cpy
}
