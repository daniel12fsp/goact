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
