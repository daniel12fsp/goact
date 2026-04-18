package components

import (
	"context"

	"my_bar/internal/flex"
	"my_bar/internal/bar_components"
)

type TextComponent struct {
	text string
}

type ButtonComponent struct {
	text            string
	props           map[string]any
	registerOnClick func(payload string, fn func())
}

func NewTextComponent(text string) *TextComponent {
	return &TextComponent{text: text}
}

func NewButtonComponent(text string, props map[string]any, registerOnClick func(payload string, fn func())) *ButtonComponent {
	if props == nil {
		props = make(map[string]any)
	}
	return &ButtonComponent{text: text, props: props, registerOnClick: registerOnClick}
}

func (c *TextComponent) Trigger(_ context.Context, _ func()) {}

func (c *TextComponent) Render(_ context.Context) (*module.RenderTree, error) {
	return &module.RenderTree{Root: &module.Node{Type: module.NodeText, Text: c.text}}, nil
}

func (c *TextComponent) GetLayout() flex.Item { return flex.Item{} }

func (c *TextComponent) Handle(_ context.Context, _ Event) bool { return false }

func (c *ButtonComponent) Trigger(_ context.Context, _ func()) {}

func (c *ButtonComponent) Render(_ context.Context) (*module.RenderTree, error) {
	payload := ""
	interactive := false
	if onClickProp := c.props["onClick"]; onClickProp != nil {
		payload = c.text
		interactive = true
		if fn, ok := onClickProp.(func()); ok && c.registerOnClick != nil {
			c.registerOnClick(c.text, fn)
		}
	}
	return &module.RenderTree{
		Root: &module.Node{Type: module.NodeText, Text: c.text, EventPayload: payload, Interactive: interactive},
	}, nil
}

func (c *ButtonComponent) GetLayout() flex.Item { return flex.Item{} }

func (c *ButtonComponent) Handle(_ context.Context, _ Event) bool { return false }
