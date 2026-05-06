package tabs

import "testing"

func TestWindowTabSource_GetItemsReturnsNil(t *testing.T) {
	s := NewWindowTabSource()
	items := s.GetItems()
	if items != nil {
		t.Fatalf("GetItems = %v, want nil", items)
	}
}

func TestWindowTabSource_FilterReturnsNil(t *testing.T) {
	s := NewWindowTabSource()
	items := s.Filter("any")
	if items != nil {
		t.Fatalf("Filter = %v, want nil", items)
	}
}

func TestWindowTabSource_OnSelectIsNoop(t *testing.T) {
	s := NewWindowTabSource()
	// OnSelect must not panic for any item
	s.OnSelect(TabItem{ID: "test", Label: "Test", Exec: "test"})
	s.OnSelect(TabItem{})
}
