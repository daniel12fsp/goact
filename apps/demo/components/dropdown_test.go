package components

import (
	"testing"
)

func TestDropdownDemoMeta(t *testing.T) {
	el := DropdownDemo()

	if el.Type == "" {
		t.Error("Element.Type is empty")
	}

	if el.Props == nil {
		t.Error("Element.Props is nil")
	}
}

func TestDropdownDemoValue(t *testing.T) {
	el := DropdownDemo()

	value, ok := el.Props["value"]
	if !ok {
		t.Fatal("value property not found")
	}
	if value != "Select item" {
		t.Errorf("value = %q, want %q", value, "Select item")
	}
}

func TestDropdownDemoAllowFilter(t *testing.T) {
	el := DropdownDemo()

	allowFilter, ok := el.Props["allowFilter"]
	if !ok {
		t.Fatal("allowFilter property not found")
	}
	if allowFilter != true {
		t.Errorf("allowFilter = %v, want true", allowFilter)
	}
}

func TestDropdownDemoFilterPlaceholder(t *testing.T) {
	el := DropdownDemo()

	filterPlaceholder, ok := el.Props["filterPlaceholder"]
	if !ok {
		t.Fatal("filterPlaceholder property not found")
	}
	if filterPlaceholder != "Search items" {
		t.Errorf("filterPlaceholder = %q, want %q", filterPlaceholder, "Search items")
	}
}

func TestDropdownDemoMaxVisible(t *testing.T) {
	el := DropdownDemo()

	maxVisible, ok := el.Props["maxVisible"]
	if !ok {
		t.Fatal("maxVisible property not found")
	}
	if maxVisible != 5 {
		t.Errorf("maxVisible = %v, want 5", maxVisible)
	}
}

func TestDropdownDemoItems(t *testing.T) {
	el := DropdownDemo()

	items, ok := el.Props["items"]
	if !ok {
		t.Fatal("items property not found")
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
