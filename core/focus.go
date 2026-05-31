package core

// FocusManager tracks the currently focused target and handles focus/blur
// lifecycle, including automatic blur when the focused target disappears
// from the active tree.
type FocusManager struct {
	focused Target
	stack   []Target
}

// NewFocusManager creates a FocusManager with no active focus.
func NewFocusManager() *FocusManager {
	return &FocusManager{}
}

// Focus sets the focus to the given target. Any previously focused target
// receives a blur event first. If t is nil, it is equivalent to Blur.
// If t is already focused, this is a no-op.
func (fm *FocusManager) Focus(t Target) {
	if fm.focused == t {
		return
	}
	if fm.focused != nil {
		fm.focused.HandleEvent(Event{Type: EventBlur, Target: fm.focused})
	}
	fm.focused = t
	if t != nil {
		t.HandleEvent(Event{Type: EventFocus, Target: t})
	}
}

// Focused returns the currently focused target, or nil if nothing is focused.
func (fm *FocusManager) Focused() Target {
	return fm.focused
}

// Blur removes focus from the current target, dispatching a blur event.
// If nothing is focused, this is a no-op.
func (fm *FocusManager) Blur() {
	if fm.focused != nil {
		fm.focused.HandleEvent(Event{Type: EventBlur, Target: fm.focused})
		fm.focused = nil
	}
}

// Push saves the currently focused target on a LIFO stack and then blurs it,
// allowing a modal or overlay to take focus temporarily. If nothing is focused,
// nil is saved on the stack.
func (fm *FocusManager) Push() {
	fm.stack = append(fm.stack, fm.focused)
	fm.Blur()
}

// Pop restores the most recently saved target from the LIFO stack, calling
// Focus on it. If the stack is empty, this is a no-op. If the saved target
// has been removed from the tree, Focus(nil) is safe and behaves as Blur.
func (fm *FocusManager) Pop() {
	if len(fm.stack) == 0 {
		return
	}
	saved := fm.stack[len(fm.stack)-1]
	fm.stack = fm.stack[:len(fm.stack)-1]
	fm.Focus(saved)
}

// HandleDisappearance checks whether the focused target still exists in the
// active set. If it doesn't, a blur event is dispatched and focus is cleared.
// active contains every target present in the current frame's tree.
func (fm *FocusManager) HandleDisappearance(active map[Target]bool) {
	if fm.focused != nil && !active[fm.focused] {
		fm.focused.HandleEvent(Event{Type: EventBlur, Target: fm.focused})
		fm.focused = nil
	}
}
