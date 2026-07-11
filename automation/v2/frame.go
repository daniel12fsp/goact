package v2

import (
	"toolkit/adapter/headless"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

func (s *Session) step(force bool) error {
	if s == nil || s.driver == nil || s.app == nil {
		return autoErr("step", ErrStartFailed, "nil dependency", nil)
	}
	if err := s.processPendingEvents(); err != nil {
		return err
	}
	w, h := s.driver.Size()
	w, h = normSize(w, h)
	vp := flex.Rect{Width: float64(w), Height: float64(h)}
	if force {
		s.runtime.MarkDirty()
	}
	if !s.runtime.IsDirty() {
		return nil
	}
	if err := s.beginAutomationFrame(); err != nil {
		return err
	}
	tree, err := s.renderTree(vp)
	if err != nil {
		return err
	}
	s.updatePipelineTree(&tree, vp)
	pos, hits := s.layoutAfterStatus(&tree, vp)
	buf, err := s.rasterizeAndPresent(w, h, pos)
	if err != nil {
		return err
	}
	s.runtime.EndFrame()
	s.last = frameState{tree: tree, positioned: pos, hits: hits, pixels: buf, viewport: vp}
	return nil
}

func (s *Session) processPendingEvents() error {
	events, err := s.driver.Poll()
	if err != nil {
		return autoErr("step", ErrActionFailed, "poll", err)
	}
	if len(events) > 0 && s.pipeline.Process(events, render.InstanceKey(s.app.NodeIdentity())) {
		s.runtime.MarkDirty()
	}
	return nil
}

func (s *Session) beginAutomationFrame() error {
	s.advanceFrameTime()
	if s.runtime.BeginFrame() {
		return nil
	}
	s.runtime.MarkDirty()
	s.advanceFrameTime()
	if !s.runtime.BeginFrame() {
		return autoErr("step", ErrObserveFailed, "begin_frame", nil)
	}
	return nil
}

func (s *Session) renderTree(vp flex.Rect) (render.RenderTree, error) {
	flex.Reset()
	var tree render.RenderTree
	var err error
	s.tracker.Track(func() {
		node := s.app.Render(vp)
		if node.InstanceKey == "" {
			node.InstanceKey = ui.InstanceKey(s.app.NodeIdentity())
		}
		var convertErr error
		tree, _, convertErr = ui.ConvertWithMountScope(node, s.context(), s.imgLoader, s.measurer, s.mount)
		if convertErr != nil {
			err = convertErr
		}
	})
	if err != nil {
		return render.RenderTree{}, autoErr("step", ErrObserveFailed, "convert", err)
	}
	return tree, nil
}

func (s *Session) updatePipelineTree(tree *render.RenderTree, vp flex.Rect) {
	s.pipeline.SetHandlerMap(tree.HandlerMap)
	_, regs := layout.LayoutNode(&tree.Root, vp)
	hits := hitResults(regs)
	for _, h := range hits {
		key := h.Region.InstanceKey
		if key == "" {
			key = h.Target
		}
		if key != "" && h.Region.AutoFocus {
			s.pipeline.SetAutoFocusTarget(key, true)
		}
	}
	s.pipeline.UpdateTree(hits)
	s.pipeline.PropagateStatus(&tree.Root)
	s.pipeline.PropagateFocus(&tree.Root)
}

func (s *Session) layoutAfterStatus(tree *render.RenderTree, vp flex.Rect) ([]layout.PositionedNode, []core.HitResult) {
	pos, regs := layout.LayoutNode(&tree.Root, vp)
	return pos, hitResults(regs)
}

func hitResults(regs []layout.HitRegion) []core.HitResult {
	hits := make([]core.HitResult, len(regs))
	for i, r := range regs {
		hits[i] = core.HitResult{Target: r.InstanceKey, Region: r}
	}
	return hits
}

func (s *Session) rasterizeAndPresent(w, h int, pos []layout.PositionedNode) (*headless.PixelBuffer, error) {
	ops := layout.BuildDrawOps(pos)
	buf := headless.NewPixelBuffer(w, h)
	s.raster.SetCursorBlinkVisible(s.runtime.CursorBlinkVisible())
	s.raster.Rasterize(buf, ops)
	if drawer, ok := s.driver.(interface{ DrawFrameBuffer(core.FrameBuffer) error }); ok {
		if err := drawer.DrawFrameBuffer(core.FrameBuffer{Width: w, Height: h, Pixels: buf.Pixels}); err != nil {
			return nil, autoErr("step", ErrActionFailed, "draw_framebuffer", err)
		}
	}
	if err := s.driver.Present(); err != nil {
		return nil, autoErr("step", ErrActionFailed, "present", err)
	}
	return buf, nil
}

func (s *Session) settle() error {
	for i := 0; i < 8; i++ {
		dirty := s.runtime.IsDirty()
		if err := s.step(dirty || i == 0); err != nil {
			return err
		}
		if !s.runtime.IsDirty() {
			return nil
		}
	}
	return nil
}
