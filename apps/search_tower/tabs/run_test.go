package tabs

import "testing"

func TestRunTabSource_GetItemsReturnsNil(t *testing.T) {
	s := NewRunTabSource()
	items := s.GetItems()
	if items != nil {
		t.Fatalf("GetItems = %v, want nil", items)
	}
}

func TestRunTabSource_FilterReturnsNil(t *testing.T) {
	s := NewRunTabSource()
	items := s.Filter("any")
	if items != nil {
		t.Fatalf("Filter = %v, want nil", items)
	}
}

func TestRunTabSource_OnSelectIsNoop(t *testing.T) {
	s := NewRunTabSource()
	// OnSelect must not panic for any item
	s.OnSelect(TabItem{ID: "test", Label: "Test", Exec: "test"})
	s.OnSelect(TabItem{})
}
