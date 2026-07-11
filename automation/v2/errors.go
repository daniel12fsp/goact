package v2

import (
	"errors"
	"toolkit/ferror"
)

var (
	ErrNoMatch            = errors.New("NO_MATCH")
	ErrAmbiguous          = errors.New("AMBIGUOUS")
	ErrStaleReference     = errors.New("STALE_REFERENCE")
	ErrTimeout            = errors.New("TIMEOUT")
	ErrUnsupportedBackend = errors.New("UNSUPPORTED_BACKEND")
	ErrStartFailed        = errors.New("START_FAILED")
	ErrObserveFailed      = errors.New("OBSERVE_FAILED")
	ErrActionFailed       = errors.New("ACTION_FAILED")
	ErrAssertFailed       = errors.New("ASSERT_FAILED")
)

func autoErr(op string, code error, input string, cause error) error {
	if cause == nil {
		cause = code
	} else {
		cause = errors.Join(code, cause)
	}
	return ferror.Errorf("automation/v2", op, input, cause)
}
