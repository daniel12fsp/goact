package v2

import (
	"fmt"
	"toolkit/layout"
	"toolkit/render"
)

func (s *Session) Observe(req ObserveRequest) (Observation, error) {
	if err := s.step(true); err != nil {
		return Observation{}, autoErr("Observe", ErrObserveFailed, "frame", err)
	}
	obs := Observation{Root: s.compact(&s.last.tree.Root, req.MaxDepth, 0)}
	if req.Selector != (Selector{}) {
		refs, err := s.Find(req.Selector)
		if err != nil {
			return Observation{}, err
		}
		if len(refs) == 1 {
			n, ok := findCompact(obs.Root, refs[0].Key)
			if ok {
				obs.Root = n
			}
		}
	}
	return obs, nil
}
func (s *Session) Snapshot() Snapshot {
	if err := s.step(true); err != nil {
		return Snapshot{}
	}
	obs := Observation{Root: s.compact(&s.last.tree.Root, 0, 0)}
	cp := append([]byte(nil), s.last.pixels.Pixels...)
	return Snapshot{Observation: obs, Width: s.last.pixels.Width, Height: s.last.pixels.Height, Pixels: cp}
}
func (s *Session) compact(n *render.RenderNode, maxDepth, depth int) CompactNode {
	r := s.rectFor(n.InstanceKey)
	c := CompactNode{
		Ref:               Ref{Key: string(n.InstanceKey), Role: roleOf(n), Name: nameOf(n)},
		Role:              roleOf(n),
		Name:              nameOf(n),
		Text:              textOf(n),
		Value:             valueOf(n),
		Enabled:           !n.Disabled && n.NodeStatus&render.StatusDisabled == 0,
		Visible:           true,
		Focused:           n.NodeStatus&render.StatusFocused != 0,
		Style:             string(n.Style),
		HoverStyle:        string(n.HoverStyle),
		PressedStyle:      string(n.PressedStyle),
		FocusedStyle:      string(n.FocusedStyle),
		FocusVisibleStyle: string(n.FocusVisibleStyle),
		ErrorStyle:        string(n.ErrorStyle),
		Position:          Rect{X: r.X, Y: r.Y},
		Size:              Rect{Width: r.Width, Height: r.Height},
	}
	if maxDepth <= 0 || depth < maxDepth {
		for i := range n.Children {
			c.Children = append(c.Children, s.compact(&n.Children[i], maxDepth, depth+1))
		}
	}
	return c
}
func (s *Session) rectFor(key render.InstanceKey) Rect {
	for _, p := range s.last.positioned {
		if p.Node.InstanceKey == key {
			rr := layout.ClampAndFloorRect(p.Rect)
			return Rect{X: rr.X, Y: rr.Y, Width: rr.Width, Height: rr.Height}
		}
	}
	return Rect{}
}
func roleOf(n *render.RenderNode) string {
	if n.InputBinding != nil || n.InputProps != nil {
		return "input"
	}
	switch n.Kind {
	case render.KindText:
		return "text"
	case render.KindImage:
		return "image"
	case render.KindStack:
		return "stack"
	case render.KindView:
		if _, ok := n.EventActions["click"]; ok {
			return "button"
		}
		return "view"
	default:
		return "unknown"
	}
}
func nameOf(n *render.RenderNode) string {
	if n.Placeholder != "" {
		return n.Placeholder
	}
	for _, k := range []string{"label", "name", "aria-label", "content", "placeholder"} {
		if v, ok := n.Actions[k]; ok && string(v) != "" {
			return string(v)
		}
	}
	if n.Text != "" {
		return n.Text
	}
	return ""
}
func textOf(n *render.RenderNode) string {
	if n.Text != "" {
		return n.Text
	}
	if v, ok := n.Actions["content"]; ok {
		return string(v)
	}
	return ""
}
func valueOf(n *render.RenderNode) string {
	if v, ok := n.Actions["value"]; ok {
		return string(v)
	}
	if n.InputBinding != nil {
		if text, ok := n.InputBinding.(interface{ Text() string }); ok {
			return text.Text()
		}
		return fmt.Sprint(n.InputBinding)
	}
	if n.Placeholder != "" {
		return n.Placeholder
	}
	return ""
}
func findCompact(n CompactNode, key string) (CompactNode, bool) {
	if n.Ref.Key == key {
		return n, true
	}
	for _, c := range n.Children {
		if r, ok := findCompact(c, key); ok {
			return r, true
		}
	}
	return CompactNode{}, false
}
func flatten(n CompactNode, out *[]CompactNode) {
	*out = append(*out, n)
	for _, c := range n.Children {
		flatten(c, out)
	}
}
