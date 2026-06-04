package core

// FocusManager tracks the currently focused target and handles focus/blur
// lifecycle, including automatic blur when the focused target disappears
// from the active tree.
type FocusManager struct {
	focused      Target
	focusVisible bool
	stack        []focusSnapshot
}

type focusSnapshot struct {
	target       Target
	focusVisible bool
}

// NewFocusManager creates a FocusManager with no active focus.
func NewFocusManager() *FocusManager {
	return &FocusManager{}
}

// Focus sets the focus to the given target. Any previously focused target
// receives a blur event first. If t is nil, it is equivalent to Blur.
// If t is already focused, this is a no-op.
func (fm *FocusManager) Focus(t Target) {
	fm.FocusVisibleTarget(t, true)
}

// FocusVisibleTarget sets focus and records whether the focus-visible visual
// state should be exposed for the focused target.
func (fm *FocusManager) FocusVisibleTarget(t Target, focusVisible bool) {
	if fm.focused == t {
		fm.focusVisible = focusVisible && t != nil
		return
	}
	if fm.focused != nil {
		fm.focused.HandleEvent(Event{Type: EventBlur, Target: fm.focused})
	}
	fm.focused = t
	fm.focusVisible = focusVisible && t != nil
	if t != nil {
		t.HandleEvent(Event{Type: EventFocus, Target: t})
	}
}

// Focused returns the currently focused target, or nil if nothing is focused.
func (fm *FocusManager) Focused() Target {
	return fm.focused
}

// FocusVisible reports whether the focused target should render focus-visible.
func (fm *FocusManager) FocusVisible() bool {
	return fm.focused != nil && fm.focusVisible
}

// Blur removes focus from the current target, dispatching a blur event.
// If nothing is focused, this is a no-op.
func (fm *FocusManager) Blur() {
	if fm.focused != nil {
		fm.focused.HandleEvent(Event{Type: EventBlur, Target: fm.focused})
		fm.focused = nil
		fm.focusVisible = false
	}
}

// Push saves the currently focused target on a LIFO stack and then blurs it,
// allowing a modal or overlay to take focus temporarily. If nothing is focused,
// nil is saved on the stack.
func (fm *FocusManager) Push() {
	fm.stack = append(fm.stack, focusSnapshot{target: fm.focused, focusVisible: fm.focusVisible})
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
	fm.FocusVisibleTarget(saved.target, saved.focusVisible)
}

// HandleDisappearance checks whether the focused target still exists in the
// active set. If it doesn't, a blur event is dispatched and focus is cleared.
// active contains every target present in the current frame's tree.
func (fm *FocusManager) HandleDisappearance(active map[Target]bool) {
	if fm.focused != nil && !active[fm.focused] {
		fm.focused.HandleEvent(Event{Type: EventBlur, Target: fm.focused})
		fm.focused = nil
		fm.focusVisible = false
	}
}
