package core

import (
	"fmt"

	"toolkit/render"
)

// FocusManager tracks the currently focused target and handles focus/blur
// lifecycle, including automatic blur when the focused target disappears
// from the active tree.
type FocusManager struct {
	focused       render.InstanceKey
	focusVisible  bool
	platformSaved render.InstanceKey // saved when platform window loses focus, restored on regain
	diagTrace     func(string)       // nil == diagnostics off
}

// NewFocusManager creates a FocusManager with no active focus.
func NewFocusManager() *FocusManager {
	return &FocusManager{}
}

func (fm *FocusManager) tracef(format string, args ...interface{}) {
	if fm.diagTrace != nil {
		fm.diagTrace(fmt.Sprintf(format, args...))
	}
}

// Focus sets the focus to the given target identity.
// If identity is "", it is equivalent to Blur.
// If already focused, this is a no-op.
func (fm *FocusManager) Focus(identity render.InstanceKey) {
	fm.FocusVisibleTarget(identity, true)
}

// FocusVisibleTarget sets focus and records whether the focus-visible visual
// state should be exposed for the focused target.
func (fm *FocusManager) FocusVisibleTarget(identity render.InstanceKey, focusVisible bool) {
	if fm.focused == identity {
		fm.focusVisible = focusVisible && identity != ""
		return
	}
	fm.focused = identity
	fm.focusVisible = focusVisible && identity != ""
}

// Focused returns the currently focused target identity, or empty string if none.
func (fm *FocusManager) Focused() render.InstanceKey {
	return fm.focused
}

// FocusVisible reports whether the focused target should render focus-visible.
func (fm *FocusManager) FocusVisible() bool {
	return fm.focused != "" && fm.focusVisible
}

// Blur removes focus from the current target.
func (fm *FocusManager) Blur() {
	fm.focused = ""
	fm.focusVisible = false
}

// HandleDisappearance checks whether the focused target still exists in the
// active set. If it doesn't, focus is cleared.
func (fm *FocusManager) HandleDisappearance(active map[render.InstanceKey]bool) {
	if fm.focused != "" && !active[fm.focused] {
		fm.focused = ""
		fm.focusVisible = false
	}
	if fm.platformSaved != "" && !active[fm.platformSaved] {
		fm.platformSaved = ""
	}
}

// PlatformBlur saves the currently focused target and then blurs it.
func (fm *FocusManager) PlatformBlur() {
	fm.tracef("[focus] PlatformBlur saved_was_set=%v focused_was_set=%v", fm.platformSaved != "", fm.focused != "")
	fm.platformSaved = fm.focused
	fm.Blur()
}

// PlatformFocus restores the target saved by PlatformBlur, if any.
func (fm *FocusManager) PlatformFocus() {
	if fm.focused != "" || fm.platformSaved == "" {
		fm.tracef("[focus] PlatformFocus SKIP focused=%v saved=%v", fm.focused != "", fm.platformSaved != "")
		return
	}
	fm.Focus(fm.platformSaved)
	fm.tracef("[focus] PlatformFocus RESTORE target=%s", fm.platformSaved)
	fm.platformSaved = ""
}
