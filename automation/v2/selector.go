package v2

import "fmt"

func (s *Session) Find(sel Selector) ([]Ref, error) {
	obs, err := s.Observe(ObserveRequest{})
	if err != nil {
		return nil, err
	}
	var nodes []CompactNode
	flatten(obs.Root, &nodes)
	var refs []Ref
	for _, n := range nodes {
		if matchSelector(n, sel) {
			refs = append(refs, n.Ref)
		}
	}
	if len(refs) == 0 {
		return nil, autoErr("Find", ErrNoMatch, fmt.Sprintf("selector=%+v", sel), nil)
	}
	if len(refs) > 1 {
		return refs, autoErr("Find", ErrAmbiguous, fmt.Sprintf("selector=%+v matches=%d", sel, len(refs)), nil)
	}
	return refs, nil
}
func matchSelector(n CompactNode, s Selector) bool {
	if s.Ref.Key != "" && n.Ref.Key != s.Ref.Key {
		return false
	}
	if s.Key != "" && n.Ref.Key != s.Key {
		return false
	}
	if s.Role != "" && n.Role != s.Role {
		return false
	}
	if s.Name != "" && n.Name != s.Name {
		return false
	}
	if s.Text != "" && n.Text != s.Text {
		return false
	}
	if s.Value != "" && n.Value != s.Value {
		return false
	}
	if s.Ref.Key == "" && s.Key == "" && s.Role == "" && s.Name == "" && s.Text == "" && s.Value == "" {
		return false
	}
	return true
}
func (s *Session) resolveOne(sel Selector) (Ref, CompactNode, error) {
	refs, err := s.Find(sel)
	if err != nil {
		return Ref{}, CompactNode{}, err
	}
	obs := Observation{Root: s.compact(&s.last.tree.Root, 0, 0)}
	n, ok := findCompact(obs.Root, refs[0].Key)
	if !ok {
		return Ref{}, CompactNode{}, autoErr("resolve", ErrStaleReference, refs[0].Key, nil)
	}
	return refs[0], n, nil
}
