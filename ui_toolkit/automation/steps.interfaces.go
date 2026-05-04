package automation

import "context"

type StepLoader interface {
	LoadStepsFile(path string) ([]Step, error)
}

type StepExecutor interface {
	Execute(ctx context.Context, steps []Step) error
}
