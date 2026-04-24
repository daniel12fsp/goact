package components

import dsl "ui_toolkit/dsl"

func DropdownDemo() dsl.Element {
	return dsl.Dropdown(map[string]any{
		"value":             "Select item",
		"allowFilter":       true,
		"filterPlaceholder": "Search items",
		"maxVisible":        5,
		"items":             []string{"CPU", "RAM", "Disk", "Battery", "Volume", "Datetime"},
	}, nil)
}
