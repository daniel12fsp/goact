package automation

import (
	"os"
	"path/filepath"
	"testing"
)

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

func TestValidateSteps_BothActionAndAssert(t *testing.T) {
	err := ValidateSteps([]Step{{Action: ActionClick, Assert: AssertTextContains}})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateSteps_NeitherActionNorAssert(t *testing.T) {
	err := ValidateSteps([]Step{{}})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateSteps_UnknownAction(t *testing.T) {
	err := ValidateSteps([]Step{{Action: "unknown"}})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateSteps_UnknownAssert(t *testing.T) {
	err := ValidateSteps([]Step{{Assert: "unknown"}})
	if err == nil {
		t.Fatal("expected error")
	}
}

// --- Individual validators ---

func TestValidateSetState_Valid(t *testing.T) {
	patch := ComponentStatePatch{Value: "x"}
	err := validateSetState(0, Step{ComponentID: "c", Patch: &patch})
	if err != nil {
		t.Fatal(err)
	}
}

func TestValidateSetState_MissingComponentID(t *testing.T) {
	patch := ComponentStatePatch{Value: "x"}
	err := validateSetState(0, Step{Patch: &patch})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateSetState_MissingPatch(t *testing.T) {
	err := validateSetState(0, Step{ComponentID: "c"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateDispatch_Valid(t *testing.T) {
	err := validateDispatch(0, Step{Dispatch: &Action{Type: ActionClick, ComponentID: "x"}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestValidateDispatch_Nil(t *testing.T) {
	err := validateDispatch(0, Step{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateKeyPress_Valid(t *testing.T) {
	err := validateKeyPress(0, Step{Value: uint32(42)})
	if err != nil {
		t.Fatal(err)
	}
}

func TestValidateKeyPress_Nil(t *testing.T) {
	err := validateKeyPress(0, Step{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateWait_Valid(t *testing.T) {
	err := validateWait(0, Step{TimeoutMS: 0})
	if err != nil {
		t.Fatal(err)
	}
	err = validateWait(0, Step{TimeoutMS: 100})
	if err != nil {
		t.Fatal(err)
	}
}

func TestValidateWait_Negative(t *testing.T) {
	err := validateWait(0, Step{TimeoutMS: -1})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateComponentID_Missing(t *testing.T) {
	err := validateComponentID(0, Step{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateComponentIDAndText_MissingText(t *testing.T) {
	err := validateComponentIDAndText(0, Step{ComponentID: "c"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadStepsFile_Valid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "steps.json")
	data := `[{"action":"focus","componentId":"demo-input"}]`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	steps, err := LoadStepsFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 1 {
		t.Fatalf("got %d steps, want 1", len(steps))
	}
}

func TestLoadStepsFile_MissingFile(t *testing.T) {
	_, err := LoadStepsFile("/nonexistent/path/steps.json")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadStepsFile_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "steps.json")
	if err := os.WriteFile(path, []byte(`not json`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadStepsFile(path)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadStepsFile_InvalidStep(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "steps.json")
	data := `[{"action":"unknownAction"}]`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadStepsFile(path)
	if err == nil {
		t.Fatal("expected error")
	}
}

// --- assert validators ---

func TestValidateAssertStep_TextContains_MissingValue(t *testing.T) {
	err := validateAssertStep(0, Step{Assert: AssertTextContains})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateAssertStep_ComponentExists_MissingID(t *testing.T) {
	err := validateAssertStep(0, Step{Assert: AssertComponentExists})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateAssertStep_ComponentValueEquals_MissingID(t *testing.T) {
	err := validateAssertStep(0, Step{Assert: AssertComponentValueEquals, Value: "x"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateAssertStep_ComponentValueEquals_MissingValue(t *testing.T) {
	err := validateAssertStep(0, Step{Assert: AssertComponentValueEquals, ComponentID: "c"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateAssertStep_FocusedEquals_MissingID(t *testing.T) {
	err := validateAssertStep(0, Step{Assert: AssertFocusedEquals})
	if err == nil {
		t.Fatal("expected error")
	}
}
