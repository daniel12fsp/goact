package components

// SelectionModel manages a list of selected IDs with optional multi-select.
type SelectionModel struct {
	selected []string
	multi    bool
	onChange func()
}

// NewSelectionModel creates a SelectionModel.
// When multi is false, only a single ID can be selected at a time.
// onChange is called when the selection changes.
func NewSelectionModel(multi bool, onChange func()) *SelectionModel {
	return &SelectionModel{multi: multi, onChange: onChange}
}

// Selected returns the current selection slice.
func (sm *SelectionModel) Selected() []string {
	return sm.selected
}

// IsSelected reports whether id is in the selection.
func (sm *SelectionModel) IsSelected(id string) bool {
	for _, s := range sm.selected {
		if s == id {
			return true
		}
	}
	return false
}

// OnClick processes a click on an item ID.
// Returns true if the selection changed.
func (sm *SelectionModel) OnClick(id string, ctrlHeld, shiftHeld bool) bool {
	if id == "" {
		return false
	}

	if sm.multi && ctrlHeld {
		// Toggle selection for this item.
		for i, s := range sm.selected {
			if s == id {
				sm.selected = append(sm.selected[:i], sm.selected[i+1:]...)
				sm.fire()
				return true
			}
		}
		sm.selected = append(sm.selected, id)
		sm.fire()
		return true
	}

	// Single select (or multi without ctrl).
	if len(sm.selected) == 1 && sm.selected[0] == id {
		return false // Already selected, no change.
	}
	sm.selected = []string{id}
	sm.fire()
	return true
}

// Clear empties the selection.
func (sm *SelectionModel) Clear() {
	if len(sm.selected) == 0 {
		return
	}
	sm.selected = nil
	sm.fire()
}

// Set replaces the entire selection with the given IDs.
func (sm *SelectionModel) Set(ids []string) {
	sm.selected = ids
	sm.fire()
}

func (sm *SelectionModel) fire() {
	if sm.onChange != nil {
		sm.onChange()
	}
}
