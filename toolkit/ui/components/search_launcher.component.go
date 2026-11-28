package components

import "fmt"

// The launcher is a regular render tree: both native backends present the same
// canvas, including its frame, rounded search field and selection treatment.
func (c *SearchTowerComponent) renderLauncher() *RenderNode {
	root := &RenderNode{Type: RenderNodeContainer, Style: c.props.Style}
	root.Style.Direction = "column"
	root.Style.Align = "stretch"
	root.Style.Gap = 8
	root.Style.BorderRadius = 12
	root.Style.BorderWidth = 1
	root.Style.BorderColor = launcherColor(96, 106, 121)
	root.Style.Background = launcherColor(31, 35, 43)
	root.Style.Padding = [4]int{8, 8, 5, 8}
	tab := "desktop"
	if c.props.Controller != nil {
		tab = c.props.Controller.ActiveTabID()
	}
	root.Children = []*RenderNode{c.launcherHeader(tab), c.launcherResults(), c.launcherFooter(tab)}
	return root
}

func launcherColor(r, g, b uint8) *RenderColor {
	return &RenderColor{R: r, G: g, B: b, A: 255}
}

func launcherText(text string, size int, color *RenderColor) *RenderNode {
	return &RenderNode{Type: RenderNodeText, Text: text, Style: RenderStyle{FontSize: size, Color: color}}
}

func (c *SearchTowerComponent) launcherHeader(tab string) *RenderNode {
	badge := launcherText("MODE: "+tab, 12, launcherColor(31, 35, 43))
	badge.Style.Background = launcherColor(207, 214, 226)
	badge.Style.BorderRadius = 9
	badge.Style.Padding = [4]int{2, 8, 2, 8}
	text := c.query
	color := launcherColor(216, 220, 229)
	if text == "" {
		text = "Search applications..."
		if tab == "path" {
			text = "Run a command..."
		}
		color = launcherColor(143, 150, 163)
	}
	query := launcherText(text, 18, color)
	query.Style.Flex = 1
	query.Style.FlexShrink = 1
	if c.focused {
		caret := len([]rune(c.query))
		query.CaretIndex = &caret
		query.CaretColor = launcherColor(213, 217, 226)
	}
	// Tail clipping keeps a long query inside the field on every backend.
	query.EventPayload = "input:" + c.id
	query.Interactive = true
	return &RenderNode{Type: RenderNodeContainer, Style: RenderStyle{
		Direction: "row", Align: "center", Gap: 7, Height: 30,
		Padding: [4]int{0, 10, 0, 10}, BorderWidth: 1,
		BorderColor: launcherColor(128, 139, 155), BorderRadius: 16,
		Background: launcherColor(38, 43, 52),
	}, Children: []*RenderNode{badge, query}}
}

func (c *SearchTowerComponent) launcherRange() (start, end, rows int) {
	rows = c.props.MaxVisible
	if rows <= 0 {
		rows = searchDefaultRows
	}
	start, end = 0, len(c.items)
	if c.props.Overflow == searchOverflowAuto {
		start = min(max(c.scrollOffset, 0), end)
		end = min(start+rows, end)
	} else {
		rows = max(rows, end)
	}
	return start, end, rows
}

func (c *SearchTowerComponent) launcherResults() *RenderNode {
	start, end, rows := c.launcherRange()
	list := &RenderNode{Type: RenderNodeContainer, Style: RenderStyle{
		Direction: "column", Align: "stretch", Flex: 1, FlexShrink: 1, Height: rows * 30,
	}}
	for i := start; i < end; i++ {
		list.Children = append(list.Children, launcherRow(c.items[i], i == c.highlighted))
	}
	if len(c.items) == 0 && !c.backgroundStatus().Busy {
		empty := launcherText("No results", 16, launcherColor(143, 150, 163))
		empty.Style.Padding = [4]int{6, 10, 6, 10}
		list.Children = append(list.Children, empty)
	}
	body := &RenderNode{Type: RenderNodeContainer, Style: RenderStyle{
		Direction: "row", Align: "stretch", Gap: 8, Height: rows * 30,
	}, Children: []*RenderNode{list}}
	if c.props.Overflow == searchOverflowAuto && len(c.items) > rows {
		body.Children = append(body.Children, launcherScrollbar(start, rows, len(c.items)))
	}
	return body
}

func launcherRow(item SearchTowerItem, selected bool) *RenderNode {
	row := &RenderNode{Type: RenderNodeContainer, Style: RenderStyle{
		Direction: "row", Align: "center", Gap: 8, Height: 30,
		Padding: [4]int{0, 6, 0, 4}, BorderRadius: 6,
	}}
	indicator := &RenderNode{Type: RenderNodeContainer, Style: RenderStyle{Width: 3, Height: 22, BorderRadius: 1}}
	if selected {
		row.Style.Background = launcherColor(54, 66, 87)
		indicator.Style.Background = launcherColor(83, 168, 239)
	}
	iconName := item.Icon
	if iconName == "" {
		iconName = "application-x-executable"
	}
	icon := &RenderNode{Type: RenderNodeImage, ImageSrc: iconName, ImageAlt: "▣", ImageFit: "contain", Style: RenderStyle{Width: 20, Height: 20, FontSize: 20}}
	label := buildItemNode("", item)
	styleLauncherLabel(label, selected)
	label.Style.FlexShrink = 1
	row.Children = []*RenderNode{indicator, icon, label}
	if item.Description != "" {
		description := launcherText("— "+item.Description, 18, launcherColor(153, 161, 176))
		description.Style.Flex = 1
		description.Style.FlexShrink = 1
		row.Children = append(row.Children, description)
	}
	return row
}

func styleLauncherLabel(node *RenderNode, selected bool) {
	node.Style.FontSize = 18
	if node.Style.Color == nil {
		node.Style.Color = launcherColor(213, 217, 226)
		if selected {
			node.Style.Color = launcherColor(83, 168, 239)
		}
	}
	for _, child := range node.Children {
		styleLauncherLabel(child, selected)
		child.Style.FlexShrink = 1
	}
}

func launcherScrollbar(start, rows, total int) *RenderNode {
	height := rows * 30
	thumb := max(24, height*rows/total)
	offset := (height - thumb) * start / (total - rows)
	track := &RenderNode{Type: RenderNodeContainer, Style: RenderStyle{
		Direction: "column", Width: 7, Height: height,
	}}
	if offset > 0 {
		track.Children = append(track.Children, &RenderNode{Type: RenderNodeContainer, Style: RenderStyle{Height: offset}})
	}
	track.Children = append(track.Children, &RenderNode{Type: RenderNodeContainer, Style: RenderStyle{Width: 7, Height: thumb, Background: launcherColor(95, 100, 113), BorderRadius: 4}})
	return track
}

func (c *SearchTowerComponent) launcherFooter(tab string) *RenderNode {
	modes := []SearchTowerMode{{ID: tab, Label: tab}}
	if provider, ok := c.props.Controller.(SearchTowerModeProvider); ok {
		modes = provider.UIModes()
	}
	footer := &RenderNode{Type: RenderNodeContainer, Style: RenderStyle{
		Direction: "row", Align: "center", Gap: 12, Height: 20,
	}}
	for _, mode := range modes {
		color := launcherColor(143, 150, 163)
		if mode.ID == tab {
			color = launcherColor(224, 228, 236)
		}
		footer.Children = append(footer.Children, launcherText(mode.Label, 12, color))
	}
	footer.Children = append(footer.Children, &RenderNode{Type: RenderNodeContainer, Style: RenderStyle{Flex: 1}})
	for i, node := range []*RenderNode{
		launcherText("Tab", 11, launcherColor(153, 161, 176)),
		c.launcherStatusIndicator(),
		launcherText("Esc", 11, launcherColor(153, 161, 176)),
	} {
		if i != 1 {
			node.Style.Background = launcherColor(58, 64, 75)
			node.Style.BorderRadius = 3
			node.Style.Padding = [4]int{1, 3, 1, 3}
		}
		footer.Children = append(footer.Children, node)
	}
	index := 0
	if len(c.items) > 0 {
		index = c.highlighted + 1
	}
	footer.Children = append(footer.Children, launcherText(fmt.Sprintf("%d / %d", index, len(c.items)), 11, launcherColor(153, 161, 176)))
	return &RenderNode{Type: RenderNodeContainer, Style: RenderStyle{Direction: "column", Align: "stretch", Height: 26, Gap: 5}, Children: []*RenderNode{
		{Type: RenderNodeContainer, Style: RenderStyle{Height: 1, Background: launcherColor(53, 59, 69)}},
		footer,
	}}
}
