package components

import (
	"context"
	"fmt"
	"sync"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	flex "toolkit/flex"
	"toolkit/log"
)

// InputProps holds configuration and callbacks for an input component.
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

// InputComponent is a text input UI component with caret/selection support.
type InputComponent struct {
	mu              sync.Mutex
	id              string
	props           InputProps
	value           string
	cursor          int
	viewStart       int
	selectionAnchor int
	selecting       bool
	focused         bool
	hovered         bool
	dirty           bool
	suppressEmit    bool
	deadKeySym      uint32
}

var (
	inputSelectionBackground = RenderColor{R: 0x2f, G: 0x6f, B: 0xee, A: 0xff}
	inputSelectionText       = RenderColor{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

const inputTypeNumber = "number"

var (
	clipboardMu    sync.RWMutex
	inputClipboard string
	clipboardImpl  inputClipboardProvider = newCommandClipboardProvider()
)

// NewInputComponent creates an input component from the given property map.
func NewInputComponent(props map[string]any) *InputComponent {
	ip := inputPropsFromMap(props)
	value := initialInputValue(ip)
	cursor := utf8.RuneCountInString(value)
	id := ""
	if ip.Name != "" {
		id = ip.Name
	}
	return &InputComponent{id: id, props: ip, value: value, cursor: cursor, selectionAnchor: cursor}
}

// Trigger implements the Component interface; no-op.
func (c *InputComponent) Trigger(_ context.Context, _ func()) {}

// ID returns the component identifier.
func (c *InputComponent) ID() string {
	return c.id
}

// GetState returns the component's current state.
func (c *InputComponent) GetState() ComponentState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return ComponentState{
		ID:       c.id,
		Type:     "input",
		Value:    c.value,
		Focused:  c.focused,
		Disabled: c.props.Disabled,
		Visible:  true,
	}
}

// SetState applies a partial state update.
func (c *InputComponent) SetState(ctx context.Context, patch ComponentStatePatch) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.suppressEmit = true
	defer func() { c.suppressEmit = false }()

	if patch.Value != nil {
		if v, ok := patch.Value.(string); ok {
			c.setValue(v)
		}
	}
	if patch.Disabled != nil {
		c.props.Disabled = *patch.Disabled
	}
	if patch.Focused != nil {
		if *patch.Focused {
			c.focusLocked()
		} else {
			c.blur()
		}
	}
	if patch.Extra != nil {
		if cursorAny, ok := patch.Extra["cursor"]; ok {
			switch v := cursorAny.(type) {
			case int:
				c.cursor = clampCursor(v, utf8.RuneCountInString(c.value))
			case float64:
				c.cursor = clampCursor(int(v), utf8.RuneCountInString(c.value))
			}
		}
	}
	return nil
}

// Render produces a render tree for the input.
func (c *InputComponent) Render(_ context.Context) (*RenderTree, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	payload := ""
	if c.id != "" {
		payload = fmt.Sprintf("input:%s", c.id)
	} else {
		payload = fmt.Sprintf("input:%p", c)
	}
	RegisterClickHandler(payload, func() {
		c.focus()
	})

	if c.focused && c.hasSelection() {
		return &RenderTree{Root: c.renderWithSelection(payload)}, nil
	}

	style := c.props.Style

	// Unfocused: render value or placeholder with simple tail-clipping.
	if !c.focused {
		text := c.value
		if text == "" {
			text = c.props.Placeholder
		}
		text = fitInputTextToWidth(text, style)
		return &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: text, Style: style, Interactive: true, EventPayload: payload}}, nil
	}

	// Focused (no selection): render caret separately so it doesn't shift layout.
	visible, caretIdx := inputViewportText(c.value, c.cursor, &c.viewStart, style)
	caret := caretIdx
	return &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: visible, Style: style, Interactive: true, EventPayload: payload, CaretIndex: &caret}}, nil
}

func (c *InputComponent) renderWithSelection(payload string) *RenderNode {
	style := c.props.Style

	// Keep a stable inline layout for selection rendering.
	style.Direction = "row"
	style.Justify = "flex-start"
	style.Align = "stretch"

	start, end := c.selectionRange()
	highlightStyle := RenderStyle{Background: &inputSelectionBackground, Color: &inputSelectionText}

	// Keep selection rendering within the same viewport window as the caret path,
	// so long values don't overflow and change perceived geometry when selecting.
	visible, _ := inputViewportText(c.value, c.cursor, &c.viewStart, style)
	inline := BuildTextHighlightNode(visible, start-c.viewStart, end-c.viewStart, style, highlightStyle)
	return &RenderNode{
		Type:         RenderNodeContainer,
		Style:        style,
		Interactive:  true,
		EventPayload: payload,
		Children:     []*RenderNode{inline},
	}
}

// GetLayout returns a zero flex.Item.
func (c *InputComponent) GetLayout() flex.Item { return flex.Item{} }

// Handle implements event handling for the input.
func (c *InputComponent) Handle(_ context.Context, ev Event) bool {
	if c.props.Disabled || c.props.Loading {
		return false
	}

	switch ev.Type {
	case EventButtonPress:
		c.focus()
		return true
	case EventMotion:
		c.mu.Lock()
		if !c.hovered {
			c.hovered = true
			if c.props.OnHover != nil {
				c.props.OnHover(true)
			}
		}
		c.mu.Unlock()
		return true
	case EventKeyPress:
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.handleKeySym(ev.KeySym)
	}

	return false
}

func (c *InputComponent) focus() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.focusLocked()
}

func (c *InputComponent) focusLocked() {
	if c.focused {
		return
	}
	c.focused = true
	c.dirty = false
	c.cursor = utf8.RuneCountInString(c.value)
	c.viewStart = 0
	c.clearSelection()
	if c.props.OnFocus != nil {
		c.props.OnFocus()
	}
	c.emitStateChange()
}

func (c *InputComponent) handleKeySym(keySym uint32) bool {
	if !c.focused {
		return false
	}
	if c.props.OnKeyDown != nil {
		c.props.OnKeyDown(keySym)
	}

	switch keySym {
	case KeySymEnter, KeySymEscape, KeySymCtrlA, KeySymCtrlC, KeySymCtrlV:
		return c.handleSpecialKey(keySym)
	case KeySymBackSpace, KeySymDelete:
		c.handleDeleteKey(keySym)
		return true
	case KeySymArrowLeft, KeySymArrowRight:
		c.handleArrowKey(keySym)
		return true
	case KeySymHome, KeySymEnd:
		c.handleHomeEndKey(keySym)
		return true
	case KeySymShiftArrowLeft, KeySymShiftArrowRight:
		c.handleShiftKey(keySym)
		return true
	default:
		return c.handleCharKey(keySym)
	}
}

func (c *InputComponent) handleSpecialKey(keySym uint32) bool {
	switch keySym {
	case KeySymEnter:
		if c.props.OnSubmit != nil {
			c.props.OnSubmit(c.value)
		}
		return true
	case KeySymEscape:
		c.blur()
		return true
	case KeySymCtrlA:
		runeCount := utf8.RuneCountInString(c.value)
		c.selectionAnchor = 0
		c.cursor = runeCount
		c.selecting = true
		return true
	case KeySymCtrlC:
		if c.hasSelection() {
			clipboardSet(c.selectedText())
		}
		return true
	case KeySymCtrlV:
		return c.handlePasteKey()
	}
	return false
}

func (c *InputComponent) handlePasteKey() bool {
	if c.props.ReadOnly {
		return true
	}
	paste := clipboardGet()
	if c.props.Type == inputTypeNumber {
		paste = filterNumberText(paste)
	}
	if paste == "" {
		return true
	}
	c.insertText(paste)
	if c.props.OnPaste != nil {
		c.props.OnPaste(paste)
	}
	return true
}

func (c *InputComponent) handleDeleteKey(keySym uint32) {
	if c.props.ReadOnly || c.value == "" {
		return
	}
	if c.deleteSelection() {
		return
	}
	runes := []rune(c.value)
	idx := clampCursor(c.cursor, len(runes))

	if keySym == KeySymBackSpace {
		if idx <= 0 {
			return
		}
		next := append(runes[:idx-1], runes[idx:]...)
		c.setValueWithCursor(string(next), idx-1)
	} else {
		if idx >= len(runes) {
			return
		}
		next := append(runes[:idx], runes[idx+1:]...)
		c.setValueWithCursor(string(next), idx)
	}
	c.clearSelection()
}

func (c *InputComponent) handleArrowKey(keySym uint32) {
	if keySym == KeySymArrowLeft {
		if c.hasSelection() {
			start, _ := c.selectionRange()
			c.cursor = start
			c.clearSelection()
			return
		}
		if c.cursor > 0 {
			c.cursor--
		}
	} else {
		if c.hasSelection() {
			_, end := c.selectionRange()
			c.cursor = end
			c.clearSelection()
			return
		}
		runeCount := utf8.RuneCountInString(c.value)
		if c.cursor < runeCount {
			c.cursor++
		}
	}
	c.clearSelection()
}

func (c *InputComponent) handleHomeEndKey(keySym uint32) bool {
	if keySym == KeySymHome {
		c.cursor = 0
	} else {
		c.cursor = utf8.RuneCountInString(c.value)
	}
	c.clearSelection()
	return true
}

func (c *InputComponent) handleShiftKey(keySym uint32) bool {
	c.startSelection()
	if keySym == KeySymShiftArrowLeft {
		if c.cursor > 0 {
			c.cursor--
		}
	} else {
		runeCount := utf8.RuneCountInString(c.value)
		if c.cursor < runeCount {
			c.cursor++
		}
	}
	if c.cursor == c.selectionAnchor {
		c.clearSelection()
	}
	return true
}

func (c *InputComponent) handleCharKey(keySym uint32) bool {
	// Dead key composition: store dead key for next keystroke.
	if isDeadKeySym(keySym) {
		c.deadKeySym = keySym
		return true
	}

	if !isTextKeySym(keySym) {
		return false
	}
	if c.props.ReadOnly {
		return true
	}

	ch := string(rune(keySym))
	if c.props.Type == inputTypeNumber && !isAllowedNumberRune(ch) {
		return true
	}

	// Compose dead key + base character into precomposed form.
	if c.deadKeySym != 0 {
		composed := composeDeadKey(c.deadKeySym, rune(keySym))
		c.deadKeySym = 0
		if composed != 0 {
			c.insertText(string(composed))
			return true
		}
		// No valid composition for this pair — insert base char normally.
	}

	c.insertText(ch)
	return true
}

// Start is a no-op for old-style components; satisfies RuntimeComponent.
func (c *InputComponent) Start(_ context.Context, _ ModuleHost) error { return nil }

// Stop is a no-op for old-style components; satisfies RuntimeComponent.
func (c *InputComponent) Stop() error { return nil }

// HandleEvent is a no-op for old-style components; event handling goes through Handle.
func (c *InputComponent) HandleEvent(_ context.Context, _ UIEvent) bool { return false }

// HandleFocusedKey processes a key event for the focused input.
func (c *InputComponent) HandleFocusedKey(keySym uint32) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.handleKeySym(keySym)
}

func (c *InputComponent) setValue(next string) {
	c.setValueWithCursor(next, utf8.RuneCountInString(next))
}

func (c *InputComponent) setValueWithCursor(next string, cursor int) {
	if c.value == next {
		c.cursor = clampCursor(cursor, utf8.RuneCountInString(next))
		return
	}
	c.value = next
	c.props.Value = next
	c.cursor = clampCursor(cursor, utf8.RuneCountInString(next))
	c.dirty = true
	if c.props.OnInput != nil {
		c.props.OnInput(next)
	}
	c.emitStateChange()
}

func (c *InputComponent) clearSelection() {
	c.selecting = false
	c.selectionAnchor = c.cursor
}

func (c *InputComponent) startSelection() {
	if c.selecting {
		return
	}
	c.selectionAnchor = c.cursor
	c.selecting = true
}

func (c *InputComponent) hasSelection() bool {
	return c.selecting && c.selectionAnchor != c.cursor
}

func (c *InputComponent) selectionRange() (int, int) {
	runeCount := utf8.RuneCountInString(c.value)
	anchor := clampCursor(c.selectionAnchor, runeCount)
	cursor := clampCursor(c.cursor, runeCount)
	if anchor <= cursor {
		return anchor, cursor
	}
	return cursor, anchor
}

func (c *InputComponent) selectedText() string {
	if !c.hasSelection() {
		return ""
	}
	start, end := c.selectionRange()
	runes := []rune(c.value)
	return string(runes[start:end])
}

func (c *InputComponent) deleteSelection() bool {
	if !c.hasSelection() {
		return false
	}
	start, end := c.selectionRange()
	runes := []rune(c.value)
	next := append(runes[:start], runes[end:]...)
	c.setValueWithCursor(string(next), start)
	c.clearSelection()
	return true
}

func (c *InputComponent) insertText(text string) {
	if text == "" {
		return
	}
	runes := []rune(c.value)
	insert := []rune(text)

	if c.hasSelection() {
		start, end := c.selectionRange()
		next := append(runes[:start], append(insert, runes[end:]...)...)
		c.setValueWithCursor(string(next), start+len(insert))
		c.clearSelection()
		return
	}

	idx := clampCursor(c.cursor, len(runes))
	next := append(runes[:idx], append(insert, runes[idx:]...)...)
	c.setValueWithCursor(string(next), idx+len(insert))
	c.clearSelection()
}

func clipboardSet(text string) {
	setFallbackClipboard(text)
	if clipboardImpl != nil {
		if err := clipboardImpl.Set(text); err != nil {
			log.Debug("input: system clipboard set failed; using fallback", "error", err)
		}
	}
}

func clipboardGet() string {
	if clipboardImpl != nil {
		text, err := clipboardImpl.Get()
		if err == nil {
			setFallbackClipboard(text)
			return text
		}
		log.Debug("input: system clipboard get failed; using fallback", "error", err)
	}
	return getFallbackClipboard()
}

func setFallbackClipboard(text string) {
	clipboardMu.Lock()
	defer clipboardMu.Unlock()
	inputClipboard = text
}

func getFallbackClipboard() string {
	clipboardMu.RLock()
	defer clipboardMu.RUnlock()
	return inputClipboard
}

func filterNumberText(text string) string {
	if text == "" {
		return ""
	}
	runes := []rune(text)
	out := make([]rune, 0, len(runes))
	for _, r := range runes {
		if isAllowedNumberRune(string(r)) {
			out = append(out, r)
		}
	}
	return string(out)
}

func (c *InputComponent) blur() {
	if !c.focused {
		return
	}
	c.focused = false
	c.deadKeySym = 0
	if c.props.OnBlur != nil {
		c.props.OnBlur()
	}
	if c.dirty && c.props.OnChange != nil {
		c.props.OnChange(c.value)
	}
	c.dirty = false
	c.emitStateChange()
}

func (c *InputComponent) emitStateChange() {
	if c.suppressEmit {
		return
	}
	focused := c.focused
	disabled := c.props.Disabled
	DispatchStateChange(c.id, ComponentStatePatch{
		Value:    c.value,
		Focused:  &focused,
		Disabled: &disabled,
		Extra: map[string]any{
			"cursor": c.cursor,
		},
	})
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
	if v, ok := props["type"].(string); ok && (v == "text" || v == inputTypeNumber) {
		ip.Type = v
	}
	if v, ok := anyToString(props["value"]); ok {
		ip.Value = v
		ip.hasValue = true
	}
	if v, ok := anyToString(props["defaultValue"]); ok {
		ip.DefaultValue = v
	}
	loadInputStringProps(props, &ip)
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

	loadInputCallbacks(props, &ip)
	return ip
}

// loadInputStringProps extracts simple string properties from the props map.
func loadInputStringProps(props map[string]any, ip *InputProps) {
	if v, ok := props["name"].(string); ok {
		ip.Name = v
	}
	if v, ok := props["placeholder"].(string); ok {
		ip.Placeholder = v
	}
	if v, ok := props["error"].(string); ok {
		ip.Error = v
	}
}

// loadInputCallbacks extracts all optional callback functions from the props map.
func loadInputCallbacks(props map[string]any, ip *InputProps) {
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
}

func defaultInputStyle() RenderStyle {
	return RenderStyle{
		Background:  &RenderColor{R: 0x00, G: 0x00, B: 0x00, A: 0xff},
		Color:       &RenderColor{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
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

	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}

	return string(runes[:maxRunes])
}

func inputMaxRunes(style RenderStyle) int {
	if style.Width <= 0 {
		return 0
	}
	available := style.Width - style.BorderWidth*2 - style.Padding[1] - style.Padding[3]
	if available <= 0 {
		return 0
	}
	maxRunes := available / 8
	if maxRunes <= 0 {
		maxRunes = 1
	}
	return maxRunes
}

// clampViewStart adjusts the view start to keep the cursor visible within the viewport.
func clampViewStart(s, cur, maxRunes, n int) int {
	if cur < s {
		s = cur
	} else if cur > s+maxRunes {
		s = cur - maxRunes
	}
	if s < 0 {
		s = 0
	}
	if s > n-maxRunes {
		s = n - maxRunes
	}
	return s
}

// inputViewportText returns a stable text window (no caret glyph embedded) and the
// caret rune index relative to that window.
func inputViewportText(text string, cursor int, viewStart *int, style RenderStyle) (string, int) {
	if viewStart == nil {
		zero := 0
		viewStart = &zero
	}

	runes := []rune(text)
	n := len(runes)
	cur := clampCursor(cursor, n)
	maxRunes := inputMaxRunes(style)
	if maxRunes <= 0 {
		*viewStart = 0
		return text, cur
	}

	if n <= maxRunes {
		*viewStart = 0
		return text, cur
	}

	s := *viewStart
	if s < 0 {
		s = 0
	}
	if s > n {
		s = n
	}

	s = clampViewStart(s, cur, maxRunes, n)
	end := s + maxRunes
	if end > n {
		end = n
	}
	*viewStart = s

	visible := string(runes[s:end])
	caret := cur - s
	if caret < 0 {
		caret = 0
	}
	if caret > utf8.RuneCountInString(visible) {
		caret = utf8.RuneCountInString(visible)
	}
	return visible, caret
}

func insertCaret(text string, cursor int) string {
	runes := []rune(text)
	idx := clampCursor(cursor, len(runes))
	withCaret := append(runes[:idx], append([]rune{'|'}, runes[idx:]...)...)
	return string(withCaret)
}

func clampCursor(cursor, max int) int {
	if cursor < 0 {
		return 0
	}
	if cursor > max {
		return max
	}
	return cursor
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

// isTextKeySym reports whether a keysym represents a printable text character.
func isTextKeySym(ks uint32) bool {
	if ks < 32 {
		return false
	}
	if ks == 127 {
		return false
	}
	if ks >= 128 && ks <= 159 {
		return false
	}
	// Reject X11 special keysyms (function keys, arrows, etc.) and dead keys.
	if ks >= 0xFE50 {
		return false
	}
	return true
}

// isDeadKeySym reports whether a keysym is an X11 dead key.
func isDeadKeySym(ks uint32) bool {
	return ks >= 0xFE50 && ks <= 0xFE6F
}

// deadKeyToCombining maps X11 dead keysyms to Unicode combining characters.
// See /usr/include/X11/keysymdef.h for the X11 dead key definitions.
var deadKeyToCombining = map[uint32]rune{
	0xFE50: 0x0300, // dead_grave → combining grave
	0xFE51: 0x0301, // dead_acute → combining acute
	0xFE52: 0x0302, // dead_circumflex → combining circumflex
	0xFE53: 0x0303, // dead_tilde → combining tilde
	0xFE54: 0x0304, // dead_macron → combining macron
	0xFE55: 0x0306, // dead_breve → combining breve
	0xFE56: 0x0307, // dead_abovedot → combining dot above
	0xFE57: 0x0308, // dead_diaeresis → combining diaeresis
	0xFE58: 0x030A, // dead_abovering → combining ring above
	0xFE59: 0x030B, // dead_doubleacute → combining double acute
	0xFE5A: 0x030C, // dead_caron → combining caron
	0xFE5B: 0x0327, // dead_cedilla → combining cedilla
	0xFE5C: 0x0328, // dead_ogonek → combining ogonek
	0xFE5D: 0x0345, // dead_iota → combining greek ypogegrammeni
	0xFE60: 0x0323, // dead_belowdot → combining dot below
	0xFE61: 0x0309, // dead_hook → combining hook above
	0xFE62: 0x031B, // dead_horn → combining horn
}

// composeDeadKey attempts to produce a precomposed character from a dead key
// keysym and a base rune using Unicode NFC normalization.
// Returns 0 if no precomposed form exists.
func composeDeadKey(deadKeySym uint32, base rune) rune {
	combining, ok := deadKeyToCombining[deadKeySym]
	if !ok {
		return 0
	}

	// Build a string of base + combining and normalize to NFC.
	// NFC will produce a precomposed character if one exists in Unicode.
	composed := norm.NFC.String(string([]rune{base, combining}))
	runes := []rune(composed)
	if len(runes) == 1 && runes[0] != base {
		return runes[0]
	}
	return 0
}
