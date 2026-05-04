package automation

import (
	"encoding/json"
	"fmt"
	"os"
)

type AssertType string

const (
	AssertTextContains         AssertType = "textContains"
	AssertComponentExists      AssertType = "componentExists"
	AssertComponentValueEquals AssertType = "componentValueEquals"
)

type Step struct {
	Action      ActionType           `json:"action,omitempty"`
	Assert      AssertType           `json:"assert,omitempty"`
	ComponentID string               `json:"componentId,omitempty"`
	Text        string               `json:"text,omitempty"`
	Value       any                  `json:"value,omitempty"`
	Patch       *ComponentStatePatch `json:"patch,omitempty"`
	TimeoutMS   int                  `json:"timeoutMs,omitempty"`
	Dispatch    *Action              `json:"dispatch,omitempty"`
}

func LoadStepsFile(path string) ([]Step, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read steps file: %w", err)
	}
	var steps []Step
	if err := json.Unmarshal(raw, &steps); err != nil {
		return nil, fmt.Errorf("parse steps JSON: %w", err)
	}
	if err := ValidateSteps(steps); err != nil {
		return nil, err
	}
	return steps, nil
}

func ValidateSteps(steps []Step) error {
	for i, step := range steps {
		if step.Action == "" && step.Assert == "" {
			return stepFieldErr(i, "action/assert", "one of action or assert is required")
		}
		if step.Action != "" && step.Assert != "" {
			return stepFieldErr(i, "action/assert", "action and assert cannot both be set")
		}
		if step.Action != "" {
			if err := validateActionStep(i, step); err != nil {
				return err
			}
			continue
		}
		if err := validateAssertStep(i, step); err != nil {
			return err
		}
	}
	return nil
}

func validateActionStep(i int, step Step) error {
	switch step.Action {
	case ActionClick, ActionFocus:
		if step.ComponentID == "" {
			return stepFieldErr(i, "componentId", "is required")
		}
	case ActionTypeText, ActionTyping:
		if step.ComponentID == "" {
			return stepFieldErr(i, "componentId", "is required")
		}
		if step.Text == "" {
			return stepFieldErr(i, "text", "is required")
		}
	case ActionSetState:
		if step.ComponentID == "" {
			return stepFieldErr(i, "componentId", "is required")
		}
		if step.Patch == nil {
			return stepFieldErr(i, "patch", "is required")
		}
	case ActionDispatch:
		if step.Dispatch == nil {
			return stepFieldErr(i, "dispatch", "is required")
		}
	case ActionWait:
		if step.TimeoutMS < 0 {
			return stepFieldErr(i, "timeoutMs", "must be >= 0")
		}
	case ActionBlur:
	default:
		return stepFieldErr(i, "action", fmt.Sprintf("unsupported action %q", step.Action))
	}
	return nil
}

func validateAssertStep(i int, step Step) error {
	switch step.Assert {
	case AssertTextContains:
		if step.Value == nil {
			return stepFieldErr(i, "value", "is required")
		}
	case AssertComponentExists:
		if step.ComponentID == "" {
			return stepFieldErr(i, "componentId", "is required")
		}
	case AssertComponentValueEquals:
		if step.ComponentID == "" {
			return stepFieldErr(i, "componentId", "is required")
		}
		if step.Value == nil {
			return stepFieldErr(i, "value", "is required")
		}
	default:
		return stepFieldErr(i, "assert", fmt.Sprintf("unsupported assert %q", step.Assert))
	}
	return nil
}

func stepFieldErr(idx int, field, msg string) error {
	return fmt.Errorf("step[%d].%s %s", idx, field, msg)
}
