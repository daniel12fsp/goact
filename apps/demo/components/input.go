package components

import dsl "ui_toolkit/dsl"

func InputDemo() dsl.Element {
	return dsl.Input(map[string]any{"placeholder": "Type here"})
}
