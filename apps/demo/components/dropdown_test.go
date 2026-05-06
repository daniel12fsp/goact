package components

import (
	"testing"
)

func TestDropdownDemo(t *testing.T) {
	el := DropdownDemo()

	if el.Type == "" {
		t.Error("Element.Type is empty")
	}

	if el.Props == nil {
		t.Error("Element.Props is nil")
	}

	value, ok := el.Props["value"]
	if !ok {
		t.Error("value property not found")
	}
	if value != "Select item" {
		t.Errorf("value = %q, want %q", value, "Select item")
	}

	allowFilter, ok := el.Props["allowFilter"]
	if !ok {
		t.Error("allowFilter property not found")
	}
	if allowFilter != true {
		t.Errorf("allowFilter = %v, want true", allowFilter)
	}

	filterPlaceholder, ok := el.Props["filterPlaceholder"]
	if !ok {
		t.Error("filterPlaceholder property not found")
	}
	if filterPlaceholder != "Search items" {
		t.Errorf("filterPlaceholder = %q, want %q", filterPlaceholder, "Search items")
	}

	maxVisible, ok := el.Props["maxVisible"]
	if !ok {
		t.Error("maxVisible property not found")
	}
	if maxVisible != 5 {
		t.Errorf("maxVisible = %v, want 5", maxVisible)
	}

	items, ok := el.Props["items"]
	if !ok {
		t.Error("items property not found")
	}
	itemList, ok := items.([]string)
	if !ok {
		t.Fatal("items is not []string")
	}
	if len(itemList) != 6 {
		t.Errorf("items length = %d, want 6", len(itemList))
	}
	if itemList[0] != "CPU" {
		t.Errorf("items[0] = %q, want %q", itemList[0], "CPU")
	}
}
