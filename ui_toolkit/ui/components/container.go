package components

import (
	"context"

	flex "ui_toolkit/flex"
)

type ContainerComponent struct {
	id    string
	kind  string
	props map[string]any
}

func NewContainerComponent(kind string, props map[string]any) *ContainerComponent {
	if props == nil {
		props = make(map[string]any)
	}
	return &ContainerComponent{kind: kind, props: props}
}

func (c *ContainerComponent) Trigger(_ context.Context, _ func()) {}

func (c *ContainerComponent) ID() string {
	return c.id
}

func (c *ContainerComponent) GetState() ComponentState {
	return ComponentState{
		ID:      c.id,
		Type:    "container",
		Visible: true,
	}
}

func (c *ContainerComponent) SetState(ctx context.Context, patch ComponentStatePatch) error {
	return nil
}

func (c *ContainerComponent) Render(_ context.Context) (*RenderTree, error) {
	root := &RenderNode{Type: RenderNodeContainer}
	applyContainerStyle(root, c.kind, c.props)
	return &RenderTree{Root: root}, nil
}

func (c *ContainerComponent) GetLayout() flex.Item {
	return flex.Item{}
}

func (c *ContainerComponent) Handle(_ context.Context, _ Event) bool {
	return false
}

func applyContainerStyle(node *RenderNode, kind string, props map[string]any) {
	if node == nil || props == nil {
		return
	}

	if kind == "flex" {
		if s, ok := stringProp(props, "direction"); ok {
			node.Style.Direction = s
		}
		if s, ok := stringProp(props, "justify"); ok {
			node.Style.Justify = s
		}
		if s, ok := stringProp(props, "align"); ok {
			node.Style.Align = s
		}
		if n, ok := intValue(propValueFromContainerProps(props, "gap")); ok {
			node.Style.Gap = n
		}
	}

	if styleRaw, ok := props["style"]; ok {
		if styleMap, ok := styleRaw.(map[string]any); ok {
			applySpacingOverrides(styleMap, &node.Style)
			applyNumberOverrides(styleMap, &node.Style)
			applyColorOverrides(styleMap, &node.Style)
		}
	}
}

func propValueFromContainerProps(props map[string]any, key string) any {
	if props == nil {
		return nil
	}
	if value, ok := props[key]; ok {
		return value
	}
	styleRaw, ok := props["style"]
	if !ok {
		return nil
	}
	style, ok := styleRaw.(map[string]any)
	if !ok {
		return nil
	}
	return style[key]
}

func stringProp(props map[string]any, key string) (string, bool) {
	v := propValueFromContainerProps(props, key)
	s, ok := v.(string)
	if !ok {
		return "", false
	}
	return s, true
}
