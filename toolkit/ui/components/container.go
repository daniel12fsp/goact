package components

import (
	"context"

	flex "toolkit/flex"
)

// ContainerComponent is a non-interactive layout container.
type ContainerComponent struct {
	id    string
	kind  string
	props map[string]any
}

// NewContainerComponent creates a new container with the given kind (e.g. "flex")
// and properties.
func NewContainerComponent(kind string, props map[string]any) *ContainerComponent {
	if props == nil {
		props = make(map[string]any)
	}
	return &ContainerComponent{kind: kind, props: props}
}

// Trigger implements the Component interface; no-op for containers.
func (c *ContainerComponent) Trigger(_ context.Context, _ func()) {}

// ID returns the component identifier.
func (c *ContainerComponent) ID() string {
	return c.id
}

// GetState returns the component's current state.
func (c *ContainerComponent) GetState() ComponentState {
	return ComponentState{
		ID:      c.id,
		Type:    "container",
		Visible: true,
	}
}

// SetState applies a partial state update; no-op for containers.
func (c *ContainerComponent) SetState(ctx context.Context, patch ComponentStatePatch) error {
	return nil
}

// Render produces a render tree for the container.
func (c *ContainerComponent) Render(_ context.Context) (*RenderTree, error) {
	root := &RenderNode{Type: RenderNodeContainer}
	applyContainerStyle(root, c.kind, c.props)
	return &RenderTree{Root: root}, nil
}

// GetLayout returns a zero flex.Item; containers delegate layout to children.
func (c *ContainerComponent) GetLayout() flex.Item {
	return flex.Item{}
}

// Handle implements event handling; containers are non-interactive.
func (c *ContainerComponent) Handle(_ context.Context, _ Event) bool {
	return false
}

// Start is a no-op for old-style components; satisfies RuntimeComponent.
func (c *ContainerComponent) Start(_ context.Context, _ ModuleHost) error { return nil }

// Stop is a no-op for old-style components; satisfies RuntimeComponent.
func (c *ContainerComponent) Stop() error { return nil }

// HandleEvent is a no-op for old-style components; event handling goes through Handle.
func (c *ContainerComponent) HandleEvent(_ context.Context, _ UIEvent) bool { return false }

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
