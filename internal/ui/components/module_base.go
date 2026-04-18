package components

import (
	"context"

	"my_bar/internal/flex"
)

type moduleBase struct {
	name          string
	text          string
	props         map[string]any
	moduleOutputs map[string]*RenderTree
	getModule     func(string) RuntimeComponent
}

func newModuleBase(name, text string, props map[string]any, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent) moduleBase {
	if props == nil {
		props = make(map[string]any)
	}
	return moduleBase{name: name, text: text, props: props, moduleOutputs: moduleOutputs, getModule: getModule}
}

func (m *moduleBase) Trigger(_ context.Context, requestUpdate func()) {
	if requestUpdate != nil {
		requestUpdate()
	}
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
		tree = &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: m.name}}
	}
	tree = cloneRenderTree(tree)
	if onClickProp := m.props["onClick"]; onClickProp != nil {
		composeClickHandler(tree.Root, m.text, onClickProp)
	}
	if tree.Root != nil {
		tree.Root.ModuleName = m.name
	}
	return tree, nil
}

func (m *moduleBase) resolveTree(ctx context.Context) *RenderTree {
	if t, ok := m.moduleOutputs[m.name]; ok && t != nil {
		return t
	}
	if m.getModule == nil {
		return nil
	}
	mod := m.getModule(m.name)
	if mod == nil {
		return nil
	}
	tree, err := mod.Render(ctx)
	if err != nil {
		return nil
	}
	return tree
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
