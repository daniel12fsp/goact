package flex

import (
	"strings"
	"testing"
)

func TestPreviewStatus(t *testing.T) {
	status := PreviewStatus()
	want := "CSS Flexbox content-box compatibility preview"
	if status != want {
		t.Fatalf("PreviewStatus() = %q, want %q", status, want)
	}
}

func TestAggregatedError_Empty(t *testing.T) {
	agg := &AggregatedError{}
	want := "no validation errors"
	if got := agg.Error(); got != want {
		t.Fatalf("AggregatedError{}.Error() = %q, want %q", got, want)
	}
}

func TestAggregatedError_Formatting(t *testing.T) {
	agg := &AggregatedError{}
	agg.Add("root/child[0]", "flex-grow", "abc", "invalid number")
	agg.Add("root/child[0]", "flex-basis", "1em", "unsupported unit")

	msg := agg.Error()

	if !strings.Contains(msg, "2 validation error(s)") {
		t.Fatalf("missing count header in:\n%s", msg)
	}
	if !strings.Contains(msg, "root/child[0]") {
		t.Fatalf("missing path context in:\n%s", msg)
	}
	if !strings.Contains(msg, "flex-grow") || !strings.Contains(msg, "flex-basis") {
		t.Fatalf("missing property names in:\n%s", msg)
	}
	if !strings.Contains(msg, "abc") || !strings.Contains(msg, "1em") {
		t.Fatalf("missing raw values in:\n%s", msg)
	}

	// Each error already appears on a separate line by construction (newline between entries).
}

func TestValidationError_NoPath(t *testing.T) {
	ve := &ValidationError{
		Property: "box-sizing",
		RawValue: "border-box",
		Message:  "unsupported box-sizing value; only content-box is accepted",
	}
	msg := ve.Error()

	if !strings.Contains(msg, "box-sizing") {
		t.Fatalf("missing property in: %s", msg)
	}
	if !strings.Contains(msg, "border-box") {
		t.Fatalf("missing raw value in: %s", msg)
	}
	if !strings.Contains(msg, "unsupported") {
		t.Fatalf("missing message in: %s", msg)
	}
	// Path should NOT appear since it was empty.
	if strings.Contains(msg, "root/") {
		t.Fatalf("unexpected path in pathless error: %s", msg)
	}
}

func TestAggregatedError_Len(t *testing.T) {
	agg := &AggregatedError{}
	if agg.Len() != 0 {
		t.Fatalf("empty aggregator: got Len() = %d, want 0", agg.Len())
	}

	agg.Add("root", "direction", "sideways", "invalid direction token")
	if agg.Len() != 1 {
		t.Fatalf("after 1 add: got Len() = %d, want 1", agg.Len())
	}

	agg.Add("root/child[0]", "grow", "NaN", "not a number")
	if agg.Len() != 2 {
		t.Fatalf("after 2 adds: got Len() = %d, want 2", agg.Len())
	}
}

func TestAggregatedError_ImplementsError(t *testing.T) {
	var err error = &AggregatedError{}
	_ = err
}

func TestValidateContainerConfig_Valid(t *testing.T) {
	agg := &AggregatedError{}
	cfg := &CSSContainerConfig{
		Direction:      "row",
		Wrap:           "nowrap",
		JustifyContent: "flex-start",
		AlignItems:     "stretch",
		AlignContent:   "flex-start",
		Gap:            "0",
		BoxSizing:      "content-box",
	}
	ValidateContainerConfig(cfg, "root", agg)
	if agg.Len() != 0 {
		t.Fatalf("ValidateContainerConfig with valid config: got %d errors: %s", agg.Len(), agg.Error())
	}
}

func TestValidateContainerConfig_InvalidDirection(t *testing.T) {
	agg := &AggregatedError{}
	cfg := &CSSContainerConfig{Direction: "sideways"}
	ValidateContainerConfig(cfg, "root", agg)
	if agg.Len() != 1 {
		t.Fatalf("ValidateContainerConfig with invalid direction: got %d errors, want 1", agg.Len())
	}
	msg := agg.Error()
	if !strings.Contains(msg, "sideways") {
		t.Fatalf("expected error to mention 'sideways':\n%s", msg)
	}
}

func TestValidateContainerConfig_UnsupportedBoxSizing(t *testing.T) {
	agg := &AggregatedError{}
	cfg := &CSSContainerConfig{BoxSizing: "border-box"}
	ValidateContainerConfig(cfg, "root", agg)
	if agg.Len() != 1 {
		t.Fatalf("ValidateContainerConfig with border-box: got %d errors, want 1", agg.Len())
	}
	msg := agg.Error()
	if !strings.Contains(msg, "border-box") {
		t.Fatalf("expected error to mention 'border-box':\n%s", msg)
	}
	if !strings.Contains(msg, "ValidateBoxSizing") {
		t.Fatalf("expected error to mention ValidateBoxSizing:\n%s", msg)
	}
}

func TestValidateContainerConfig_Nil(t *testing.T) {
	agg := &AggregatedError{}
	ValidateContainerConfig(nil, "root", agg)
	if agg.Len() != 0 {
		t.Fatalf("ValidateContainerConfig(nil): got %d errors, want 0", agg.Len())
	}
}

func TestValidateContainerConfig_EmptyDefaults(t *testing.T) {
	// Empty fields mean default CSS values and should not produce errors.
	agg := &AggregatedError{}
	cfg := &CSSContainerConfig{}
	ValidateContainerConfig(cfg, "root", agg)
	if agg.Len() != 0 {
		t.Fatalf("ValidateContainerConfig with empty defaults: got %d errors, want 0: %s", agg.Len(), agg.Error())
	}
}

func TestValidateItemConfig_Valid(t *testing.T) {
	agg := &AggregatedError{}
	cfg := &CSSItemConfig{
		Grow:      "1",
		Shrink:    "0",
		Basis:     "25%",
		Order:     "2",
		AlignSelf: "auto",
	}
	ValidateItemConfig(cfg, "root/child[0]", agg)
	if agg.Len() != 0 {
		t.Fatalf("ValidateItemConfig with valid config: got %d errors: %s", agg.Len(), agg.Error())
	}
}

func TestValidateItemConfig_InvalidGrow(t *testing.T) {
	agg := &AggregatedError{}
	cfg := &CSSItemConfig{Grow: "abc"}
	ValidateItemConfig(cfg, "root/child[0]", agg)
	if agg.Len() != 1 {
		t.Fatalf("ValidateItemConfig with invalid grow: got %d errors, want 1", agg.Len())
	}
	msg := agg.Error()
	if !strings.Contains(msg, "abc") {
		t.Fatalf("expected error to mention 'abc':\n%s", msg)
	}
	if !strings.Contains(msg, "flex-grow") {
		t.Fatalf("expected error to mention 'flex-grow':\n%s", msg)
	}
}

func TestValidateItemConfig_NegativeGrow(t *testing.T) {
	agg := &AggregatedError{}
	cfg := &CSSItemConfig{Grow: "-1"}
	ValidateItemConfig(cfg, "root/child[0]", agg)
	if agg.Len() != 1 {
		t.Fatalf("ValidateItemConfig with negative grow: got %d errors, want 1", agg.Len())
	}
}

func TestValidateItemConfig_InvalidBasis(t *testing.T) {
	agg := &AggregatedError{}
	cfg := &CSSItemConfig{Basis: "1em"}
	ValidateItemConfig(cfg, "root/child[0]", agg)
	if agg.Len() != 1 {
		t.Fatalf("ValidateItemConfig with basis '1em': got %d errors, want 1", agg.Len())
	}
	msg := agg.Error()
	if !strings.Contains(msg, "1em") {
		t.Fatalf("expected error to mention '1em':\n%s", msg)
	}
}

func TestValidateItemConfig_UnsupportedBasis(t *testing.T) {
	agg := &AggregatedError{}
	cfg := &CSSItemConfig{Basis: "calc(50% - 1px)"}
	ValidateItemConfig(cfg, "root/child[0]", agg)
	if agg.Len() != 1 {
		t.Fatalf("ValidateItemConfig with calc basis: got %d errors, want 1", agg.Len())
	}
}

func TestValidateItemConfig_InvalidOrder(t *testing.T) {
	agg := &AggregatedError{}
	cfg := &CSSItemConfig{Order: "1.5"}
	ValidateItemConfig(cfg, "root/child[0]", agg)
	if agg.Len() != 1 {
		t.Fatalf("ValidateItemConfig with non-integer order: got %d errors, want 1", agg.Len())
	}
}

func TestValidateItemConfig_ValidNegativeOrder(t *testing.T) {
	// CSS order accepts negative integers.
	agg := &AggregatedError{}
	cfg := &CSSItemConfig{Order: "-1"}
	ValidateItemConfig(cfg, "root/child[0]", agg)
	if agg.Len() != 0 {
		t.Fatalf("ValidateItemConfig with order '-1': got %d errors, want 0: %s", agg.Len(), agg.Error())
	}
}

func TestValidateItemConfig_MultipleErrors(t *testing.T) {
	agg := &AggregatedError{}
	cfg := &CSSItemConfig{
		Grow:      "abc",
		Shrink:    "xyz",
		Basis:     "1em",
		Order:     "1.5",
		AlignSelf: "invalid",
	}
	ValidateItemConfig(cfg, "root/child[0]", agg)
	if agg.Len() != 5 {
		t.Fatalf("ValidateItemConfig with 5 invalid fields: got %d errors, want 5: %s", agg.Len(), agg.Error())
	}
	msg := agg.Error()
	if !strings.Contains(msg, "flex-grow") || !strings.Contains(msg, "flex-shrink") {
		t.Fatalf("expected both flex-grow and flex-shrink errors:\n%s", msg)
	}
	if !strings.Contains(msg, "flex-basis") || !strings.Contains(msg, "order") || !strings.Contains(msg, "align-self") {
		t.Fatalf("expected basis, order, and align-self errors:\n%s", msg)
	}
}

func TestValidateItemConfig_Nil(t *testing.T) {
	agg := &AggregatedError{}
	ValidateItemConfig(nil, "root/child[0]", agg)
	if agg.Len() != 0 {
		t.Fatalf("ValidateItemConfig(nil): got %d errors, want 0", agg.Len())
	}
}

func TestValidateItemConfig_EmptyDefaults(t *testing.T) {
	agg := &AggregatedError{}
	cfg := &CSSItemConfig{}
	ValidateItemConfig(cfg, "root/child[0]", agg)
	if agg.Len() != 0 {
		t.Fatalf("ValidateItemConfig with empty defaults: got %d errors, want 0: %s", agg.Len(), agg.Error())
	}
}

func TestValidateItemConfig_BorderBoxRejected(t *testing.T) {
	agg := &AggregatedError{}
	cfg := &CSSItemConfig{BoxSizing: "border-box"}
	ValidateItemConfig(cfg, "root/child[0]", agg)
	if agg.Len() != 1 {
		t.Fatalf("ValidateItemConfig with border-box: got %d errors, want 1", agg.Len())
	}
	msg := agg.Error()
	if !strings.Contains(msg, "border-box") {
		t.Fatalf("expected error to mention 'border-box':\n%s", msg)
	}
}
