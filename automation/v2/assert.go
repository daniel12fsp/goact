package v2

import "time"

func (s *Session) Assert(a Assertion) error {
	if a == nil {
		return nil
	}
	obs, err := s.Observe(ObserveRequest{})
	if err != nil {
		return err
	}
	if err := a(obs); err != nil {
		return autoErr("Assert", ErrAssertFailed, "assertion", err)
	}
	return nil
}
func (s *Session) AssertEventually(a Assertion, timeout time.Duration) error {
	return s.WaitUntil(func(o Observation) (bool, string) {
		if a == nil {
			return true, ""
		}
		if err := a(o); err != nil {
			return false, err.Error()
		}
		return true, ""
	}, timeout)
}
