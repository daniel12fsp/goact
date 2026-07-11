package v2

import (
	"fmt"

	"toolkit/core"
)

const eventSource = "automation/v2"

type eventQueuer interface{ QueueEvent(core.Event) }

func (s *Session) queue(evt core.Event) error {
	q, ok := s.driver.(eventQueuer)
	if !ok {
		return autoErr("action", ErrActionFailed, "driver lacks QueueEvent", nil)
	}
	q.QueueEvent(evt)
	return nil
}

func (s *Session) Click(sel Selector) (ActResult, error) {
	return s.pointerAction("Click", sel, func(n CompactNode) []core.Event {
		x := n.Position.X + n.Size.Width/2
		y := n.Position.Y + n.Size.Height/2
		return []core.Event{
			{Type: core.EventPointer, Data: core.PointerEventData{X: x, Y: y, Source: eventSource}},
			{Type: core.EventClick, Data: core.PointerEventData{X: x, Y: y, Button: 1, Buttons: 1, Source: eventSource}},
			{Type: core.EventPointer, Data: core.PointerEventData{X: x, Y: y, Button: 1, Buttons: 0, Source: eventSource}},
		}
	})
}

func (s *Session) Focus(sel Selector) (ActResult, error) { return s.Click(sel) }

func (s *Session) Blur() (ActResult, error) {
	before, err := s.Observe(ObserveRequest{})
	if err != nil {
		return ActResult{}, err
	}
	if err := s.queue(core.Event{Type: core.EventBlur}); err != nil {
		return ActResult{}, err
	}
	if err := s.settle(); err != nil {
		return ActResult{}, err
	}
	after, err := s.Observe(ObserveRequest{})
	if err != nil {
		return ActResult{}, err
	}
	return ActResult{Before: before, After: after, Changes: diffObs("", before, after), Events: []string{string(core.EventBlur)}}, nil
}

func (s *Session) Scroll(sel Selector, dx, dy int) (ActResult, error) {
	return s.pointerAction("Scroll", sel, func(n CompactNode) []core.Event {
		x := n.Position.X + n.Size.Width/2
		y := n.Position.Y + n.Size.Height/2
		button := 5
		if dy < 0 {
			button = 4
		}
		if dx < 0 {
			button = 6
		}
		if dx > 0 {
			button = 7
		}
		return []core.Event{{Type: core.EventScroll, Data: core.PointerEventData{X: x, Y: y, Button: button, Source: eventSource}}}
	})
}

func (s *Session) pointerAction(op string, sel Selector, build func(CompactNode) []core.Event) (ActResult, error) {
	before, err := s.Observe(ObserveRequest{})
	if err != nil {
		return ActResult{}, err
	}
	ref, n, err := s.resolveOne(sel)
	if err != nil {
		return ActResult{}, autoErr(op, ErrActionFailed, fmt.Sprintf("selector=%+v", sel), err)
	}
	evs := build(n)
	names := make([]string, len(evs))
	for i, e := range evs {
		names[i] = string(e.Type)
		if err := s.queue(e); err != nil {
			return ActResult{}, err
		}
	}
	if err := s.settle(); err != nil {
		return ActResult{}, err
	}
	after, err := s.Observe(ObserveRequest{})
	if err != nil {
		return ActResult{}, err
	}
	return ActResult{Target: ref, Events: names, Before: before, After: after, Changes: diffObs("", before, after)}, nil
}

func (s *Session) Type(sel Selector, text string) (ActResult, error) {
	ar, err := s.Focus(sel)
	if err != nil {
		return ar, err
	}
	before := ar.Before
	for _, r := range text {
		if err := s.queue(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Rune: r, Key: string(r), Source: eventSource}}); err != nil {
			return ar, err
		}
	}
	if err := s.settle(); err != nil {
		return ar, err
	}
	after, err := s.Observe(ObserveRequest{})
	if err != nil {
		return ar, err
	}
	ar.After = after
	ar.Before = before
	ar.Events = append(ar.Events, "type:"+text)
	ar.Changes = diffObs("", before, after)
	return ar, nil
}

func (s *Session) ReplaceText(sel Selector, text string) (ActResult, error) {
	ar, err := s.Focus(sel)
	if err != nil {
		return ar, err
	}
	before := ar.Before
	if err := s.queue(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "ControlLeft", Modifiers: core.CtrlMask, Source: eventSource}}); err != nil {
		return ar, err
	}
	if err := s.queue(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "a", Modifiers: core.CtrlMask, Source: eventSource}}); err != nil {
		return ar, err
	}
	if err := s.queue(core.Event{Type: core.EventKeyUp, Data: core.KeyEventData{Key: "ControlLeft", Source: eventSource}}); err != nil {
		return ar, err
	}
	for _, r := range text {
		if err := s.queue(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Rune: r, Key: string(r), Source: eventSource}}); err != nil {
			return ar, err
		}
	}
	if err := s.settle(); err != nil {
		return ar, err
	}
	after, err := s.Observe(ObserveRequest{})
	if err != nil {
		return ar, err
	}
	ar.Before = before
	ar.After = after
	ar.Events = append(ar.Events, "replace:"+text)
	ar.Changes = diffObs("", before, after)
	return ar, nil
}
