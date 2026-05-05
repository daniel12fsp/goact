package components

import dsl "toolkit/dsl"

// InputDemo returns an input demo element.
func InputDemo() dsl.Element {
	return dsl.Input(map[string]any{"name": "demo-input", "placeholder": "Type here"})
}
