package components

import (
	"context"
	"fmt"
	"sync"
	"unicode/utf8"

	flex "ui_toolkit/flex"
)

type InputProps struct {
	Type         string
	Value        string
	DefaultValue string
	Name         string
	Placeholder  string
	Style        RenderStyle
	OnInput      func(string)
	OnChange     func(string)
	OnFocus      func()
	OnBlur       func()
	OnHover      func(bool)
	OnSubmit     func(string)
	OnKeyDown    func(uint32)
	OnKeyUp      func(uint32)
	OnPaste      func(string)
	Required     bool
	Disabled     bool
	ReadOnly     bool
	Invalid      bool
	Loading      bool
	Error        string
	hasValue     bool
}

type InputComponent struct {
	props        InputProps
	value        string
	focused      bool
	hovered      bool
	selectionAll bool
	dirty        bool
}

var (
	focusedInputMu sync.RWMutex
	focusedInput   *InputComponent
)

func NewInputComponent(props map[string]any) *InputComponent {
	ip := inputPropsFromMap(props)
	return &InputComponent{props: ip, value: initialInputValue(ip)}
}

func (c *InputComponent) Trigger(_ context.Context, _ func()) {}

func (c *InputComponent) Render(_ context.Context) (*RenderTree, error) {
	text := c.value
	if text == "" && !c.focused {
		text = c.props.Placeholder
	}
	if c.focused {
		text += "|"
	}
	payload := fmt.Sprintf("input:%p", c)
	RegisterClickHandler(payload, func() {
		c.focus()
	})
	style := c.props.Style
	text = fitInputTextToWidth(text, style)
	return &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: text, Style: style, Interactive: true, EventPayload: payload}}, nil
}

func (c *InputComponent) GetLayout() flex.Item { return flex.Item{} }

func (c *InputComponent) Handle(_ context.Context, ev Event) bool {
	if c.props.Disabled || c.props.Loading {
		return false
	}

	switch ev.Type {
	case EventButtonPress:
		c.focus()
		return true
	case EventMotion:
		if !c.hovered {
			c.hovered = true
			if c.props.OnHover != nil {
				c.props.OnHover(true)
			}
		}
		return true
	case EventKeyPress:
		return c.handleKeySym(ev.KeySym)
	}

	return false
}

func (c *InputComponent) focus() {
	if c.focused {
		return
	}
	c.focused = true
	c.dirty = false
	setFocusedInput(c)
	if c.props.OnFocus != nil {
		c.props.OnFocus()
	}
}

func (c *InputComponent) handleKeySym(keySym uint32) bool {
	if !c.focused {
		return false
	}
	if c.props.OnKeyDown != nil {
		c.props.OnKeyDown(keySym)
	}
	switch keySym {
	case KeySymEnter:
		if c.props.OnSubmit != nil {
			c.props.OnSubmit(c.value)
		}
		return true
	case KeySymEscape:
		c.blur()
		return true
	case KeySymBackSpace:
		if c.props.ReadOnly || c.value == "" {
			return true
		}
		_, size := utf8.DecodeLastRuneInString(c.value)
		c.setValue(c.value[:len(c.value)-size])
		return true
	case KeySymCtrlA:
		c.selectionAll = true
		return true
	default:
		if keySym < 32 || keySym > 126 {
			return false
		}
		if c.props.ReadOnly {
			return true
		}
		ch := string(rune(keySym))
		if c.props.Type == "number" && !isAllowedNumberRune(ch) {
			return true
		}

		nextValue := c.value
		if c.selectionAll {
			nextValue = ch
			c.selectionAll = false
		} else {
			nextValue += ch
		}
		c.setValue(nextValue)
		return true
	}
}

func (c *InputComponent) setValue(next string) {
	if c.value == next {
		return
	}
	c.value = next
	c.props.Value = next
	c.dirty = true
	if c.props.OnInput != nil {
		c.props.OnInput(next)
	}
}

func (c *InputComponent) blur() {
	if !c.focused {
		return
	}
	c.focused = false
	clearFocusedInput(c)
	if c.props.OnBlur != nil {
		c.props.OnBlur()
	}
	if c.dirty && c.props.OnChange != nil {
		c.props.OnChange(c.value)
	}
	c.dirty = false
}

func setFocusedInput(c *InputComponent) {
	focusedInputMu.Lock()
	defer focusedInputMu.Unlock()
	focusedInput = c
}

func clearFocusedInput(c *InputComponent) {
	focusedInputMu.Lock()
	defer focusedInputMu.Unlock()
	if focusedInput == c {
		focusedInput = nil
	}
}

func DispatchFocusedInputKey(keySym uint32) bool {
	focusedInputMu.RLock()
	current := focusedInput
	focusedInputMu.RUnlock()
	if current == nil {
		return false
	}
	return current.handleKeySym(keySym)
}

func initialInputValue(props InputProps) string {
	if props.hasValue {
		return props.Value
	}
	return props.DefaultValue
}

func isAllowedNumberRune(ch string) bool {
	if len(ch) != 1 {
		return false
	}
	switch ch[0] {
	case '-', '.':
		return true
	}
	return ch[0] >= '0' && ch[0] <= '9'
}

func inputPropsFromMap(props map[string]any) InputProps {
	if props == nil {
		return InputProps{Type: "text"}
	}

	ip := InputProps{Type: "text"}
	ip.Style = defaultInputStyle()
	if v, ok := props["type"].(string); ok && (v == "text" || v == "number") {
		ip.Type = v
	}
	if v, ok := anyToString(props["value"]); ok {
		ip.Value = v
		ip.hasValue = true
	}
	if v, ok := anyToString(props["defaultValue"]); ok {
		ip.DefaultValue = v
	}
	if v, ok := props["name"].(string); ok {
		ip.Name = v
	}
	if v, ok := props["placeholder"].(string); ok {
		ip.Placeholder = v
	}
	if v, ok := props["error"].(string); ok {
		ip.Error = v
	}
	if styleMap, ok := props["style"].(map[string]any); ok {
		applySpacingOverrides(styleMap, &ip.Style)
		applyNumberOverrides(styleMap, &ip.Style)
		applyColorOverrides(styleMap, &ip.Style)
	}
	ip.Disabled = boolFromKeys(props, "disabled", "isDisabled")
	ip.ReadOnly = boolFromKeys(props, "readOnly", "isReadOnly")
	ip.Required = boolFromKeys(props, "required", "isRequired")
	ip.Invalid = boolFromKeys(props, "invalid", "isInvalid")
	ip.Loading = boolFromKeys(props, "loading")

	if fn, ok := props["onInput"].(func(string)); ok {
		ip.OnInput = fn
	}
	if fn, ok := props["onChange"].(func(string)); ok {
		ip.OnChange = fn
	}
	if fn, ok := props["onFocus"].(func()); ok {
		ip.OnFocus = fn
	}
	if fn, ok := props["onBlur"].(func()); ok {
		ip.OnBlur = fn
	}
	if fn, ok := props["onHover"].(func(bool)); ok {
		ip.OnHover = fn
	}
	if fn, ok := props["onSubmit"].(func(string)); ok {
		ip.OnSubmit = fn
	}
	if fn, ok := props["onKeyDown"].(func(uint32)); ok {
		ip.OnKeyDown = fn
	}
	if fn, ok := props["onKeyUp"].(func(uint32)); ok {
		ip.OnKeyUp = fn
	}
	if fn, ok := props["onPaste"].(func(string)); ok {
		ip.OnPaste = fn
	}
	return ip
}

func defaultInputStyle() RenderStyle {
	return RenderStyle{
		Background:  &RenderColor{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Width:       100,
		BorderWidth: 1,
		BorderColor: &RenderColor{R: 0x6b, G: 0x72, B: 0x80, A: 0xff},
	}
}

func fitInputTextToWidth(text string, style RenderStyle) string {
	if style.Width <= 0 || text == "" {
		return text
	}

	available := style.Width - style.BorderWidth*2 - style.Padding[1] - style.Padding[3]
	if available <= 0 {
		return ""
	}

	maxRunes := available / 8
	if maxRunes <= 0 {
		maxRunes = 1
	}

	runeCount := utf8.RuneCountInString(text)
	if runeCount <= maxRunes {
		return text
	}

	drop := runeCount - maxRunes
	for i := 0; i < drop; i++ {
		_, size := utf8.DecodeRuneInString(text)
		text = text[size:]
	}
	return text
}

func boolFromKeys(props map[string]any, keys ...string) bool {
	for _, key := range keys {
		if v, ok := props[key].(bool); ok {
			return v
		}
	}
	return false
}

func anyToString(v any) (string, bool) {
	switch x := v.(type) {
	case string:
		return x, true
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return fmt.Sprint(x), true
	default:
		return "", false
	}
}
