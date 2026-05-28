package headless

import "testing"

func TestTextFromDrawOpDataUsesString(t *testing.T) {
	if got := textFromDrawOpData("hello"); got != "hello" {
		t.Fatalf("textFromDrawOpData(string) = %q, want hello", got)
	}
}

func TestTextFromDrawOpDataUsesPlaceholderField(t *testing.T) {
	type props struct {
		Placeholder string
		MaxLength   int
	}
	if got := textFromDrawOpData(props{Placeholder: "type here", MaxLength: 20}); got != "type here" {
		t.Fatalf("textFromDrawOpData(props) = %q, want type here", got)
	}
}

func TestTextFromDrawOpDataUsesPointerPlaceholderField(t *testing.T) {
	type props struct{ Placeholder string }
	if got := textFromDrawOpData(&props{Placeholder: "ptr"}); got != "ptr" {
		t.Fatalf("textFromDrawOpData(*props) = %q, want ptr", got)
	}
}
