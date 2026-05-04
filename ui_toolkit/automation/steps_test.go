package automation

import "testing"

func TestValidateSteps_OK(t *testing.T) {
	steps := []Step{
		{Action: ActionFocus, ComponentID: "demo-input"},
		{Action: ActionTyping, ComponentID: "demo-input", Text: "h"},
		{Action: ActionTyping, ComponentID: "demo-input", Text: "i"},
		{Assert: AssertTextContains, Value: "hi"},
	}
	if err := ValidateSteps(steps); err != nil {
		t.Fatalf("ValidateSteps returned error: %v", err)
	}
}

func TestValidateSteps_ErrorContainsIndexAndField(t *testing.T) {
	err := ValidateSteps([]Step{{Action: ActionTyping, ComponentID: "demo-input"}})
	if err == nil {
		t.Fatal("expected validation error")
	}
	if err.Error() != "step[0].text is required" {
		t.Fatalf("unexpected error: %v", err)
	}
}
