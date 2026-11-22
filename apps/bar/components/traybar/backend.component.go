package traybar

import module "bar/components"

func (m *Module) renderBackend() *module.RenderTree {
	items := m.backend.Items()
	m.mu.RLock()
	size, spacing, padding, segment := m.iconSize, m.spacing, m.padding, m.segment
	m.mu.RUnlock()
	children := make([]*module.Node, 0, len(items))
	for _, item := range items {
		children = append(children, &module.Node{
			Type: module.NodeImage, Image: item.Image, ImageAlt: item.Title,
			Tooltip: item.Title, Interactive: true, EventPayload: item.ID,
			Style: module.Style{Width: size},
		})
	}
	m.updateRenderLogging(len(items))
	return &module.RenderTree{Root: &module.Node{
		Type: module.NodeContainer, Children: children,
		Style: module.Style{Width: calculateWidthForCount(len(items), size, spacing), Gap: spacing, Padding: padding, Background: colorConfigToModule(segment.Background), BorderRadius: segment.BorderRadius, SeparatorBg: colorConfigToModule(segment.SeparatorBackground)},
	}}
}
