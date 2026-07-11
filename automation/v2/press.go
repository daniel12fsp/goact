package v2

import "toolkit/core"

func (s *Session) Press(keys ...Key) (ActResult, error) {
	before, err := s.Observe(ObserveRequest{})
	if err != nil {
		return ActResult{}, err
	}
	names := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		if err := s.queue(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: string(k), Source: eventSource}}); err != nil {
			return ActResult{}, err
		}
		if err := s.queue(core.Event{Type: core.EventKeyUp, Data: core.KeyEventData{Key: string(k), Source: eventSource}}); err != nil {
			return ActResult{}, err
		}
		names = append(names, string(k))
	}
	if err := s.settle(); err != nil {
		return ActResult{}, err
	}
	after, err := s.Observe(ObserveRequest{})
	if err != nil {
		return ActResult{}, err
	}
	return ActResult{Events: names, Before: before, After: after, Changes: diffObs("", before, after)}, nil
}
