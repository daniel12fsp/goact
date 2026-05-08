package automation

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// AssertType classifies the kind of assertion to evaluate.
type AssertType string

const (
	// AssertTextContains asserts that the current screen contains the given text.
	AssertTextContains AssertType = "textContains"
	// AssertComponentExists asserts that a component with the given ID is present.
	AssertComponentExists AssertType = "componentExists"
	// AssertComponentValueEquals asserts that a component's value matches the expected value.
	AssertComponentValueEquals AssertType = "componentValueEquals"
	// AssertFocusedEquals asserts that the currently focused component matches the expected componentId.
	AssertFocusedEquals AssertType = "focusedEquals"
)

// Step defines a single automation operation (action or assertion).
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

// LoadStepsFile reads and parses a JSON step file, validating each step.
func LoadStepsFile(path string) ([]Step, error) {
	raw, err := os.ReadFile(filepath.Clean(path))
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

// ValidateSteps checks each step for required fields and supported action/assert types.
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

var actionValidators = map[ActionType]func(i int, step Step) error{
	ActionClick:    validateComponentID,
	ActionTypeText: validateComponentIDAndText,
	ActionTyping:   validateComponentIDAndText,
	ActionFocus:    validateComponentID,
	ActionSetState: validateSetState,
	ActionDispatch: validateDispatch,
	ActionWait:     validateWait,
	ActionBlur:     func(i int, step Step) error { return nil },
	ActionKeyPress: validateKeyPress,
}

func validateActionStep(i int, step Step) error {
	v, ok := actionValidators[step.Action]
	if !ok {
		return stepFieldErr(i, "action", fmt.Sprintf("unsupported action %q", step.Action))
	}
	return v(i, step)
}

func validateComponentID(i int, step Step) error {
	if step.ComponentID == "" {
		return stepFieldErr(i, "componentId", "is required")
	}
	return nil
}

func validateComponentIDAndText(i int, step Step) error {
	if step.ComponentID == "" {
		return stepFieldErr(i, "componentId", "is required")
	}
	if step.Text == "" {
		return stepFieldErr(i, "text", "is required")
	}
	return nil
}

func validateSetState(i int, step Step) error {
	if step.ComponentID == "" {
		return stepFieldErr(i, "componentId", "is required")
	}
	if step.Patch == nil {
		return stepFieldErr(i, "patch", "is required")
	}
	return nil
}

func validateDispatch(i int, step Step) error {
	if step.Dispatch == nil {
		return stepFieldErr(i, "dispatch", "is required")
	}
	return nil
}

func validateKeyPress(i int, step Step) error {
	if step.Value == nil {
		return stepFieldErr(i, "value", "is required (keySym as uint32)")
	}
	return nil
}

func validateWait(i int, step Step) error {
	if step.TimeoutMS < 0 {
		return stepFieldErr(i, "timeoutMs", "must be >= 0")
	}
	return nil
}

var assertValidators = map[AssertType]func(i int, step Step) error{
	AssertTextContains: func(i int, step Step) error {
		if step.Value == nil {
			return stepFieldErr(i, "value", "is required")
		}
		return nil
	},
	AssertComponentExists: func(i int, step Step) error {
		if step.ComponentID == "" {
			return stepFieldErr(i, "componentId", "is required")
		}
		return nil
	},
	AssertComponentValueEquals: func(i int, step Step) error {
		if step.ComponentID == "" {
			return stepFieldErr(i, "componentId", "is required")
		}
		if step.Value == nil {
			return stepFieldErr(i, "value", "is required")
		}
		return nil
	},
	AssertFocusedEquals: func(i int, step Step) error {
		if step.ComponentID == "" {
			return stepFieldErr(i, "componentId", "is required")
		}
		return nil
	},
}

func validateAssertStep(i int, step Step) error {
	v, ok := assertValidators[step.Assert]
	if !ok {
		return stepFieldErr(i, "assert", fmt.Sprintf("unsupported assert %q", step.Assert))
	}
	return v(i, step)
}

func stepFieldErr(idx int, field, msg string) error {
	return fmt.Errorf("step[%d].%s %s", idx, field, msg)
}
