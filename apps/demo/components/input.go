package components

import dsl "ui_toolkit/dsl"

// InputDemo returns an input demo element.
func InputDemo() dsl.Element {
	return dsl.Input(map[string]any{"name": "demo-input", "placeholder": "Type here"})
}
