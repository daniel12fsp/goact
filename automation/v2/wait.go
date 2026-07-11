package v2

import (
	"time"
)

func ApplicationIdle(o Observation) (bool, string) { return true, "idle" }
func (s *Session) WaitUntil(cond Condition, timeout time.Duration) error {
	if cond == nil {
		cond = ApplicationIdle
	}
	deadline := s.clock.Now().Add(timeout)
	if timeout <= 0 {
		deadline = s.clock.Now().Add(time.Second)
	}
	for !s.clock.Now().After(deadline) {
		obs, err := s.Observe(ObserveRequest{})
		if err != nil {
			return err
		}
		ok, _ := cond(obs)
		if ok && !s.runtime.IsDirty() {
			return nil
		}
		s.advanceFrameTime()
	}
	return autoErr("WaitUntil", ErrTimeout, timeout.String(), nil)
}
