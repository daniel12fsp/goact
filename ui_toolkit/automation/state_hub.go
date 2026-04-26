package automation

import "ui_toolkit/ui/components"

type StateHub struct {
	components map[string]components.StateComponent
	focusedID  string
}

func NewStateHub() *StateHub {
	return &StateHub{
		components: make(map[string]components.StateComponent),
	}
}

func (sh *StateHub) Register(id string, comp components.StateComponent) {
	if id == "" {
		return
	}
	sh.components[id] = comp
}

func (sh *StateHub) Unregister(id string) {
	delete(sh.components, id)
}

func (sh *StateHub) Get(id string) (components.StateComponent, bool) {
	comp, ok := sh.components[id]
	return comp, ok
}

func (sh *StateHub) GetAll() map[string]components.StateComponent {
	result := make(map[string]components.StateComponent)
	for k, v := range sh.components {
		result[k] = v
	}
	return result
}

func (sh *StateHub) SetFocused(id string) {
	sh.focusedID = id
}

func (sh *StateHub) GetFocused() string {
	return sh.focusedID
}

func (sh *StateHub) ClearFocused() {
	sh.focusedID = ""
}

func (sh *StateHub) GetAllState() map[string]ComponentState {
	result := make(map[string]ComponentState)
	for id, comp := range sh.components {
		state := comp.GetState()
		state.Focused = (id == sh.focusedID)
		result[id] = state
	}
	return result
}
