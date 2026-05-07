package automation

import "context"

// StepLoader loads automation step definitions from a file.
type StepLoader interface {
	LoadStepsFile(path string) ([]Step, error)
}

// StepExecutor executes a sequence of automation steps.
type StepExecutor interface {
	Execute(ctx context.Context, steps []Step) error
}
