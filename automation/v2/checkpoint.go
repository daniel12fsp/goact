package v2

import "strings"

func (s *Session) Checkpoint(name string, capture ...CaptureKind) Diff {
	obs, err := s.Observe(ObserveRequest{})
	if err != nil {
		return Diff{Name: name, Changes: []Change{{Path: "error", After: err.Error()}}}
	}
	prev, ok := s.checkpoints[name]
	s.checkpoints[name] = obs
	if !ok {
		return Diff{Name: name}
	}
	return diffObs(name, prev, obs)
}

func diffObs(name string, a, b Observation) Diff {
	as := strings.Split(semanticFlat(a.Root), "\n")
	bs := strings.Split(semanticFlat(b.Root), "\n")
	limit := len(as)
	if len(bs) > limit {
		limit = len(bs)
	}
	d := Diff{Name: name}
	for i := 0; i < limit; i++ {
		av, bv := "", ""
		if i < len(as) {
			av = as[i]
		}
		if i < len(bs) {
			bv = bs[i]
		}
		if av != bv {
			d.Changes = append(d.Changes, Change{Path: "node", Before: av, After: bv})
		}
	}
	return d
}

func semanticFlat(n CompactNode) string {
	var b strings.Builder
	var walk func(CompactNode)
	walk = func(c CompactNode) {
		b.WriteString(c.Ref.Key + "|" + c.Role + "|" + c.Name + "|" + c.Text + "|" + c.Value + "|" + c.Style + "|" + c.HoverStyle + "|" + c.PressedStyle + "|" + c.FocusedStyle + "|" + c.FocusVisibleStyle + "|" + c.ErrorStyle)
		if c.Focused {
			b.WriteString("|focused")
		}
		b.WriteString("\n")
		for _, ch := range c.Children {
			walk(ch)
		}
	}
	walk(n)
	return b.String()
}
